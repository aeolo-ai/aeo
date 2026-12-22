# Visibility — check & show

---

## /aeo visibility run — Trigger a credit-metered visibility check

Run a fresh check against tracked prompts using real-time NER. This reserves production credits before work starts: **1 credit per 3 queries** (`max(1, ceil((prompts * engines * repeat) / 3))`, where `prompts` counts each prompt × standing target market — `--location` collapses it to one market — and `repeat` comes from the visibility schedule, default 1). Scheduled subscription-funded checks have no additional credit charge.

### Step 1 — Trigger

```bash
aeo visibility run
```

Optional:

```bash
aeo visibility run --engines=chatgpt,gemini --limit=10
aeo visibility run --prompt-ids=id1,id2 --engines=chatgpt
aeo visibility run --location JP          # one market for this run only
```

**Flags:**
- `--engines <list>` — comma-separated. All plans: `chatgpt`, `perplexity`, `gemini`, `google-ai-mode`, `google-aio` (Free picks up to 3 per run). Team (`pro`)+: `naver`, `claude`. Ultra (`max`)+: `meta-ai`, `deepseek`, `copilot`. Custom: `amazon`, `bing-ai-mode`, `naver-ai-brief`, `doubao`, `qwen`, `baidu-wenxin`, `baidu-ai-search`. An engine outside the owner's plan is refused with the list that is available. If omitted, defaults to `chatgpt`, `google-aio`, `gemini`. `grok` is not supported.
- `--location <code>` — measure one market for this run only (overrides the standing target markets; the cost counts one market). Codes: see [brand.md](brand.md).
- `--limit <n>` — cap the number of prompts checked
- `--prompt-ids <id,id>` — check only specific prompts

Response includes `jobId`, `promptCount`, selected engines, and reserved credits.

### Step 2 — Poll until complete

> See **[polling.md](polling.md)** for agent-specific polling instructions.

```bash
aeo visibility poll <jobId>
```

Typical duration: 3-8 minutes depending on number of prompts and engines.

### Step 3 — Present and analyze

Display the visibility report. Then:
1. Note new gaps vs previous check (if you have prior context)
2. Suggest a content or audit action that spends credits only after user confirmation

---

## Latest check — `aeo visibility get`

`aeo visibility get` returns the AI search tab as the customer sees it: score and per-engine rates with change, prompts won and contested, Share of Voice with rank moves, cited sources, and brand × engine/market/topic matrices. For gaps, read the contested and lost prompts there, or `aeo prompt result get <id>` for one prompt.

If no check has been run, ask whether to run `/aeo visibility run`.

## Visibility over time

`aeo visibility history list [--limit N]` (default 10, max 50)

One row per check: date, the stored overall score, and each engine's mention
rate. Use it whenever the question is about a trend — "is it improving", "how
has it changed", "compare to last month" — instead of reading `visibility get`
repeatedly, which only ever returns the latest check.

It reads the same server-side aggregate the dashboard chart and the ChatGPT
widget draw from, so the numbers you quote match the ones the user sees.

Two readings the table makes explicit:

- An engine shows `—` when it was not run in that check and `0%` when it ran and
  earned nothing. A newly added engine is not a regression.
- When the tracked prompt set changed inside the window, the output says so.
  Part of any step is then composition, not improvement.

Not included: individual result rows. A single report carrying them was 1.5 MB;
nothing about a trend needs them. Use `visibility get` for the latest check's detail.

## Exact market and engine reads

Use `aeo visibility summary get --market KR --format json` and `aeo visibility summary get --market US --format json` to inspect each market. Optional `--engine chatgpt` narrows the engine; `--check-id <UUID>` pins one completed, nonexcluded run. The default is the latest completed check with results.

The read returns `state`, `checkId`, `checkedAt`, `scope`, `totalResults`, `mentionedResults`, `mentionRate`, `promptsChecked`, `byEngine`, `byMarket`, and `availableMarkets`. These are stored answer-sample counts, not the composite visibility score. Repeated samples remain separate. Actual `tested_location` determines market; unknown historical markets stay null. `empty_scope` and `no_completed_check` are distinct from a measured 0% rate. Failures return an error, never zero. No credits or new checks are used. In the CLI or Mastra chat `aeo` tool, run `aeo visibility summary get`; over MCP (which uses the 32-tool structured IA with no generic `aeo` command tool), use `aeo_visibility_get` for the latest snapshot or `aeo_agent_ask` for a scoped breakdown.

## The AI search tab, lens by lens

Each read below returns what one part of the dashboard's AI search tab shows, through the same server loader, so a number you quote is the number the user sees. All are reads; none uses credits. Add `--format json` for the full payload.

| Screen | Command |
|---|---|
| Summary: score, per-engine rates and change, trend, prompts won/contested | `aeo visibility get --lens overview` |
| Share of Voice ranking (mentions include citations) with rank moves | `aeo visibility get --lens sov` |
| Cited sources (paged) | `aeo visibility get --lens sources [--limit 25] [--offset 0]` |
| One source's cited pages, prompts and engines | `aeo visibility source get <domain>` |
| Brand × engine / market / topic matrices | `aeo visibility get --lens compare` |
| Engine score card change (only cells both checks measured) | `aeo visibility compare get [--check-id] [--compare-to] [--engines] [--markets]` |
| Fan-out: searches engines ran, by query | `aeo visibility fanout list [--query text] [--engine chatgpt] [--brand own|other|none] [--limit 50]` |
| Our pages AI cited, per prompt × engine | `aeo visibility own-citation list` |
| Citation performance: AI citations per published article | `aeo traffic citation list [--days 60]` |
| One prompt's answers per engine (text, brands, searches, citations) | `aeo prompt result get <promptId> [--full]` |

Tone on a prompt is a per-answer model judgment that changes when the same question is asked again. Quote the sample counts with it, and never present tone as a score; it is not part of the GEO score.

`visibility get` with no `--lens` prints all four lenses. Fan-out folds the last 10 checks like the tab; `--checks N` widens it and `--check-id` pins one. Its brand column uses our name and aliases plus registered and brand-layer competitors, so `--brand own` lists the searches that already name us.

`aeo visibility poll <jobId>` includes recorded progress, current step and last heartbeat while running. Missing telemetry is reported as unavailable. Cancellation is terminal; a percentage alone never means completion. Completed reports use paged results, including runs above 1,000 samples.
