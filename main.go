package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var version = "2.3.53"

// ── Config ──────────────────────────────────────────────────────────────────

type Config struct {
	APIKey       string `json:"apiKey,omitempty"` // legacy static atok_ credential
	AccessToken  string `json:"accessToken,omitempty"`
	RefreshToken string `json:"refreshToken,omitempty"`
	TokenExpiry  int64  `json:"tokenExpiry,omitempty"` // unix seconds
	DomainID     string `json:"domainId,omitempty"`
	APIBase      string `json:"apiBase,omitempty"`
}

func configPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "aeo", "config.json")
}

func readConfig() Config {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return Config{}
	}
	var cfg Config
	json.Unmarshal(data, &cfg)
	return cfg
}

func writeConfig(cfg Config) error {
	dir := filepath.Dir(configPath())
	os.MkdirAll(dir, 0o700)
	data, _ := json.MarshalIndent(cfg, "", "  ")
	return os.WriteFile(configPath(), append(data, '\n'), 0o600)
}

// ── Credentials ─────────────────────────────────────────────────────────────

type Credentials struct {
	APIBase  string
	APIKey   string
	DomainID string
}

func resolveCredentials() Credentials {
	cfg := readConfig()
	apiBase := envOr("AEOLO_API_BASE", strOr(cfg.APIBase, "https://api.aeolo.io"))
	apiKey := os.Getenv("AEOLO_API_KEY")
	if apiKey == "" {
		if cfg.RefreshToken != "" {
			apiKey = ensureFreshAccessToken(apiBase, &cfg)
		}
		if apiKey == "" {
			apiKey = cfg.APIKey
		}
	}
	return Credentials{
		APIBase:  apiBase,
		APIKey:   apiKey,
		DomainID: envOr("AEOLO_DOMAIN_ID", cfg.DomainID),
	}
}

// ensureFreshAccessToken returns a valid OAuth access token, refreshing via the
// rotating refresh token when the cached one is missing or near expiry. The
// rotated refresh token is persisted immediately — losing it kills the session.
func ensureFreshAccessToken(apiBase string, cfg *Config) string {
	if cfg.AccessToken != "" && time.Now().Unix() < cfg.TokenExpiry-120 {
		return cfg.AccessToken
	}

	body, _ := json.Marshal(map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": cfg.RefreshToken,
		"client_id":     "aeo-cli",
	})
	resp, err := http.Post(apiBase+"/oauth/token", "application/json", bytes.NewReader(body))
	if err != nil {
		return cfg.AccessToken
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		// A parallel aeo process may have rotated the refresh token first —
		// re-read config and use its fresher credentials if present.
		latest := readConfig()
		if latest.AccessToken != "" && latest.AccessToken != cfg.AccessToken {
			*cfg = latest
			return cfg.AccessToken
		}
		fmt.Fprintln(os.Stderr, "Warning: session refresh failed. Run: aeo auth login")
		return cfg.AccessToken
	}

	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
	}
	if json.Unmarshal(respBody, &tok) != nil || tok.AccessToken == "" {
		return cfg.AccessToken
	}

	cfg.AccessToken = tok.AccessToken
	if tok.RefreshToken != "" {
		cfg.RefreshToken = tok.RefreshToken
	}
	if tok.ExpiresIn > 0 {
		cfg.TokenExpiry = time.Now().Unix() + tok.ExpiresIn
	}
	writeConfig(*cfg)
	return cfg.AccessToken
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func strOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// ── HTTP Client ─────────────────────────────────────────────────────────────

func callConnector(path, method string, body []byte, domainOverride string) (string, error) {
	out, err := callConnectorOnce(path, method, body, domainOverride)
	if err != nil && strings.Contains(err.Error(), "Invalid or expired access token") {
		// Access JWT died mid-flight — force a refresh and retry once.
		cfg := readConfig()
		if cfg.RefreshToken != "" {
			cfg.AccessToken = ""
			apiBase := envOr("AEOLO_API_BASE", strOr(cfg.APIBase, "https://api.aeolo.io"))
			if ensureFreshAccessToken(apiBase, &cfg) != "" {
				return callConnectorOnce(path, method, body, domainOverride)
			}
		}
	}
	return out, err
}

// proxyCommand forwards a command this binary does not implement to the server's
// command router, which is the same one the chat agent and MCP use.
//
// The CLI carries its own dispatch table, and the registry it mirrors lives on
// the server — so a command could be added there, work in chat, and print a
// usage banner here. Rather than keep the table in sync by hand, anything this
// binary does not recognise is handed to the router that does.
//
// argv goes over as an ARRAY. The shell already tokenized; joining it into one
// string and re-splitting server-side would drop the quoting the user typed,
// turning --title "two words" into two arguments.
func proxyCommand(args []string, domainID string) {
	// Only argv here. The domain is filled in by callConnectorOnce, which is
	// where --domain, AEOLO_DOMAIN_ID and the saved config are reconciled;
	// deciding it twice would give this path its own idea of "current domain".
	body, err := json.Marshal(map[string]interface{}{"argv": args})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
	run("/execute", "POST", body, domainID)
}

func callConnectorOnce(path, method string, body []byte, domainOverride string) (string, error) {
	creds := resolveCredentials()
	if creds.APIKey == "" {
		return "", fmt.Errorf("not authenticated. Run: aeo auth login")
	}

	did := domainOverride
	if did == "" {
		did = creds.DomainID
	}

	var reqURL string
	if path == "/domains" {
		reqURL = creds.APIBase + "/v2/connector/domains"
	} else if path == "/whoami" {
		reqURL = creds.APIBase + "/v2/connector/whoami"
	} else if path == "/feedback" {
		reqURL = creds.APIBase + "/v2/connector/feedback"
	} else if path == "/execute" {
		// The generic command router. Domain rides in the body, not the path —
		// injected here so it is the same `did` every other call is scoped to.
		// proxyCommand only sees the --domain flag; the config/env fallback that
		// every other command gets is resolved above, and the body must carry
		// that same value or a plain `aeo topics next` runs against nothing.
		reqURL = creds.APIBase + "/v2/connector/execute"
		if did != "" && len(body) > 0 {
			var payload map[string]interface{}
			if json.Unmarshal(body, &payload) == nil {
				payload["domainId"] = did
				if patched, err := json.Marshal(payload); err == nil {
					body = patched
				}
			}
		}
	} else if strings.HasPrefix(path, "/account/") {
		reqURL = creds.APIBase + "/v2/connector" + path
	} else {
		if did == "" {
			return "", fmt.Errorf("domain ID required. Set AEOLO_DOMAIN_ID or use --domain")
		}
		reqURL = creds.APIBase + "/v2/connector/domains/" + did + path
	}

	return callAuthenticatedJSON(reqURL, method, body, creds.APIKey)
}

// callAPI targets the authenticated dashboard REST surface instead of the
// connector namespace. Use this only when a CLI command intentionally shares
// the dashboard contract (for example POST /score/prompts).
func callAPI(path, method string, body []byte) (string, error) {
	out, err := callAPIOnce(path, method, body)
	if err != nil && strings.Contains(err.Error(), "Invalid or expired access token") {
		cfg := readConfig()
		if cfg.RefreshToken != "" {
			cfg.AccessToken = ""
			apiBase := envOr("AEOLO_API_BASE", strOr(cfg.APIBase, "https://api.aeolo.io"))
			if ensureFreshAccessToken(apiBase, &cfg) != "" {
				return callAPIOnce(path, method, body)
			}
		}
	}
	return out, err
}

func callAPIOnce(path, method string, body []byte) (string, error) {
	creds := resolveCredentials()
	if creds.APIKey == "" {
		return "", fmt.Errorf("not authenticated. Run: aeo auth login")
	}
	return callAuthenticatedJSON(creds.APIBase+path, method, body, creds.APIKey)
}

func callAuthenticatedJSON(reqURL, method string, body []byte, apiKey string) (string, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, reqURL, bodyReader)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Client-Version", version)
	req.Header.Set("Accept", "application/json, application/problem+json;q=0.9, text/markdown;q=0.8")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode == http.StatusPaymentRequired {
		var problem struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if json.Unmarshal(respBody, &problem) == nil && problem.Code == "INSUFFICIENT_CREDITS" {
			return "", &insufficientCreditsError{message: problem.Message, body: respBody}
		}
	}

	if resp.StatusCode >= 400 {
		// Parse generic error envelope (message + optional code/details/upgrade_url)
		var errObj struct {
			Message    string          `json:"message"`
			Code       string          `json:"code"`
			UpgradeURL string          `json:"upgrade_url"`
			Details    json.RawMessage `json:"details"`
		}
		if json.Unmarshal(respBody, &errObj) == nil && errObj.Message != "" {
			msg := errObj.Message

			// G22: include zod validation details when present
			if len(errObj.Details) > 0 && string(errObj.Details) != "null" {
				var pretty bytes.Buffer
				if json.Indent(&pretty, errObj.Details, "", "  ") == nil {
					msg = fmt.Sprintf("Message: %s\nDetails: %s", errObj.Message, pretty.String())
				} else {
					msg = fmt.Sprintf("Message: %s\nDetails: %s", errObj.Message, string(errObj.Details))
				}
			}

			// G23: append upgrade URL on TRIAL_EXPIRED
			if errObj.Code == "TRIAL_EXPIRED" && errObj.UpgradeURL != "" {
				msg = fmt.Sprintf("%s\n\n  → Subscribe at: %s", msg, errObj.UpgradeURL)
			}

			return "", fmt.Errorf("%s", msg)
		}
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(respBody), 200))
	}

	// G21: surface markdown payloads from `{success: true, data: "<markdown>"}` envelopes
	if strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		var envelope struct {
			Success *bool           `json:"success"`
			Data    json.RawMessage `json:"data"`
		}
		if json.Unmarshal(respBody, &envelope) == nil && envelope.Success != nil && *envelope.Success && len(envelope.Data) > 0 {
			var dataStr string
			if json.Unmarshal(envelope.Data, &dataStr) == nil {
				if strings.HasPrefix(dataStr, "#") || strings.HasPrefix(dataStr, "**") || strings.Contains(dataStr, "\n") {
					return dataStr, nil
				}
			}
		}
	}

	// Pretty-print JSON responses
	if strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		var buf bytes.Buffer
		if json.Indent(&buf, respBody, "", "  ") == nil {
			return buf.String(), nil
		}
	}

	return string(respBody), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// ── CLI Helpers ─────────────────────────────────────────────────────────────

// exitCodeInsufficientCredits lets a script tell "buy credits" from a failure.
const exitCodeInsufficientCredits = 3

// insufficientCreditsError carries the server's Problem Details body.
type insufficientCreditsError struct {
	message string
	body    []byte
}

func (e *insufficientCreditsError) Error() string { return e.message }

// failCommand prints err and exits. With --format json, an out-of-credits refusal
// prints the server's structured body on stdout, where scripts read results.
func failCommand(err error, args []string) {
	var credits *insufficientCreditsError
	if errors.As(err, &credits) {
		if findFlag(args, "--format") == "json" {
			fmt.Println(string(credits.body))
		} else {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		}
		os.Exit(exitCodeInsufficientCredits)
	}
	fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	os.Exit(1)
}

func run(path, method string, body []byte, domainID string) {
	result, err := callConnector(path, method, body, domainID)
	if err != nil {
		failCommand(err, os.Args[1:])
	}
	fmt.Println(result)
}

func runAPI(path, method string, body []byte) {
	result, err := callAPI(path, method, body)
	if err != nil {
		failCommand(err, os.Args[1:])
	}
	fmt.Println(result)
}

// liftLeadingDomainFlag takes a global `-d/--domain <id>` that sits in front of
// the command off argv and returns it separately. Dispatch reads args[0] as the
// noun, so `aeo -d X content update <id> --patch ...` used to land on the
// default case and go to the server router raw: every local step was skipped
// (--file read and base64, --body-file, the --patch confirmation and its
// patches body), and the server rejected input that works with -d after the
// command (2026-12-09). Commands receive the id through domainID either way.
func liftLeadingDomainFlag(args []string) ([]string, string) {
	domain := ""
	for len(args) > 0 {
		name, value, inline := strings.Cut(args[0], "=")
		if name != "-d" && name != "--domain" {
			break
		}
		if inline {
			if value == "" {
				break
			}
			domain = value
			args = args[1:]
			continue
		}
		if len(args) < 2 || args[1] == "" || strings.HasPrefix(args[1], "-") {
			break
		}
		domain = args[1]
		args = args[2:]
	}
	return args, domain
}

func findFlag(args []string, names ...string) string {
	for i, arg := range args {
		for _, name := range names {
			if arg == name && i+1 < len(args) {
				return args[i+1]
			}
			if strings.HasPrefix(arg, name+"=") {
				return strings.TrimPrefix(arg, name+"=")
			}
		}
	}
	return ""
}

// hasFlag reports whether any of the bare boolean flag names is present.
func hasFlag(args []string, names ...string) bool {
	for _, arg := range args {
		for _, name := range names {
			if arg == name || strings.HasPrefix(arg, name+"=") {
				return true
			}
		}
	}
	return false
}

// carriesOnly reports whether every --flag in args is one a native REST body
// carries. The registry advertises more flags than these hand-built bodies hold,
// and a flag the body drops is a silent no-op: `visibility check run --location
// JP` measured the brand's default market. A command with any other flag hands
// its whole argv to the router, which reads every registry flag. The native path
// stays for the flags it knows so its JSON output does not change under scripts.
func carriesOnly(args []string, known ...string) bool {
	allowed := map[string]bool{"--domain": true, "-d": true}
	for _, name := range known {
		allowed[name] = true
	}
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		name, _, _ := strings.Cut(arg, "=")
		if !allowed[name] {
			return false
		}
	}
	return true
}

// withPromptText replaces --prompt / --prompt-file with --prompt <text>, for
// argv that goes to the router: the server cannot read a local file.
func withPromptText(args []string, prompt string) []string {
	out := make([]string, 0, len(args)+2)
	for i := 0; i < len(args); i++ {
		name, _, inline := strings.Cut(args[i], "=")
		if name == "--prompt" || name == "--prompt-file" {
			if !inline {
				i++ // skip the value
			}
			continue
		}
		out = append(out, args[i])
	}
	return append(out, "--prompt", prompt)
}

func wantsHelp(args []string) bool {
	for _, a := range args {
		if a == "--help" || a == "-h" {
			return true
		}
	}
	return false
}

// editorPrompt opens $VISUAL or $EDITOR with a temp file pre-populated with
// `seed` (typically a comment header). Returns the file contents minus comment
// lines (lines starting with `#`).
func editorPrompt(seed string) (string, error) {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		// Reasonable defaults per platform.
		if runtime.GOOS == "windows" {
			editor = "notepad"
		} else {
			editor = "vi"
		}
	}

	tmp, err := os.CreateTemp("", "aeo-feedback-*.md")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.WriteString(seed); err != nil {
		tmp.Close()
		return "", err
	}
	tmp.Close()

	cmd := exec.Command(editor, tmpName)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("editor exited with error: %w", err)
	}

	raw, err := os.ReadFile(tmpName)
	if err != nil {
		return "", err
	}

	// Strip comment lines (#) and leading/trailing whitespace.
	var out []string
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n")), nil
}

func buildJSON(fields map[string]string) []byte {
	m := make(map[string]string)
	for k, v := range fields {
		if v != "" {
			m[k] = v
		}
	}
	data, _ := json.Marshal(m)
	return data
}

// Folder paths are resolved server-side against the selected tenant/channel.
func applyWritingDestination(body map[string]any, args []string) {
	if v := findFlag(args, "--target-channel", "--channel"); v != "" {
		body["targetChannelId"] = v
	}
	if v := findFlag(args, "--folder"); v != "" {
		body["hostedFolderPath"] = v
	}
	if v := findFlag(args, "--folder-id"); v != "" {
		body["hostedFolderId"] = v
	}
}

// applyEditionOf carries --edition-of <canonical id> on `content import`: the
// draft is a hand-written locale edition of that canonical. The server checks
// the id (same domain, another language, editor only) and links the edition
// at insert as a draft that is approved with its canonical (AEO-1400).
func applyEditionOf(body map[string]any, args []string) {
	if v := findFlag(args, "--edition-of"); v != "" {
		body["editionOf"] = v
	}
}

// buildDeployBody assembles the POST /content/<id>/deploy payload.
//
// --target has to travel. This body carried channel_id ONLY until 2026-08-03,
// so `aeo content deploy <id> --target wordpress --channel <wp-id>` reached the
// server indistinguishable from a bare deploy — and the server read the missing
// flag as a request for Shopify. That is not a failure anyone sees: on a brand
// that also has a Shopify store the article publishes, to a site nobody chose,
// and the command prints success. The flag was in SKILL.md the whole time; only
// the wire was missing it.
//
// Empty stays empty (buildJSON drops "" fields). "not typed" and "typed
// shopify" are different questions on the server: absent lets the named
// channel's own type decide the destination, `shopify` asserts one.
//
// Shared by `content deploy` and `publish deploy` because those two are the
// same request — they dropped the same flag together, and one body cannot
// drift from itself.
func buildDeployBody(args []string) []byte {
	return buildJSON(map[string]string{
		"channel_id": findFlag(args, "--channel"),
		"target":     findFlag(args, "--target"),
	})
}

// buildPromptJSON merges plain string fields with an optional segment_tags
// array. Empty tag slice is omitted; a non-nil slice replaces tags on update.
func buildPromptJSON(fields map[string]string, tags []string) []byte {
	out := make(map[string]any)
	for k, v := range fields {
		if v != "" {
			out[k] = v
		}
	}
	if tags != nil {
		out["segment_tags"] = tags
	}
	data, _ := json.Marshal(out)
	return data
}

// buildPromptsBatchJSON converts a --prompts-json array into the API's
// {"items": [...]} batch body. Entries may be plain strings or objects, and the
// top-level --stage/--language/--query-form/--segment flags fill per-item gaps.
// JSON rather than CSV because prompt text routinely contains commas.
func buildPromptsBatchJSON(raw string, defaults map[string]string, tags []string) ([]byte, error) {
	var entries []any
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		return nil, fmt.Errorf(`--prompts-json must be a JSON array, e.g. '[{"prompt":"best crm for startups","stage":"comparison"}]'`)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("--prompts-json is empty")
	}

	items := make([]map[string]any, 0, len(entries))
	for i, entry := range entries {
		item := map[string]any{}

		switch v := entry.(type) {
		case string:
			item["prompt"] = strings.TrimSpace(v)
		case map[string]any:
			for _, key := range []string{"prompt", "localized_prompt", "canonical"} {
				if s, ok := v[key].(string); ok && strings.TrimSpace(s) != "" {
					item["prompt"] = strings.TrimSpace(s)
					break
				}
			}
			for _, key := range []string{"stage", "language", "query_form"} {
				if s, ok := v[key].(string); ok && strings.TrimSpace(s) != "" {
					item[key] = strings.TrimSpace(s)
				}
			}
			if arr, ok := v["segment_tags"].([]any); ok {
				itemTags := []string{}
				for _, x := range arr {
					if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
						itemTags = append(itemTags, strings.TrimSpace(s))
					}
				}
				item["segment_tags"] = itemTags
			}
		default:
			return nil, fmt.Errorf("--prompts-json[%d] must be a string or an object", i)
		}

		if s, ok := item["prompt"].(string); !ok || s == "" {
			return nil, fmt.Errorf(`--prompts-json[%d] is missing "prompt"`, i)
		}

		for key, val := range defaults {
			if val == "" {
				continue
			}
			if _, ok := item[key]; !ok {
				item[key] = val
			}
		}
		if _, ok := item["segment_tags"]; !ok && tags != nil {
			item["segment_tags"] = tags
		}

		items = append(items, item)
	}

	data, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		return nil, fmt.Errorf("failed to encode --prompts-json")
	}
	return data, nil
}

// splitCSV trims and dedupes a comma-separated string; empty input → nil so
// callers can distinguish "no flag passed" from "explicit empty list".
func splitCSV(raw string) []string {
	if raw == "" {
		return nil
	}
	seen := make(map[string]bool)
	var out []string
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

func buildPromptsListPath(args []string) (string, error) {
	status := findFlag(args, "--status")
	if status == "" {
		return "/prompts", nil
	}
	if status != "tracked" && status != "untracked" {
		return "", fmt.Errorf("--status must be tracked or untracked")
	}
	return "/prompts?status=" + url.QueryEscape(status), nil
}

func buildPromptsGenerateBody(args []string, domainID string) ([]byte, error) {
	if domainID == "" {
		return nil, fmt.Errorf("domain ID required. Set AEOLO_DOMAIN_ID or use --domain")
	}

	body := map[string]any{"domainId": domainID}
	if raw := findFlag(args, "--languages"); raw != "" {
		languages := splitCSV(raw)
		if len(languages) == 0 {
			return nil, fmt.Errorf("--languages must contain at least one language")
		}
		body["languages"] = languages
	}

	instruction := strings.TrimSpace(findFlag(args, "--instruction"))
	if raw := findFlag(args, "--count"); raw != "" {
		count, err := strconv.Atoi(raw)
		if err != nil || count <= 0 {
			return nil, fmt.Errorf("--count must be a positive integer")
		}
		instruction = strings.TrimSpace(fmt.Sprintf("%s Aim for about %d prompts.", instruction, count))
	}
	if instruction != "" {
		body["instruction"] = instruction
	}

	return json.Marshal(body)
}

// ── Main ────────────────────────────────────────────────────────────────────

const usage = `aeo — manage your brand visibility from the terminal

USAGE:
  aeo <command> <verb> [options]

COMMANDS:
  domain        list | add <url> | setup | rescan | entitlements | capacity | switch <id>
  brand         update | aliases | products | glossary | settings | locations | competitors
  agent         context | ask <message> | approve <approval> | result <turnId> | voice | share
  visibility    insights | summary | history | compare | fanout | source | run | poll <jobId>
  prompts       list | results <id> | add | update <id> | delete <id> | generate | segments
  traffic       summary | search-console | pages | article <id> | events | attribution | indexing
  sites         list | add | update <id> | delete <id> | connect <id> | host | template | google
  seo           audit | audit run | audit poll <jobId> | indexing <id> | probe | sitemap
  content       list | get <id> | review <id> | review-run <id> --key UUID | review-result <id> [--job UUID] | approval <id> | approve <id> --fingerprint <hash> --confirm | generate | jobs | update <id> | import | preview <id> | deploy <id> | redeploy <id> | strategy | topics | sources | posts
  pages         list | get <id> | create | update <id> | publish <id> | builds | comments
  images        gallery | upload | generate | swap | poll <jobId> | style | link
  automation    schedules | schedules set | calendar
  reports       monthly | check <checkId> | opportunities | share | snapshot | pdf | delivery | discover
  team          show | members | invite | invitations | role <userId> | rename
  account       whoami | subscription | ledger | plans | me | feedback <message>
  diag          report --command <cmd>
  screens       [<noun>] List screen-backed commands
  auth          login | status | logout
  update        Self-update the aeo CLI

OPTIONS:
  -d, --domain <id>        Override domain ID
  --version                Show version
  --help                   Show this help

Run 'aeo <command> --help' for detailed subcommand help.
`

var subUsage = map[string]string{
	"domain": `aeo domain <verb>

  list [--full]     List accessible domains
  switch <id>       Switch active domain in local config
  add <url>         Onboard a new brand (crawl site and build brand understanding)
  setup             Show onboarding checklist (--format json|markdown)
  rescan            Re-crawl the domain and refresh its brand snapshot
  entitlements      Show enabled engines, features, and billing ownership
  capacity          Show domain slot usage and remaining capacity
  # from the command registry — generated, do not edit by hand
  setup publish-skip           Skip the publish step of brand setup (connect a destination later).
  onboarding-check             Check the status of this brand's free one-time comped onboarding visibility check.
  onboarding-check start       Start the brand's free one-time comped first visibility check for 30 prompts (uses the comp token, never paid credits).
  onboarding-channel           The brand-setup destination choice and its connection state.
  onboarding-channel set       Save the brand-setup destination choice (send the revision you read).
  onboarding-channel complete  Finish the brand-setup destination step.
  onboarding-channel retry     Retry connecting the brand-setup destination.
  create                       Create a brand without starting a crawl (the Settings add-brand form).
  claim                        Claim an onboarding draft with the edited preview.
`,
	"brand": `aeo brand <verb>

  update [flags]    Update brand profile and Brand Notes (--name, --industry, --category,
                    --value-proposition, --brand-context, --key-features a,b, --language,
                    --markets ko-KR,en-US,
                    --region KR|US|JP|TW|HK|CN|GB|ES|MX|ID|VN|TH|DE|FR|IN|SA|AE|CA|AU|IT|NL|PL|RU,
                    --family-json '[...]', --description "...",
                    --voice-json '{"tone":"..."}', --competitors-json '[...]', --ceps-json '[...]')
                    Warnings: --force --review-token
  aliases           List brand aliases
  products          List domain catalog products
  products add      Add a product (--pdp <url>)
  glossary          Show per-locale terminology glossary
  competitors       Show brand Share-of-Voice competitors (also use 'visibility insights --lens sov')
  # from the command registry — generated, do not edit by hand
  glossary update       Replace the terminology glossary (--glossary '<json>')
  products discover     Crawl the domain sitemap for candidate PDP URLs to add (read-only; flags URLs already in the catalog)
  products rescan       Re-scrape every product PDP (up to 30) to backfill/refresh media, title, image, price
  products tokens       List this domain's catalog products and SKU tokens for the product-carousel block, with the exact marker syntax to place in an article body
  settings              Brand screen settings brand update does not show: regulatory_profile, prompt_targets (measured region × languages), store_link_params, og_template, writing_review_language (the language reviewers read drafts in) and the curated brand visual assets.
  settings set          Save one or more of those Brand screen settings
  visual-assets set     Replace the curated brand visual assets (the crawled images the Brand screen lets you keep or drop)
  locations             Brand locations (stores/clinics) on the Brand screen.
  locations add         Add a brand location.
  locations update      Edit a brand location.
  locations delete      Delete a brand location.
  locations check       Start the location visibility check (pilot brands, as on screen).
  locations check poll  Poll a location check.
  family discover       Discover the brand family (parent, sibling, product brands) as brand setup does; save the result with brand update --family-json.
  competitors discover  Start or continue brand setup's competitor discovery; save the picks with brand update --competitors-json.
  products update       Override a product's scraped title, image or price.
  social-links          The brand's social profile links (sameAs URLs in structured data).
  social-links set      Replace the brand's social profile links.
  products delete       Remove a product from the catalog.
  products catalog      The full product catalog with sync status.
  products bulk         Add up to 50 products by PDP URL at once.
`,
	"agent": `aeo agent <verb>

  context           Show default agent runtime context for the active domain
  ask "<message>"   Ask the Aeolo agent for a judgment (read-only on domain, paid plans).
                    Flags: --thread <id>, --wait N (max 55), --no-follow
  approve "<approval>" --thread <id>
                    Run a change the agent proposed after explicit user approval
  result <turnId>   Read the answer of a turn that is still running
  voice             Show agent language and tone
  share <threadId>  Create a share link for an agent conversation
  # from the command registry — generated, do not edit by hand
  shares            List public share links created for agent conversations in this domain (with share URLs and PDF download links).
  unshare           Revoke a shared conversation link immediately so future visits return 404.
  card              The agent context card: this week's published and awaiting-approval counts, connected sources and their health, and the inbox.
  voice set         Change the agent's language and tone for this user (also re-languages existing agent rooms).
`,
	"visibility": `aeo visibility <verb>

  insights          The AI search view: score, engine breakdown, trend, SoV, cited sources, matrices
                    Flags: --lens overview|sov|sources|compare|all, --limit, --offset, --format json|markdown
  summary           Exact mentions and samples
                    Flags: --market KR|US|JP|TW|HK|CN|GB|ES|MX|ID|VN|TH|DE|FR|IN|SA|AE|CA|AU|IT|NL|PL|RU,
                           --engine, --check-id, --format json|markdown
  history           Check history (--limit, default 10)
  run               Trigger a credit-metered visibility check
                    Flags: --engines (comma-separated: chatgpt, gemini, perplexity, google-ai-mode, google-aio, amazon, naver, deepseek),
                           --location KR|US|JP|TW|HK|CN|GB|ES|MX|ID|VN|TH|DE|FR|IN|SA|AE|CA|AU|IT|NL|PL|RU,
                           --limit, --prompt-ids
  poll <jobId>      Poll visibility check job status
  compare           Compare two visibility checks (--check-id, --compare-to, --format json|markdown)
  fanout            Query fan-out searches AI engines ran (--checks, --engine, --format json|markdown)
  source <domain>   Drill down into one cited source domain
  own-citations     Pages of ours cited in AI answers
  # from the command registry — generated, do not edit by hand
  sources             Cited sources with the Sources lens filters (engine, market, language) for any check.
  competitor-options  The brands a check can be compared against (the comparison picker); their ids feed visibility matrices --competitor-ids.
  matrices            Head-to-head engine/market/topic matrices for chosen competitors on any check, with run-over-run deltas against --compare-to.
  quote               The free credit quote before a visibility check: prompts, engines, credits.
  active-job          The running visibility check, if any: phase, progress, estimate.
  export              The raw AI answers of checks as the CSV the screen downloads.
  change              Comparable change between two checks with the screen's brand/engine/market/language filters
  dashboard           The AI search dashboard payload in any of its views and periods
  checks              Check history as the screen loads it
  latest              The latest check the screen shows (active pointer) and any running job.
  experiment          Run a prompt experiment or targeted check with every option the screen sends
`,
	"prompts": `aeo prompts <verb>

  list              List prompts grouped by stage (--status tracked|untracked)
  results <id>      Read measured AI answers for one prompt (--check-id, --full, --format json|markdown)
  add               Add one prompt (--prompt, --stage, --language, --segment foo,bar)
                    or batch (--prompts-json='[...]')
  update <id>       Update a prompt (--prompt, --stage, --query-form, --segment foo,bar,
                    --status tracked|untracked, --regions US,GB)
  delete <id>       Delete a prompt
  generate          Generate and save a CEP-based prompt set (--count, --languages en,ko, --instruction "...")
  segments          List segment tags with prompt counts
  # from the command registry — generated, do not edit by hand
  deleted            Deleted and untracked prompts (the restore list).
  restore            Restore a deleted or untracked prompt.
  research           A prompt's topic and market context for its region and language.
  coverage           Tracked-prompt quota (used/limit) and which prompts count toward measurement.
  experiments        Prompt experiment runs and their results (when experiments are on for this brand).
  candidates         Candidate prompts: not measured weekly, no tracked-prompt slot, runnable individually
  candidate-add      Add candidate prompts: {"prompts":[{"prompt":"...","language?":"ko","regions?":["KR"]}]}
  candidate-promote  Move candidates into the weekly measured set: {"ids":["<promptId>"]}
  candidate-demote   보관: move measured prompts back to candidates instead of deleting them: {"ids":["<promptId>"]}
  delete-many        Delete several prompts at once.
`,
	"traffic": `aeo traffic <verb>

  summary           GA4 performance summary (--days 30|60|90|180|365, --format json|markdown)
  search-console    Search Console queries and pages (--days, --source, --limit, --format json|markdown)
  pages             Published page performance breakdown (--days, --published-only true)
  article <id>      GSC and GA4 performance for one published article
  events            GA4 events (--kind purchase|traffic, --days, --breakdown)
  attribution       AI attribution report (--days, --detail)
  indexing          URL inspection index status across search engines
  # from the command registry — generated, do not edit by hand
  details                    The full GA4 report behind the Traffic tab detail cards: sources, landing pages by source, top pages, countries, devices, conversion funnel
  journey                    AI engine traffic card: source → landing page → next page flows, and which landing pages are ours (ownership)
  tracked-events             Custom tracked events the customer registered, with their counts over the window
  citations                  AI citations of our published articles by article, engine and market (content attribution card)
  ai-overview                Google AI Overview / AI Mode impressions from Search Console (GSC tab card), with collection status
  explore                    The GSC and GA4 tabs' explorer: one source ranked by query/page/source/device with totals and country split
  hero                       The Traffic headline chart's split: top 10 channels/devices/countries/subfolders for one session metric (sessions = AI-assistant sessions) with daily series; --breakdown device-daily = sessions per day per device (all, AI, search)
  site                       Managed site edge metrics (visitors, AI and search crawler requests, referrers, pages, countries), stored traffic history, and the customer-site tracker (website tab)
  home                       The Home traffic card: AI-referral sessions and, with --growth, the growth comparison the card shows.
  ai-impressions check       Ask for Google AI impressions to be collected now (the report is traffic ai-overview).
  ai-impressions disconnect  Stop collecting Google AI impressions.
  ga-events                  The GA4 event catalog (every event name and count) the event picker shows.
  conversion-events          Which GA4 events count as conversions on the traffic flow
  conversion-events set      Replace the conversion events for one GA4 property (up to 10; [] = back to GA4 key events)
  follow-up-events           Which GA4 events the traffic flow shows after each landing page
  follow-up-events set       Replace the follow-up column events for one GA4 property (up to 10; [] = scroll and user_engagement).
  ga-event                   One GA4 event's report with the screen's scope.
  ga-overview                Live GA4 overview: totals, sources, top landing pages, over time.
  report                     The full traffic report the Traffic screen builds (GA4 + Search Console).
  page-ga                    GA4 stats for any page URL and dates.
  page-gsc                   Search Console stats for any page URL and dates.
  history                    Managed-site traffic history for a source.
`,
	"sites": `aeo sites <verb>

  list              List connected sites and social channels
  add               Add a site or channel (--url required, --type, --label)
  update <id>       Update a site/channel (--url, --type, --label, --publish-target)
  delete <id>       Delete a non-primary site/channel
  connect <id>      Generate OAuth URL to connect a channel in your browser
  disconnect <id>   Disconnect OAuth integration
  host              Managed site hostname routing and DNS status
  template show     Inspect managed site template configuration
  folders list      List managed site folders
  google status     Show GA4 and Search Console connection status

Types: shopify, cafe24, wordpress, vercel, linkedin, threads, reddit, instagram, x, website, custom
  # from the command registry — generated, do not edit by hand
  template read                 A numbered window of the captured page around a mark, a substring, or a line — quote patch anchors verbatim from here
  template edit                 Change the captured page with exact-match patches (each FIND must match once)
  template revisions            History of the captured page — captures, edits, rollbacks — with the numbers 'sites template rollback' takes
  template rollback             Put an earlier revision of the captured page back, as a new revision, and republish it
  template recapture            Capture the store page again from the live site (about 20s) and republish
  google properties             List GA4 properties accessible to the connected Google account (for selection)
  google sites                  List Search Console sites accessible to the connected Google account (for selection)
  google set                    Select the GA4 property and/or GSC site for this domain (powers traffic pages and traffic search-console)
  create                        Create the managed site for this brand (Sites screen).
  remove                        Remove the managed site
  indexing                      Whether search engines may index the managed site (open/hold).
  indexing set                  Open or hold search-engine indexing of the managed site.
  host preflight                Check whether a host can be bound (DNS, conflicts).
  host connect-guide            Start here to connect the customer's own domain or subdomain to the managed site
  host dns-guard                Run right after adding the record at the DNS provider: compares the zone's mail and site records (MX, TXT, apex/www/mail addresses, _dmarc) with the snapshot 'sites host connect-guide' took, and lists anything besides the new record that changed
  host bind                     Bind a custom host to the managed site.
  host verify-path              Verify a path-mode host serves our articles at the given path.
  host unbind                   Remove the managed site's custom host.
  locales set                   Set the managed site's languages.
  folders create                Create a managed site folder.
  folders update                Rename or move a managed site folder.
  folders delete                Delete a managed site folder.
  folders sync                  Sync managed site folders with the destination.
  primary                       Make a destination the primary one.
  settings set                  Save a destination's writing rules or the footer under its articles (the detail tabs sites update does not carry).
  html                          A destination's captured HTML (or its capture status).
  html capture                  Capture a destination's HTML now.
  html apply                    Apply a captured HTML version to the destination.
  preview                       A destination's captured preview status.
  preview capture               Capture a destination preview now.
  preview thumbnails            Preview thumbnails of every destination.
  tone run                      Run a destination's tone analysis, as its Tone tab.
  tone jobs                     Tone analysis jobs for this brand.
  tone job                      One tone analysis job and its result.
  tone delete                   Delete a tone analysis.
  shopify locale-blog           Whether a Shopify destination is ready to publish one language (blog, template).
  shopify locale-blog create    Create a Shopify blog for one language.
  shopify locale-blog set       Use an existing Shopify blog for one language.
  shopify locale-blog template  Set the Shopify template suffix for one language's blog.
  click-preview                 Where visitors clicked on one managed-site page (the Sites visit view's click map).
  request                       Ask the Aeolo team to add an integration (the Pro+ request button).
  expansion                     Recommend more channels from the sources AI cites (the citation moments panel).
  social-profile                The connected social account's profile.
  custom-site tag               The verification meta tag to paste into a custom site's <head>.
  custom-site check             Check whether a custom site serves our newest article.
  custom-site provision         Issue a custom site's feed URL and channel-bound key before Verify, so the meta tag and the server-only AEOLO_KEY ship in one deploy
  custom-site verify            Verify a custom site's meta tag and connect it (the Sites screen Verify button)
  feed-key                      A verified custom site's feed key state (prefix, created) and its feed URL.
  feed-key rotate               Issue a new channel-bound feed key and revoke the old one
  wordpress site                A WordPress site's languages, default edition and translation linking (live probe).
  shopify blogs                 The Shopify shop's blogs, to pick a publish target.
  cafe24 boards                 The Cafe24 shop's boards, to pick a publish target.
  cafe24 routes set             Route each language to a Cafe24 shop board.
  cafe24 seo                    The Cafe24 store's SEO settings (title, meta, robots, llms.txt, sitemap).
  cafe24 seo set                Save the Cafe24 store's SEO settings (live store).
  cafe24 seo restore            Restore the Cafe24 store's original SEO settings from the saved backup.
  cafe24 seo link-sitemap       Add our sitemap line to each Cafe24 shop's robots.txt.
  requests                      Integration requests sent to the Aeolo team and their state.
  cafe24 shops                  The Cafe24 mall's shops (languages) for routing and SEO.
  wordpress categories          The WordPress site's categories, to pick a publish target.
  detect                        What platform/stack a site runs (the add-site form's detection).
  shopify detect                The myshopify host behind a store URL.
  shopify status                A Shopify destination's connection: connected, shop and target blog.
  all                           Destinations exactly as the Sites screen lists them (all columns; managed sites only where enabled).
  google channel                Google connection and bindings for one site (inherited or its own).
  google properties-for         GA4 properties selectable for one site.
  google sites-for              Search Console sites selectable for one site.
  articles                      What the managed site actually serves, with folder counts.
  template example              The managed site's rendered example page (inspect view).
  template write                Write the whole managed-site template (site template edit patches parts).
  connection create             Add a destination as the Sites screen (reuses an unserved row, stamps the stack, auto-verifies custom sites).
  cafe24 board set              Set the Cafe24 board, updating the default shop's language routes too.
  wordpress category set        Set or clear the WordPress category.
  shopify access                State of a Shopify app-setup request and, once ready, the install link.
  shopify access request        Ask the Aeolo team to set up the store-specific Shopify app (the connect modal's request step).
`,
	"seo": `aeo seo <verb>

  audit             Show site technical SEO audit report
  audit run         Start a site foundation audit (--max-pages N, --channel-id <id>)
  audit poll <jobId>
                    Poll a background audit job
  indexing <id>     Toggle automatic Search Console/IndexNow indexing (--enabled true|false)
  probe             Probe live robots.txt, sitemap.xml, llms.txt, and IndexNow key
  sitemap status    Inspect sitemap configuration and status
  sitemap submit    Submit sitemap to search engines
  trend             Technical SEO score trend over time
  # from the command registry — generated, do not edit by hand
  indexnow key      Adopt the IndexNow key a site already serves (as the Indexing screen's key step).
  indexnow submit   Send a site's article URLs to IndexNow now (Bing/Naver/Yandex only — Google ignores IndexNow; does NOT replace GSC manual URL indexing).
  audit history     Past site-audit runs, optionally for one site (the audit tab's history).
  audit show        One past site-audit run in full.
  status            The Indexing screen's scope status: connection, sitemap linked in robots, on-read sitemap reconcile.
  audit latest      The latest audit for one site, as the audit tab.
`,
	"content": `aeo content <verb>

  list              List content items (--status, --limit, --offset)
  feed              Content Feed URLs + JSON Feed contract
  get <id>          Get article content (--head, --blocks, --block <id>)
  review <id>       Load review workspace (article + brand + audit context)
  review-run <id>   Queue a quality review (--key <UUID> required)
  review-result <id>
                    Read quality review status and result (--job <UUID> optional)
  approval <id>     Read current publication approval, fingerprint and blockers
  approve <id>      Record approval (--fingerprint <32 hex> --confirm required)
  import            Import an agent-written draft article (--title, --body or --body-file,
                    --type, --keywords, --language, --meta-description, --edition-of <id>,
                    --target-channel <id>, --folder /path or --folder-id <id>)
  generate          Start Aeolo server-side writing job (--prompt or --prompt-file,
                    --mode fast|default|deep, --language, --target-channel <id>, --folder /path)
  jobs              List active writing jobs (--all)
  update <id>       Update article (--status, --title, --meta-description, --keywords,
                    --body, --body-file, --patch "search>>>replace" [--yes],
                    --thumbnail-url <url>, --clear-thumbnail, --target-channel, --folder)
  preview <id>      Generate preview link
  deploy <id>       Publish approved article (--target shopify|blog|wordpress|cafe24|pangolingo, --channel <id>)
  redeploy <id>     Push current article back in place (--force)
  strategy          Show Content Strategy
  strategy update   Update Content Strategy (--manifest; warnings: --force --review-token)
  data-sources      Show Source Guide
  data-sources update
                    Update Source Guide (--data-sources; warnings: --force --review-token)
  reference analyze Analyze reference content (--url, --media, --language)
  reference style   Read selected reference style evidence (--url, --provider)
  reference poll <jobId>
                    Poll reference analysis job
  sources list      List registered content source channels
  sources youtube <url>
                    Verify YouTube video metadata and captions before embedding
  topics list       List active Topics (--include-archived)
  topics demand     Read Topic demand; run with 'topics demand run --max-credits <N>'
  topics next       Suggest the next article topic to write
  posts list        List channel posts (--platform, --status, --limit)
  # from the command registry — generated, do not edit by hand
  reference video              Analyze a short-form video URL (uses production credits)
  editions                     Write one locale edition of an article (--language en|ko|ja|zh-Hans|zh-Hant|es|id|vi|th|de|fr|hi|ar|it|nl|pl|ru required; uses production credits)
  posts get                    Get a channel post by ID
  posts delete                 Delete a channel post
  posts analyze                Queue channel/reference analysis from a URL (uses production credits)
  slug                         Change an article's URL slug
  unpublish                    Remove a deployed article from its platform (shopify/blog/wordpress/cafe24/pangolingo/lawtalk, auto-detected; --target to force) and reset it to draft
  delete                       Soft-delete an article (drops out of lists; restorable)
  jobs cancel                  Delete a finished writing job and its events (only when not pending/running — active jobs must finish or fail first)
  topics create                Create a manual first-class Topic
  topics demand run            Measure up to 30 stale Topics for 1 credit per batch
  topics demand poll           Read a demand measurement job and its coverage, including partial or unavailable results
  topics candidates            Start the demand-priced Topic candidate job (generate → price → rank, ~2-3 min)
  topics candidates poll       Poll a Topic candidate job; returns each candidate with its evidence and a --demand-token to create it with
  topics prompts               Write tracked Prompts for every active Topic that has none yet (~20-30 per run, capped by the plan's remaining slots)
  topics prompts poll          Poll a Topic prompt-generation job
  topics update                Update Topic name or description with optimistic concurrency
  topics archive               Archive an empty Topic; move active Prompts first
  topics restore               Restore an archived Topic with optimistic concurrency
  topics assign-prompts        Atomically reassign 1-100 same-domain Prompts to an active Topic
  reference delete             Delete a reference analysis job (or a reference-style/channel-voice job — auto-detected)
  reference-policy             Show how published articles render external evidence (standard = inline source links required; first_party = prose attribution, no outbound links)
  reference-policy update      Set the reference policy (--policy standard|first_party)
  research list                Research plans and their briefs (status, briefs written, sources).
  research log                 One research plan's run log.
  research write               Start writing the article for brief N of a research plan (credit-metered like content generate).
  research delete              Delete a research plan (the screen's rules on which plans may be deleted apply).
  planning allocation          Planning allocation: the topic mix ratios, expected revision and per-channel overrides.
  planning allocation set      Save the planning allocation (send the revisions you read; both are required for a channel override).
  planning allocation reset    Drop a channel's allocation override back to the domain default.
  planning settings            The composer's planning settings (method, language, channel defaults).
  planning preview             Next-topic candidates for one planning method, as the Planning screen previews them.
  planning choices             Topics queued as the next articles (the Planning screen's queue).
  planning theses              Build (or read cached) topic theses for a language and market, as the Planning screen does
  competitors list             Ranking of the websites AI answers cited (news media, directories and other brands' sites alike, by kind), with playbook status (active/archived)
  competitors show             One competitor's insights (what they publish and where they win).
  competitors learning         Stored cross-article learning for one competitor (never generated on read).
  competitors activate         Activate a competitor playbook.
  competitors archive          Archive a competitor playbook.
  competitors plan             Create a content plan from a competitor (as the screen's "plan from competitor").
  history                      An article's revision history (who/when/what changed).
  revision                     One stored revision of an article.
  revision restore             Restore an article to a stored revision (the current text is kept as a new revision).
  refresh                      Refresh state of a published article: the live text, the latest refresh job, its draft (compare before applying), applied refreshes and when the next one is allowed (28 days apart).
  refresh start                Start a refresh of a published article: writes an improved draft of the same article (same URL, same reader question) for review
  refresh apply                Replace the live article with its reviewed refresh draft and push it to the site
  refresh verify               Check that the live page now shows the applied refresh (fetches the public URL; the result is kept on the refresh)
  comments                     Comment threads on an article (anchors, messages, status).
  comments create              Start a comment thread on a quoted passage.
  comments reply               Reply in a comment thread.
  comments update              Resolve/reopen or edit a comment thread.
  comments delete              Delete a comment thread.
  schedule                     Book timed publishing for articles (the Articles screen's schedule)
  unschedule                   Cancel booked timed publishing.
  jobs stop                    Stop a writing job that is still running (content jobs cancel only deletes finished jobs).
  jobs retry                   Retry a failed writing job with its original inputs (credit-metered).
  edition manual               Add an empty locale edition to write by hand (no credits; content editions generates one).
  batch                        Change several articles at once, as the Articles screen's selection bar does.
  batch delete                 Delete several articles at once
  legal                        An article's regulatory/legal review state: submissions, findings and who approved.
  og-assets                    The cover frame and sharing-card template assets (logo, background, frame).
  og-preview                   Render the sharing-card/cover template preview for a sample title.
  journal                      Publication review journal: what was reviewed, changed and approved, or (--queue) what waits for review.
  writing review-language      The language reviewers read one blog destination's drafts in (the brand default unless that site overrides it).
  writing review-language set  Override the review language for one blog destination (the brand default is brand settings set writing_review_language).
  writing planning-overview    The planning overview the agent panel shows: what the next articles are built from, for the brand or one site.
  writing regulatory           One site's regulatory review setting (the brand default unless that site overrides it).
  writing regulatory set       Override the regulatory review for one site.
  writing inputs               Which inputs writing uses (brand notes, strategy, sources, web search…) and their state.
  writing inputs set           Turn one writing input on/off or change it, as the screen's switchboard.
  writing web-search           Web research scope for writing (allowed/blocked sources).
  writing web-search set       Save the web research scope
  sources documents            Ingested source documents (articles, videos, Drive docs).
  sources document             One ingested source document.
  sources suggestions          Suggested source candidates and which are reserved.
  sources add                  Register a source channel (site, YouTube, Instagram…).
  sources update               Mark a source as the brand's own channel or someone else's.
  sources usage                Switch a source on or off for writing.
  sources delete               Remove a source channel from the library.
  sources article              Ingest one web article as a source document.
  sources video                Ingest one video (transcript) as a source document.
  sources convert              Turn a source document into an article draft, as the screen's convert.
  sources reserve              Reserve a suggested source for the next article.
  sources unreserve            Release a reserved source.
  topic-preview                The topic the composer would write next for one language and destination.
  journal approve              The review journal's general publication approval for an article (not the professional legal approval)
  family                       An article's language family: the original and every edition with status (the edition switcher).
  schema                       The structured data (JSON-LD) the article ships with.
  images                       Images linked to an article (the thumbnail picker).
  pull-wordpress               Copy the live WordPress post back into the article (the fix when a redeploy refuses with REMOTE_MODIFIED).
  unpublish-pangolingo         Withdraw an article and its editions from a Pango Lingo newsroom (the dashboard route; content unpublish now also reaches Pango Lingo through it).
  competitors merges           Competitor merge groups (names merged into one brand), revision and rebuild job.
  competitors merge            Merge competitor names into one brand, as the rankings card.
  competitors unmerge          Undo a competitor merge.
  competitors blocklist        Excluded competitor names for this domain (brand_name_blocklist) and rebuild status.
  competitors block            Exclude a non-brand or unwanted competitor name from visibility rankings and future extraction.
  competitors unblock          Restore an excluded competitor name back into rankings.
  planning strategist          The planning strategist's plan and its conversation (/contents/strategist).
  planning strategist ask      One turn of the planning strategist (it may revise the plan).
  sources videos               A source channel's videos with ingest state (the video picker).
  sources collect              Collect an Instagram source channel now.
  sources reserve-item         Reserve a source item that has no candidate row yet.
  sources brief                Pull a writing brief out of a source document.
  sources drive-folder         Register a Google Drive folder as a source channel.
  sources drive-document       Import one Google Drive document as a source document.
  reference jobs               Reference analysis jobs for one media type (visual_asset, instagram_reels, …), as the reference panels list them.
  writing models               Which AI vendor writes each writing stage.
  competitors track            Track a competitor for comparison (the comparison picker's add).
  competitors tracked          Tracked competitors as the comparison picker lists them.
  search                       The Articles list with every filter, sort and page the screen uses
  detail                       The whole article row as the editor loads it, with its source documents.
  performance                  An article's performance panel: citations, traffic, Search Console, reading.
  jobs all                     Writing jobs as the screen lists them, with events and config.
  patch                        Edit an article with every field the editor saves.
  begin-edit                   Open a review revision of an approved article without touching the live version.
  draft                        Create a blank draft (the New article button).
  approve-deploy               Approve and deploy an article in one step, as the Articles screen.
  publish-at                   Publish to a destination, or mark the article published at an external URL.
  comments agent               Ask the editor's AI to answer a comment thread with a proposed patch (chat-metered).
  publish thumbnail            Push only the cover image to the live post (body and title untouched).
  publish batch                Deploy several articles to one destination at once.
  publish shopify              Deploy to Shopify as the screen (also hosted-published articles).
  writing documents            The three writing documents (notes, strategy, policy) and their snapshot hash.
  writing documents save       Review or save one writing document with the screen's stale-check.
  posts update                 Edit a social post as its detail panel saves it.
`,
	"images": `aeo images <verb>

  gallery           List generated gallery assets (--type image|video, --limit N)
  upload            Upload a local image to the thumbnail bucket (no credits)
                    Required: --file <path> (--content <id>, --mime-type)
  generate          Generate cover/gallery image(s) (credit-metered)
                    Required: --prompt <text> or --recommend <contentId>
                    Optional: --product <id,id>, --subject-policy feature|ambient,
                              --subject-ref url,url, --style-ref url,url, --ref url,url, --brand-style,
                              --model nano-banana-2-1|nano-banana-pro|gpt-image-2|gpt-image-2-5-flare,
                              --sweep N, --aspect 16:9, --resolution
  swap              Composite ONE catalog product into a reference scene
                    Required: --content <id>, --product <id>, --reference <url>
  poll <jobId...>   Check status + result URLs of visual generation jobs
  style             Show visual style guide and mood board
  style update      Update visual style guide (--description, --keywords)
  link              Link a gallery image to an article
  # from the command registry — generated, do not edit by hand
  set-thumbnail     Pin an external thumbnail URL after validating image size
  gallery delete    Delete a generated gallery asset by ID
  gallery browse    The gallery with the screen's paging and date filters.
  style save        Save the visual style with every field the screen edits.
`,
	"automation": `aeo automation <verb>

  schedules         List visibility and content automation schedules
  schedules set     Update an automation schedule
  calendar          View upcoming scheduled runs (--month YYYY-MM)
  # from the command registry — generated, do not edit by hand
  schedules save    Save Automation schedules with every field the screen edits (per-destination target_channel_id, engines, articleLength, locales, reference, hero_sweep, research/locale task rows)
`,
	"reports": `aeo reports <verb>

  monthly           Read stored monthly report (--month YYYY-MM | --start/--end, --time-zone)
  check <checkId>   Read stored report for one visibility check
  opportunities     Read top visibility + Search Console opportunities (--limit N)
  share             Issue a protected share link for the Reports dashboard
  snapshot          Freeze a rendered report (--type, --html, --access-mode, --password, --expires)
  pdf               Download a PDF report (--month YYYY-MM)
  delivery          Show email report delivery settings
  layouts           List saved report layout presets
  discover          List Discover research sessions
  # from the command registry — generated, do not edit by hand
  pdf-html          Render self-contained HTML to an A4/Letter PDF via the server Playwright engine (SSRF-guarded, SHA-256 idempotent cache) and return a temporary signed download URL (1 hour)
  delivery set      Turn report emails on/off and replace recipients, language and time zone
  layout-create     Save a report layout preset (a report template): {name,spec:{version:2,blocks:[{id,type:"section",section,width:"full"|"half"}],only?:true,period?:"latest"|"this_month"|"last_month"|"last_7"|"last_30"|"last_90"}}
  layout-update     Update a report layout preset
  discover show     Read one Discover research session's stored findings, scores, demand data, URL audits, and shareable report links.
`,
	"team": `aeo team <verb>

  show              Show your team, members, pending invitations, and joined teams
  members           List members of the selected domain
  invite            Invite a teammate (--email <email> --role editor|viewer)
  role <userId>     Update teammate role (--role editor|viewer)
  remove <userId>   Remove a teammate
  invitations       List your pending team invitations
  rename            Rename your team (--name <name>)
  # from the command registry — generated, do not edit by hand
  members invitations    Pending invitations of this domain (email, role, expiry)
  invite-link            Create a one-time team invite link with no email and no mail
  invite-cancel          Cancel a pending invitation to your team.
  leave                  Leave a team you joined (owner_id from 'team show')
  members invite         Invite to this domain only; for every domain of the team use 'team invite'
  members invite-link    Create an invite link addressed to one email, without sending mail
  members invite-cancel  Cancel a pending invitation.
  members role           Change a member's role (owners only; the last owner cannot be demoted)
  members remove         A team member is removed with 'team remove'
  invitations decline    Decline an invitation addressed to the signed-in user.
  invitations accept     Accept an invitation from its link token (joins that brand).
`,
	"account": `aeo account <verb>

  whoami            Show signed-in user (email, tier, trial days)
  subscription      Show current subscription, tier, and credit balance (--full)
  ledger            Show credit ledger entries (--days 30, --full)
  plans             Show purchasable plans and pricing
  me                Show user profile metadata
  chat-usage        Show agent chat usage meter for the selected domain
  feedback <msg>    Send feedback or bug report to the Aeolo team
  # from the command registry — generated, do not edit by hand
  agency-request    Join the execution-agency matching waitlist (Earned Media early access)
`,
	"diag": `aeo diag <verb>

  report            Report CLI execution diagnostics (--command <cmd>, --status-code, --response-body, --context)
`,
	"screens": `aeo screens [<noun>]

  List dashboard-screen commands, optionally filtered by canonical noun.
`,
	"auth": `aeo auth <verb>

  login             Authenticate via browser (--api-base)
  status            Show credentials
  logout            Clear credentials
`,
}

func printSubUsage(cmd string) {
	if u, ok := subUsage[cmd]; ok {
		fmt.Print(u)
	} else {
		fmt.Print(usage)
	}
}

// buildContentGetPath narrows what a read pulls back.
//
// The default is the whole article, and for an agent checking one paragraph
// that is thousands of characters of input window spent on text it will not
// use — the one budget that cannot be topped up. --blocks lists the article as
// addressable blocks, --block returns one of them verbatim (and a block's
// source is exactly what a --patch anchor needs), --head returns metadata plus
// a short preview for a state check.
func buildContentGetPath(id string, args []string) string {
	path := "/content/" + id
	params := url.Values{}
	if hasFlag(args, "--head") {
		params.Set("head", "true")
	}
	if hasFlag(args, "--blocks") {
		params.Set("blocks", "true")
	}
	if v := findFlag(args, "--block"); v != "" {
		params.Set("block", v)
	}
	if len(params) == 0 {
		return path
	}
	return path + "?" + params.Encode()
}

// confirmPatch shows the exact rewrite and waits for a yes.
//
// Returns true without prompting when --yes is passed or stdin is not a
// terminal: a piped or CI invocation has nobody to answer, and blocking there
// would hang rather than protect anything.
func confirmPatch(search, replace string, args []string) bool {
	if hasFlag(args, "--yes", "-y") {
		return true
	}
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) == 0 {
		return true
	}

	fmt.Fprintln(os.Stderr, "\nProposed edit:")
	fmt.Fprintf(os.Stderr, "  - %s\n", truncateForPrompt(search))
	if strings.TrimSpace(replace) == "" {
		fmt.Fprintln(os.Stderr, "  + (deleted)")
	} else {
		fmt.Fprintf(os.Stderr, "  + %s\n", truncateForPrompt(replace))
	}
	fmt.Fprint(os.Stderr, "\nApply? [y/N] ")

	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true
	default:
		return false
	}
}

func truncateForPrompt(value string) string {
	collapsed := strings.Join(strings.Fields(value), " ")
	const max = 240
	if len(collapsed) <= max {
		return collapsed
	}
	return collapsed[:max] + "…"
}

func positiveIntFlag(args []string, name string, required bool) (int, bool, error) {
	raw := findFlag(args, name)
	if raw == "" {
		if required {
			return 0, false, fmt.Errorf("%s is required", name)
		}
		return 0, false, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, false, fmt.Errorf("%s must be a positive integer", name)
	}
	return value, true, nil
}

func topicMutationBody(args []string, status string) ([]byte, error) {
	revision, _, err := positiveIntFlag(args, "--revision", true)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"revision": revision}
	if status != "" {
		body["status"] = status
	} else {
		if hasFlag(args, "--name") {
			name := strings.TrimSpace(findFlag(args, "--name"))
			if name == "" {
				return nil, fmt.Errorf("--name cannot be empty")
			}
			body["name"] = name
		}
		if hasFlag(args, "--description") {
			body["description"] = findFlag(args, "--description")
		}
		if len(body) == 1 {
			return nil, fmt.Errorf("--name or --description is required")
		}
	}
	data, _ := json.Marshal(body)
	return data, nil
}

func main() {
	args, leadingDomain := liftLeadingDomainFlag(normalizeContentApprovalArgs(os.Args[1:]))
	if len(args) == 0 {
		fmt.Print(usage)
		return
	}

	domainID := findFlag(args, "-d", "--domain")
	if domainID == "" {
		domainID = leadingDomain
	}
	cmd := args[0]
	if cmd != "update" && cmd != "help" && cmd != "--help" && !wantsHelp(args) {
		defer checkLatestVersion()
	}

	switch cmd {
	case "--version", "-V":
		fmt.Printf("aeo %s (native)\n", version)
	case "--help", "help":
		if len(args) > 1 {
			proxyCommand(args, domainID)
			return
		}
		fmt.Print(usage)

	// ── domain ──
	case "domain":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage("domain")
			return
		}
		switch args[1] {
		case "switch":
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, "Usage: aeo domain switch <id>")
				fmt.Fprintln(os.Stderr, "Run `aeo domain list` to see available domains.")
				os.Exit(1)
			}
			cfg := readConfig()
			cfg.DomainID = args[2]
			writeConfig(cfg)
			fmt.Printf("✓ Switched to domain %s\n", args[2])
		default:
			proxyCommand(args, domainID)
		}

	// ── brand / visibility / traffic / seo / automation / reports / team / diag ──
	case "brand", "visibility", "traffic", "seo", "automation", "reports", "team", "diag":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage(cmd)
			return
		}
		proxyCommand(args, domainID)

	// ── screens ──
	case "screens":
		if wantsHelp(args) {
			printSubUsage("screens")
			return
		}
		proxyCommand(args, domainID)

	// ── account ──
	case "account":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage("account")
			return
		}
		proxyCommand(args, domainID)

	// ── agent ──
	case "agent":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage("agent")
			return
		}
		switch args[1] {
		case "ask", "approve", "result":
			runAgentConversation(args, domainID)
		default:
			proxyCommand(args, domainID)
		}

	// ── sites ──
	case "sites":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage("sites")
			return
		}
		switch args[1] {
		case "connect":
			requireArg(args, 2, "aeo sites connect <id>")
			connectChannel(args[2], domainID)
		default:
			proxyCommand(args, domainID)
		}

	// ── pages ──
	case "pages":
		runPagesCommand(args, domainID)

	// ── images ──
	case "images":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage("images")
			return
		}
		switch args[1] {
		case "upload":
			filePath := findFlag(args, "--file", "--path")
			if filePath == "" {
				proxyCommand(args, domainID)
				return
			}
			data, err := os.ReadFile(filePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Could not read file: %v\n", err)
				os.Exit(1)
			}
			mime := findFlag(args, "--mime-type", "--mime")
			if mime == "" {
				switch strings.ToLower(filepath.Ext(filePath)) {
				case ".jpg", ".jpeg":
					mime = "image/jpeg"
				case ".png":
					mime = "image/png"
				case ".webp":
					mime = "image/webp"
				default:
					mime = http.DetectContentType(data)
				}
			}
			body := map[string]any{
				"base64":   base64.StdEncoding.EncodeToString(data),
				"mimeType": mime,
			}
			if c := findFlag(args, "--content", "--content-id"); c != "" {
				body["contentId"] = c
			}
			b, _ := json.Marshal(body)
			run("/image/upload", "POST", b, domainID)
		default:
			proxyCommand(args, domainID)
		}

	// ── content ──
	case "content":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage("content")
			return
		}
		sub := args[1]
		switch sub {
		case "generate", "write":
			prompt := findFlag(args, "--prompt")
			if v := findFlag(args, "--prompt-file"); v != "" {
				raw, err := os.ReadFile(v)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error reading prompt file: %s\n", err)
					os.Exit(1)
				}
				prompt = string(raw)
			}
			prompt = strings.TrimSpace(prompt)
			if prompt == "" {
				fmt.Fprintln(os.Stderr, "Error: --prompt or --prompt-file is required")
				os.Exit(1)
			}
			if !carriesOnly(args, "--prompt", "--prompt-file", "--media", "--language", "--channel-voice-reference",
				"--target-channel", "--channel", "--folder", "--folder-id") {
				proxyCommand(withPromptText(args, prompt), domainID)
				return
			}
			body := map[string]any{"prompt": prompt}
			if v := findFlag(args, "--media"); v != "" {
				body["media"] = v
			}
			if v := findFlag(args, "--language"); v != "" {
				body["language"] = v
			}
			if v := findFlag(args, "--channel-voice-reference"); v != "" {
				body["channelVoiceReference"] = v
			}
			applyWritingDestination(body, args)
			b, _ := json.Marshal(body)
			run("/content/writing-jobs", "POST", b, domainID)
		case "get":
			requireArg(args, 2, "aeo content get <id>")
			run(buildContentGetPath(args[2], args), "GET", nil, domainID)
		case "review":
			requireArg(args, 2, "aeo content review <id>")
			run("/content/"+args[2]+"/review", "GET", nil, domainID)
		case "review-run", "review-result", "approval", "approve":
			runContentReviewCommand(args, domainID)
		case "update":
			requireArg(args, 2, "aeo content update <id>")
			body := map[string]any{}
			if v := findFlag(args, "--status"); v != "" {
				body["status"] = v
			}
			if v := findFlag(args, "--deploy-status"); v != "" {
				body["deploy_status"] = v
			}
			if v := findFlag(args, "--title"); v != "" {
				body["title"] = v
			}
			if v := findFlag(args, "--meta-description"); v != "" {
				body["meta_description"] = v
			}
			if v := findFlag(args, "--keywords"); v != "" {
				var kw []string
				for _, k := range strings.Split(v, ",") {
					if t := strings.TrimSpace(k); t != "" {
						kw = append(kw, t)
					}
				}
				body["target_keywords"] = kw
			}
			if v := findFlag(args, "--body-file"); v != "" {
				raw, err := os.ReadFile(v)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error reading body file: %s\n", err)
					os.Exit(1)
				}
				body["content"] = string(raw)
			}
			if v := findFlag(args, "--body"); v != "" {
				body["content"] = v
			}
			if v := findFlag(args, "--patch"); v != "" {
				parts := strings.SplitN(v, ">>>", 2)
				if len(parts) != 2 {
					fmt.Fprintf(os.Stderr, "Error: --patch format must be \"search>>>replace\"\n")
					os.Exit(1)
				}
				if !confirmPatch(parts[0], parts[1], args) {
					fmt.Fprintln(os.Stderr, "Cancelled — nothing was written.")
					os.Exit(1)
				}
				body["patches"] = []map[string]string{{"search": parts[0], "replace": parts[1]}}
			}
			clearThumb := false
			for _, a := range args {
				if a == "--clear-thumbnail" {
					clearThumb = true
					break
				}
			}
			if clearThumb {
				body["thumbnail_url"] = nil
			} else if v := findFlag(args, "--thumbnail-url"); v != "" {
				body["thumbnail_url"] = v
			}
			if v := findFlag(args, "--target-channel", "--channel"); v != "" {
				body["target_channel_id"] = v
			}
			if v := findFlag(args, "--folder"); v != "" {
				body["hosted_folder_path"] = v
			}
			if v := findFlag(args, "--folder-id"); v != "" {
				body["hosted_folder_id"] = v
			}
			data, _ := json.Marshal(body)
			run("/content/"+args[2], "PATCH", data, domainID)
		case "import":
			title := findFlag(args, "--title")
			if title == "" {
				fmt.Fprintf(os.Stderr, "Error: --title is required.\nUsage: aeo content import --title \"...\" --body \"...\" [--type blog] [--keywords \"k1,k2\"]\n")
				os.Exit(1)
			}
			bodyContent := findFlag(args, "--body")
			if v := findFlag(args, "--body-file"); v != "" {
				raw, err := os.ReadFile(v)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error reading body file: %s\n", err)
					os.Exit(1)
				}
				bodyContent = string(raw)
			}
			if bodyContent == "" {
				fmt.Fprintf(os.Stderr, "Error: --body or --body-file is required.\n")
				os.Exit(1)
			}
			importBody := map[string]any{
				"title":   title,
				"content": bodyContent,
			}
			if v := findFlag(args, "--type"); v != "" {
				importBody["articleType"] = v
			}
			if v := findFlag(args, "--keywords"); v != "" {
				var kw []string
				for _, k := range strings.Split(v, ",") {
					if t := strings.TrimSpace(k); t != "" {
						kw = append(kw, t)
					}
				}
				importBody["targetKeywords"] = kw
			}
			if v := findFlag(args, "--language"); v != "" {
				importBody["language"] = v
			}
			if v := findFlag(args, "--rationale"); v != "" {
				importBody["rationale"] = v
			}
			if v := findFlag(args, "--meta-description"); v != "" {
				importBody["metaDescription"] = v
			}
			if v := findFlag(args, "--sources"); v != "" {
				var sources []map[string]any
				if err := json.Unmarshal([]byte(v), &sources); err != nil {
					fmt.Fprintf(os.Stderr, "Error: --sources must be valid JSON array: %s\n", err)
					os.Exit(1)
				}
				importBody["sources"] = sources
			}
			applyWritingDestination(importBody, args)
			applyEditionOf(importBody, args)
			importJSON, _ := json.Marshal(importBody)
			run("/content/import", "POST", importJSON, domainID)
		case "topics":
			if len(args) >= 3 && args[2] == "demand" {
				if len(args) > 3 && args[3] == "run" {
					raw := findFlag(args, "--max-credits")
					budget, err := strconv.Atoi(raw)
					if raw == "" || err != nil || budget < 0 || budget > 100 {
						fmt.Fprintln(os.Stderr, "Error: --max-credits is required and must be an integer from 0 to 100")
						os.Exit(1)
					}
				}
				if len(args) > 3 && args[3] == "poll" && (len(args) < 5 || strings.TrimSpace(args[4]) == "" || strings.HasPrefix(args[4], "-")) {
					fmt.Fprintln(os.Stderr, "Error: jobId required. Usage: aeo content topics demand poll <jobId>")
					os.Exit(1)
				}
			}
			proxyCommand(args, domainID)
		default:
			if len(sub) == 36 && strings.Count(sub, "-") == 4 {
				run("/content/"+sub, "GET", nil, domainID)
			} else {
				proxyCommand(args, domainID)
			}
		}

	// ── prompts ──
	case "prompts":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage("prompts")
			return
		}
		switch args[1] {
		case "list":
			path, err := buildPromptsListPath(args)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error: "+err.Error())
				os.Exit(1)
			}
			run(path, "GET", nil, domainID)
		case "generate":
			activeDomainID := domainID
			if activeDomainID == "" {
				activeDomainID = resolveCredentials().DomainID
			}
			body, err := buildPromptsGenerateBody(args, activeDomainID)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error: "+err.Error())
				os.Exit(1)
			}
			runAPI("/score/prompts", "POST", body)
		case "add":
			lang := findFlag(args, "--language")
			if lang == "" {
				lang = "en"
			}
			defaults := map[string]string{
				"language":   lang,
				"stage":      findFlag(args, "--stage"),
				"query_form": findFlag(args, "--query-form"),
			}
			segments := splitCSV(findFlag(args, "--segment"))

			if raw := findFlag(args, "--prompts-json"); raw != "" {
				body, err := buildPromptsBatchJSON(raw, defaults, segments)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error: "+err.Error())
					os.Exit(1)
				}
				run("/prompts", "POST", body, domainID)
				return
			}

			prompt := findFlag(args, "--prompt")
			if prompt == "" {
				fmt.Fprintln(os.Stderr, "Error: --prompt or --prompts-json required")
				os.Exit(1)
			}
			body := buildPromptJSON(map[string]string{
				"prompt":     prompt,
				"language":   lang,
				"stage":      findFlag(args, "--stage"),
				"query_form": findFlag(args, "--query-form"),
			}, segments)
			run("/prompts", "POST", body, domainID)
		case "update":
			requireArg(args, 2, "aeo prompts update <id>")
			if !carriesOnly(args, "--prompt", "--stage", "--query-form", "--status", "--segment") {
				proxyCommand(args, domainID)
				return
			}
			status := findFlag(args, "--status")
			if status != "" && status != "tracked" && status != "untracked" {
				fmt.Fprintln(os.Stderr, "Error: --status must be tracked or untracked")
				os.Exit(1)
			}
			body := buildPromptJSON(map[string]string{
				"prompt":     findFlag(args, "--prompt"),
				"stage":      findFlag(args, "--stage"),
				"query_form": findFlag(args, "--query-form"),
				"status":     status,
			}, splitCSV(findFlag(args, "--segment")))
			run("/prompts/"+args[2], "PATCH", body, domainID)
		case "delete":
			requireArg(args, 2, "aeo prompts delete <id>")
			run("/prompts/"+args[2], "DELETE", nil, domainID)
		default:
			proxyCommand(args, domainID)
		}

	// ── auth ──
	case "auth":
		if len(args) < 2 || wantsHelp(args) {
			printSubUsage("auth")
			return
		}
		switch args[1] {
		case "status":
			cfg := readConfig()
			envKey := os.Getenv("AEOLO_API_KEY")
			envDomain := os.Getenv("AEOLO_DOMAIN_ID")
			envBase := os.Getenv("AEOLO_API_BASE")

			activeKey := strOr(envKey, cfg.APIKey)
			activeDomain := strOr(envDomain, cfg.DomainID)
			activeBase := strOr(envBase, strOr(cfg.APIBase, "https://api.aeolo.io"))
			oauthSession := envKey == "" && cfg.RefreshToken != ""

			if activeKey == "" && !oauthSession {
				fmt.Println("Not logged in. Run: aeo auth login")
				return
			}

			src := func(env, cfgVal string) string {
				if env != "" {
					return "env"
				}
				if cfgVal != "" {
					return "config"
				}
				return "—"
			}

			hint := activeKey
			if len(hint) > 12 {
				hint = hint[:12]
			}

			fmt.Println("Logged in")

			if whoamiRaw, err := callConnector("/whoami", "GET", nil, ""); err == nil && whoamiRaw != "" {
				var whoami struct {
					Email              string `json:"email"`
					Tier               string `json:"tier"`
					TrialDaysRemaining *int   `json:"trial_days_remaining"`
					Data               struct {
						Email              string `json:"email"`
						Tier               string `json:"tier"`
						TrialDaysRemaining *int   `json:"trial_days_remaining"`
					} `json:"data"`
				}
				if json.Unmarshal([]byte(whoamiRaw), &whoami) == nil {
					email := strOr(whoami.Email, whoami.Data.Email)
					tier := strOr(whoami.Tier, whoami.Data.Tier)
					trial := whoami.TrialDaysRemaining
					if trial == nil {
						trial = whoami.Data.TrialDaysRemaining
					}
					if email != "" {
						fmt.Printf("  Email:    %s\n", email)
					}
					if tier != "" {
						fmt.Printf("  Tier:     %s\n", tier)
					}
					if trial != nil {
						fmt.Printf("  Trial:    %d day(s) remaining\n", *trial)
					}
				}
			}

			if oauthSession {
				fmt.Println("  Session:  OAuth (auto-refreshing)")
			} else {
				fmt.Printf("  API key:  %s...  (%s)\n", hint, src(envKey, cfg.APIKey))
			}
			if activeDomain == "" {
				fmt.Printf("  Domain:   (not set)  (%s)\n", src(envDomain, cfg.DomainID))
			} else {
				fmt.Printf("  Domain:   %s  (%s)\n", activeDomain, src(envDomain, cfg.DomainID))
			}
			fmt.Printf("  API base: %s  (%s)\n", activeBase, src(envBase, cfg.APIBase))
			fmt.Printf("  Config:   %s\n", configPath())

			if envDomain != "" && cfg.DomainID != "" && envDomain != cfg.DomainID {
				fmt.Printf("\n  ⚠ Config domain (%s) overridden by AEOLO_DOMAIN_ID env var.\n", cfg.DomainID)
				fmt.Println("    Use --domain to override, or unset the env var.")
			}
			if envKey != "" && cfg.APIKey != "" && envKey != cfg.APIKey {
				fmt.Println("  ⚠ Config API key overridden by AEOLO_API_KEY env var.")
			}

		case "logout":
			writeConfig(Config{})
			fmt.Println("Credentials cleared.")

		case "login":
			apiBase := findFlag(args, "--api-base")
			if apiBase == "" {
				apiBase = "https://api.aeolo.io"
			}
			authLogin(apiBase)

		default:
			fmt.Fprintf(os.Stderr, "Unknown auth command: %s\n", args[1])
			os.Exit(1)
		}

	// ── update ──
	case "update":
		selfUpdate()

	default:
		proxyCommand(args, domainID)
	}
}

// ── Auth Login (device flow) ────────────────────────────────────────────────

func authLogin(apiBase string) {
	// Step 1: request device code — token_type: oauth asks the server for a
	// short-lived access token + rotating refresh token instead of a static atok.
	resp, err := http.Post(apiBase+"/auth/device/code", "application/json",
		bytes.NewReader([]byte(`{"token_type":"oauth"}`)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		fmt.Fprintf(os.Stderr, "Error: HTTP %d: %s\n", resp.StatusCode, truncate(string(body), 200))
		os.Exit(1)
	}

	var deviceResp struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		Interval        int    `json:"interval"`
	}
	json.Unmarshal(body, &deviceResp)
	if deviceResp.Interval == 0 {
		deviceResp.Interval = 5
	}

	// Step 2: open browser
	activateURL := deviceResp.VerificationURI + "?code=" + deviceResp.UserCode
	fmt.Printf("\n  Opening browser to %s\n", activateURL)
	fmt.Println("  If it didn't open, visit the URL above.")
	fmt.Printf("\n  Code: \033[1m%s\033[0m\n\n", deviceResp.UserCode)
	openBrowser(activateURL)

	// Step 3: poll for token
	fmt.Print("  Waiting for authentication...")
	for {
		time.Sleep(time.Duration(deviceResp.Interval) * time.Second)
		fmt.Print(".")

		tokenBody, _ := json.Marshal(map[string]string{"device_code": deviceResp.DeviceCode})
		tokenResp, err := http.Post(apiBase+"/auth/device/token", "application/json", bytes.NewReader(tokenBody))
		if err != nil {
			continue
		}

		tokenRespBody, _ := io.ReadAll(tokenResp.Body)
		tokenResp.Body.Close()

		if tokenResp.StatusCode == 428 {
			// authorization_pending — keep polling
			continue
		}

		if tokenResp.StatusCode >= 400 {
			fmt.Fprintf(os.Stderr, "\nError: HTTP %d: %s\n", tokenResp.StatusCode, truncate(string(tokenRespBody), 200))
			os.Exit(1)
		}

		// Success — parse credentials + domains
		var result struct {
			Data struct {
				Token        string `json:"token"`
				TokenType    string `json:"token_type"`
				AccessToken  string `json:"access_token"`
				RefreshToken string `json:"refresh_token"`
				ExpiresIn    int64  `json:"expires_in"`
				Domains      []struct {
					ID     string `json:"id"`
					Domain string `json:"domain"`
					Name   string `json:"name"`
				} `json:"domains"`
			} `json:"data"`
		}
		json.Unmarshal(tokenRespBody, &result)

		cfg := Config{DomainID: ""}
		oauthSession := result.Data.TokenType == "oauth" && result.Data.AccessToken != ""
		if oauthSession {
			cfg.AccessToken = result.Data.AccessToken
			cfg.RefreshToken = result.Data.RefreshToken
			if result.Data.ExpiresIn > 0 {
				cfg.TokenExpiry = time.Now().Unix() + result.Data.ExpiresIn
			}
		} else {
			// Older servers still hand out a static atok.
			cfg.APIKey = result.Data.Token
		}
		if apiBase != "https://api.aeolo.io" {
			cfg.APIBase = apiBase
		}
		if len(result.Data.Domains) > 0 {
			cfg.DomainID = result.Data.Domains[0].ID
		}
		writeConfig(cfg)

		fmt.Println()
		fmt.Println("✓ Logged in")
		if oauthSession {
			fmt.Println("  Session: OAuth (auto-refreshing)")
		} else if len(result.Data.Token) > 12 {
			fmt.Printf("  API key: %s...\n", result.Data.Token[:12])
		}
		if len(result.Data.Domains) > 0 {
			d := result.Data.Domains[0]
			name := d.Name
			if name == "" {
				name = d.Domain
			}
			fmt.Printf("  Domain:  %s (%s)\n", name, d.ID)
		}
		fmt.Printf("  Config:  %s\n\n", configPath())
		return
	}
}

func openBrowser(url string) {
	var cmd string
	var cmdArgs []string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		cmdArgs = []string{url}
	case "windows":
		cmd = "cmd"
		cmdArgs = []string{"/c", "start", "", url}
	default:
		cmd = "xdg-open"
		cmdArgs = []string{url}
	}
	exec.Command(cmd, cmdArgs...).Start()
}

func requireArg(args []string, idx int, usage string) {
	if len(args) <= idx {
		fmt.Fprintf(os.Stderr, "Usage: %s\n", usage)
		os.Exit(1)
	}
}

// ── Channel Connect (OAuth) ────────────────────────────────────────────────

func connectChannel(channelID, domainOverride string) {
	creds := resolveCredentials()
	if creds.APIKey == "" {
		fmt.Fprintln(os.Stderr, "Not logged in. Run: aeo auth login")
		os.Exit(1)
	}

	did := domainOverride
	if did == "" {
		did = creds.DomainID
	}
	if did == "" {
		fmt.Fprintln(os.Stderr, "No domain set. Use --domain or run: aeo domain switch <id>")
		os.Exit(1)
	}

	// Get OAuth URL via connector API
	authURL := fmt.Sprintf("%s/v2/connector/domains/%s/social/auth-url?channelId=%s&platform=auto", creds.APIBase, did, channelID)
	authResp, err := doAPIRequest(authURL, "GET", nil, creds.APIKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting OAuth URL: %s\n", err)
		os.Exit(1)
	}

	var authResult struct {
		AuthUrl string `json:"authUrl"`
	}
	json.Unmarshal(authResp, &authResult)

	if authResult.AuthUrl == "" {
		fmt.Fprintf(os.Stderr, "Error: No auth URL returned. Response: %s\n", truncate(string(authResp), 200))
		os.Exit(1)
	}

	fmt.Printf("\n  Opening browser to authorize...\n")
	fmt.Printf("  If it didn't open, visit this URL:\n\n")
	fmt.Printf("  %s\n\n", authResult.AuthUrl)
	openBrowser(authResult.AuthUrl)
	fmt.Println("  Complete the authorization in your browser.")
	fmt.Println("  You'll be redirected to the dashboard when done.")
}

func doAPIRequest(url, method string, body []byte, apiKey string) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(respBody), 200))
	}
	return respBody, nil
}

// ── Self Update ────────────────────────────────────────────────────────────

type selfUpdateMethod string

const (
	selfUpdateDirect   selfUpdateMethod = "direct"
	selfUpdateHomebrew selfUpdateMethod = "homebrew"
)

type selfUpdatePlan struct {
	Method         selfUpdateMethod
	ExecutablePath string
	InstallDir     string
}

func buildSelfUpdatePlan(executablePath string, evalSymlinks func(string) (string, error)) (selfUpdatePlan, error) {
	if strings.TrimSpace(executablePath) == "" {
		return selfUpdatePlan{}, fmt.Errorf("could not determine the running aeo executable")
	}
	absPath, err := filepath.Abs(executablePath)
	if err != nil {
		return selfUpdatePlan{}, fmt.Errorf("resolve executable path: %w", err)
	}
	resolvedPath, err := evalSymlinks(absPath)
	if err != nil {
		return selfUpdatePlan{}, fmt.Errorf("resolve executable symlink %s: %w", absPath, err)
	}

	plan := selfUpdatePlan{ExecutablePath: absPath}
	canonicalPath := filepath.ToSlash(resolvedPath)
	const cellarMarker = "/Cellar/aeo/"
	if strings.Contains(canonicalPath, cellarMarker) {
		plan.Method = selfUpdateHomebrew
		absSlashPath := filepath.ToSlash(absPath)
		if idx := strings.Index(absSlashPath, cellarMarker); idx >= 0 {
			plan.ExecutablePath = filepath.FromSlash(absSlashPath[:idx] + "/opt/aeo/bin/aeo")
		}
		return plan, nil
	}

	plan.Method = selfUpdateDirect
	plan.InstallDir = filepath.Dir(absPath)
	return plan, nil
}

func runningCommandPath() (string, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Abs(executablePath)
}

func latestReleaseVersion() (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodHead, "https://github.com/aeolo-ai/aeo/releases/latest", nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("resolve latest release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return "", fmt.Errorf("resolve latest release: HTTP %d", resp.StatusCode)
	}

	const marker = "/releases/tag/"
	path := resp.Request.URL.Path
	idx := strings.LastIndex(path, marker)
	if idx < 0 {
		return "", fmt.Errorf("resolve latest release: unexpected URL %s", resp.Request.URL.String())
	}
	latest := strings.TrimPrefix(strings.Trim(path[idx+len(marker):], "/"), "v")
	if latest == "" {
		return "", fmt.Errorf("resolve latest release: empty version")
	}
	return latest, nil
}

func runUpdateCommand(cmd *exec.Cmd) error {
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func isValidReleaseVersion(v string) bool {
	if v == "" {
		return false
	}
	for _, r := range v {
		if !(r >= '0' && r <= '9') && !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && r != '.' && r != '-' {
			return false
		}
	}
	return true
}

func installDirectUpdate(plan selfUpdatePlan, targetVersion string) error {
	if !isValidReleaseVersion(targetVersion) {
		return fmt.Errorf("refusing to update: unexpected version format %q", targetVersion)
	}
	// Pinned to the release tag being installed, not the mutable main branch —
	// otherwise every `aeo update` trusts whatever main currently holds.
	installScriptURL := fmt.Sprintf("https://github.com/aeolo-ai/aeo/releases/download/v%s/install.sh", targetVersion)
	cmd := exec.Command("sh", "-c", fmt.Sprintf("curl -fsSL %s | sh", installScriptURL))
	cmd.Env = append(os.Environ(),
		"AEO_INSTALL_DIR="+plan.InstallDir,
		"AEO_VERSION="+targetVersion,
	)
	return runUpdateCommand(cmd)
}

func installHomebrewUpdate() error {
	if _, err := exec.LookPath("brew"); err != nil {
		return fmt.Errorf("this aeo is managed by Homebrew, but brew is not on PATH")
	}
	if err := runUpdateCommand(exec.Command("brew", "update")); err != nil {
		return fmt.Errorf("brew update: %w", err)
	}
	if err := runUpdateCommand(exec.Command("brew", "upgrade", "aeolo-ai/aeo/aeo")); err != nil {
		return fmt.Errorf("brew upgrade aeolo-ai/aeo/aeo: %w", err)
	}
	return nil
}

func validateInstalledVersion(output, targetVersion string) error {
	fields := strings.Fields(output)
	if len(fields) < 2 || fields[0] != "aeo" {
		return fmt.Errorf("could not read installed version from %q", strings.TrimSpace(output))
	}
	installedVersion := strings.TrimPrefix(fields[1], "v")
	if installedVersion != targetVersion {
		return fmt.Errorf("installed aeo is still %s; expected %s", installedVersion, targetVersion)
	}
	return nil
}

func verifyInstalledVersion(executablePath, targetVersion string) error {
	output, err := exec.Command(executablePath, "--version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("run %s --version: %w", executablePath, err)
	}
	return validateInstalledVersion(string(output), targetVersion)
}

func findAEOCopies(pathEnv string) []string {
	seen := map[string]bool{}
	var copies []string
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir == "" {
			continue
		}
		candidate := filepath.Clean(filepath.Join(dir, "aeo"))
		if seen[candidate] {
			continue
		}
		info, err := os.Stat(candidate)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
			continue
		}
		seen[candidate] = true
		copies = append(copies, candidate)
	}
	return copies
}

func warnAboutAEOCopies(selectedPath string) {
	copies := findAEOCopies(os.Getenv("PATH"))
	if len(copies) < 2 {
		return
	}
	fmt.Fprintln(os.Stderr, "\nWarning: multiple aeo executables are on PATH.")
	fmt.Fprintf(os.Stderr, "  This shell uses: %s\n", selectedPath)
	for _, copy := range copies {
		fmt.Fprintf(os.Stderr, "  - %s\n", copy)
	}
	fmt.Fprintln(os.Stderr, "  Remove stale copies or reorder PATH to keep future updates unambiguous.")
}

func selfUpdate() {
	fmt.Printf("Current version: %s\n", version)

	executablePath, err := runningCommandPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %s\n", err)
		os.Exit(1)
	}
	plan, err := buildSelfUpdatePlan(executablePath, filepath.EvalSymlinks)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %s\n", err)
		os.Exit(1)
	}
	targetVersion, err := latestReleaseVersion()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %s\n", err)
		os.Exit(1)
	}

	fmt.Printf("Target version: %s\n", targetVersion)
	fmt.Printf("Executable: %s\n", plan.ExecutablePath)
	switch plan.Method {
	case selfUpdateHomebrew:
		fmt.Println("Install method: Homebrew")
		err = installHomebrewUpdate()
	case selfUpdateDirect:
		fmt.Printf("Install method: direct (%s)\n", plan.InstallDir)
		err = installDirectUpdate(plan, targetVersion)
	default:
		err = fmt.Errorf("unsupported update method %q", plan.Method)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %s\n", err)
		os.Exit(1)
	}
	if err := verifyInstalledVersion(plan.ExecutablePath, targetVersion); err != nil {
		fmt.Fprintf(os.Stderr, "Update failed verification: %s\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Updated successfully: aeo %s at %s\n", targetVersion, plan.ExecutablePath)
	warnAboutAEOCopies(plan.ExecutablePath)
}
