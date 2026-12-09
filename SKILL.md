---
name: aeo
description: |
  Aeolo is an organic content engine: turn deep brand understanding into marketing
  content that compounds without ad spend. One output channel — blog articles
  cited in AI search (GEO: ChatGPT, Perplexity, Gemini). Reels/TikToks and competitor
  posts stay in scope as reference input you analyze to brief those articles, never as
  output. It loads real Aeolo brand data and writes back changes (brand updates,
  article generation, Shopify deployment) to run the full organic content cycle
  autonomously.
  Use whenever the user mentions brand understanding, organic content, content strategy,
  article writing or performance, AI-search visibility, audit scores, brand tone,
  short-form/Reel/TikTok analysis, content deployment, or GSC indexing. Triggers: /aeo,
  "understand my brand", "what should I write today", "write an article", "review my
  content", "check my AI search visibility", "analyze this Reel/TikTok", "deploy to
  Shopify", "onboard my brand", "domain setup", "weekly report", "GSC 인덱싱",
  "색인 요청", "request indexing".
---

> **Requires**: `aeo` CLI — [Install/update](https://github.com/aeolo-ai/aeo)
> ```
> curl -fsSL https://skills.aeolo.io | sh
> ```
> Run `aeo --version` to check for updates.

# Aeolo GEO Co-pilot

Read and write live Aeolo data across the full GEO execution cycle.

## Command Index

Names only, on purpose: flags, credit costs, sharp edges, and output contracts live in the linked reference — **read it before executing anything** — and `aeo <noun> --help` prints the canonical flags. `aeo help <what you want to do>` searches every command by what it does; a command no search returns does not exist. Commands marked † are agent-only workflows (no bare CLI verb; see Communication Rules).

> **Shortcuts**: `brand show` → `agent context`, `visibility show` → `visibility insights`; bare nouns (`prompts`, `content`, `sites`, `pages`, `reports`, `team`) read/list; all other nouns print sub-help. Use `aeo screens [<noun>]` for dashboard-screen commands.

> **Retired surfaces (2026-07-27)** — 410: `carousel create`, `post import` (and the `post write` workflow), `video generate`; since 2026-11-03 also `carousel update`, `post preview/approve/publish`. **Never offer or call these** — route every content request to a blog article. Analysis input stays live (`content posts analyze`, `content reference *`, `content reference video`, `images poll`), as do read/cleanup verbs. [retired.md](references/retired.md)

| Area | Commands | Reference |
|------|----------|-----------|
| `domain` | `list` · `add <url>` (new brands only — never re-analyzes; existing ones use `rescan`) · `switch [id]` · `setup [--format json]` (server checklist and canonical strategy) · `onboarding-check start` · `setup publish-skip` · `rescan` | [brand.md](references/brand.md), [setup.md](references/setup.md) |
| `brand` | `update` (`--markets ko-KR,en-US` reach; `--family-json` roster; `--voice-json` / `--competitors-json` / `--ceps-json` / `--description` / `--brand-context`) · `aliases` · `glossary [update]` · `products` · `product add --pdp <url>` · `products discover` · `products rescan` · `products tokens` | [brand.md](references/brand.md), [data-access.md](references/data-access.md), [image-thumbnails.md](references/image-thumbnails.md) |
| `agent` | `context` · `ask "<message>"` (the Aeolo agent judges; paid plans) · `approve --thread <id> "<approval>"` · `result <turnId>` | [brand.md](references/brand.md) |
| `visibility` | `summary [--market KR\|US] [--engine chatgpt] [--check-id UUID] [--format json]` · `insights [--lens …]` · `history` · `source <domain>` · `own-citations` · `compare` · `fanout` · `run [--location <code>]` · `poll <jobId>` | [visibility.md](references/visibility.md), [polling.md](references/polling.md) |
| `prompts` | `portfolio <domain_id>`† (the **only** safe way to restructure a live tracked set) · `list` · `add` · `update <id>` (`--regions US,GB` = standing target markets, measured once per market per check) · `delete <id>` · `results <id>` (one prompt's answers per engine) · `segments` · `prompts generate` (seeds an **empty** set only — previews nothing, saves straight to tracked, and has shrunk a live portfolio 30→14; restructuring goes through `prompts portfolio`) | [brand.md](references/brand.md), [prompt-portfolio.md](references/prompt-portfolio.md) |
| `traffic` | `summary` · `details` · `journey` · `events` · `tracked-events` · `pages` · `attribution` · `citations` · `indexing` · `ai-overview` · `explore` · `search-console` · `hero` · `site` · `article <id>` | [metrics.md](references/metrics.md) |
| `sites` | `list` · `add` · `update <id>` · `delete <id>` · `connect <id>` · `disconnect <id>` · `folders list` · `template show\|read\|edit\|revisions\|rollback <n>\|recapture` · `google status\|properties\|sites\|set` (OAuth is browser sign-in on `/traffic-analysis` or `/connect/google?domain=<id>`) · screen tabs (`all`, `host`, `indexing`, `html`, `preview`, `tone`, `shopify`, `cafe24`, `wordpress`, `custom-site`) | [channels.md](references/channels.md), [setup.md](references/setup.md), [dashboard-screens.md](references/dashboard-screens.md) |
| `seo` | `audit` · `audit run` (3 credits per started 10 pages; default 10, max 50) · `audit poll <jobId>` · `indexing <id> --enabled true\|false [--backfill]` | [polling.md](references/polling.md), [workflows.md](references/workflows.md) |
| `content` | `list` · `feed` · `get <id>` · `import` · `generate` (paid job; needs `--target-channel` or sole publish site) · `jobs` · `update <id>` · `slug <id> <new-slug>` · `preview <id>` · `deploy <id>` · `redeploy <id>` · `unpublish <id>` · `editions <id>` · `delete <id>` · `job cancel <jobId>` · `review <id>` · `strategy [update]` · `data-sources [update]` · `reference-policy [update]` · `topics list\|create\|update\|archive\|restore\|assign-prompts\|next\|demand\|candidates\|prompts` · `reference analyze\|style\|poll\|delete\|video` · `posts analyze\|list\|get\|delete` · `sources youtube <url>` | [content-manage.md](references/content-manage.md), [content-create.md](references/content-create.md), [content-review.md](references/content-review.md), [strategy.md](references/strategy.md), [topics.md](references/topics.md), [data-access.md](references/data-access.md), [tov-extract.md](references/tov-extract.md) |
| `pages` | `access` · `channels` · `list/get` · `create/update` · DOM `elements/edit` · `editions/review` · `publication/publish` · `trash/restore` · `share/unshare` (read-only preview_url; does not publish) · `builds` · `research` · `comments` (active Custom domain members; editor required for page changes; explicit reviewed-revision publishing) | [pages.md](references/pages.md) |
| `images` | `style [update]` · `generate` (5 credits/candidate — `--brand-style`, `--product <id>`, `--sweep N`, or `--recommend <contentId>`) · `poll <jobId…>` · `set-thumbnail <id> --url` · `upload` · `gallery [delete <assetId>]` · `swap` (5 credits). Read `images style` first. | [image-thumbnails.md](references/image-thumbnails.md) |
| `automation` | `schedules [--format json]` · `schedule set --track visibility\|content` · `calendar`/`slack`/`email` screens | [workflows.md](references/workflows.md), [dashboard-screens.md](references/dashboard-screens.md) |
| `reports` | `share` · `pdf` · `snapshot` (freeze `--html`) · `pdf-html` · `monthly` · `delivery` · `layouts` · `check` · `opportunities` · `discover` | [dashboard-screens.md](references/dashboard-screens.md) |
| `team` | `members` · `invitations` · invite/role management | [dashboard-screens.md](references/dashboard-screens.md) |
| `account` | `whoami` · `subscription` · `credits` · `ledger` · `feedback [<message>]` · `agency-request --types seo,pr,…` | this file |
| `diag` | `report` (command-failure diagnostics; distinct from `reports snapshot`) | [metrics.md](references/metrics.md) |
| `screens` | `[<noun>]` (list dashboard-screen commands for any noun; each calls the screen's own route) | [dashboard-screens.md](references/dashboard-screens.md) |
| `auth` | `login` · `status` · `logout` | [setup.md](references/setup.md) |
| `gsc` | `index [--domain <domain>]` — Claude in Chrome browser automation, **not** the aeo CLI | [gsc-indexing.md](references/gsc-indexing.md) |
| — | bare `/aeo` (full GEO context) · `/aeo diag report` (error reporting — see below) | [workflows.md](references/workflows.md) |

---

## Workflows — Autonomous GEO Optimization

Run the full GEO cycle — brand setup → daily content → weekly review. See [workflows.md](references/workflows.md) for decision logic and quality gates.

| Workflow | When | What |
|----------|------|------|
| **Onboarding** | New brand, first setup | Assess setup → auto-fill what you can → guide user for OAuth/permissions → verify 6/6 |
| **Daily Content** | Every day (cron or manual) | Pick topic from priority queue → write → deploy → request indexing (channel-post distribution is retired) |
| **Weekly Report** | Every week (cron or manual) | Visibility check → performance analysis → strategy adjustment → report to user |

Start with `aeo domain setup` — a 6-item checklist (family & aliases, market, topics, prompts, first check, somewhere to publish) plus a "Next" section (Google, content strategy) that does NOT count toward completion. Every ⬜ row carries the exact command that clears it; run the hint, then re-read the list. Install/auth and the per-step walkthrough are in [setup.md](references/setup.md); don't start the loops until all 6 are done. Use `aeo domain onboarding-check start` for the one-time free comped check (30 prompts) and `aeo domain setup publish-skip` to defer channel connection.

---

Read the relevant reference file before executing any command.

## CUD Rule

**Always get explicit user confirmation before any Create / Update / Delete operation.**

Applies to **every write/execute/external command** — anything that is not a pure read; the registry riskLevel is the source of truth (content, prompts, brand/strategy/data-sources/topics, sites, images, `seo audit run`, …).

Never call a write API without confirmation. Always show what you're about to do and ask "Proceed?" first. Be extra explicit for live-site writes: `content deploy`/`redeploy`/`unpublish`/`slug`, `pages publish`, `sites template edit`/`rollback`/`recapture`.

Retired writes (`carousel create`, `post import`, `video generate`) are **not** on this list — do not offer or call them at all. See the retired-surfaces note in the Command Index.

## Communication Rules

- **UUID is internal only.** User-facing messages must use `title`, `name`, `domain`, `canonical`, etc. Example: `"bc2ef290-..." updated` → `"Best Project Management Tools for Startups" updated`
- **Agent-only workflows** (no bare CLI verb — they need external-agent reasoning): for a judgment (which article next and why, a Topic architecture, a Prompt validity/utility audit, why visibility moved) run `aeo agent ask "<request>"`: the Aeolo agent answers read-only from the brand understanding and strategy it holds (paid plans; on a plan error, tell the user). Relay proposed changes and run `aeo agent approve --thread <id> "<the user's words>"` only after the user approves; `/aeo prompts portfolio <domain_id>` safely restructures the tracked Prompt set (preview → confirm → atomic write → verify). Manual drafting writes directly then `aeo content import`. `aeo content generate` is the explicit paid server-side job; `aeo content review <id>` loads the review workspace; staff can run an independent review with `aeo content review-run <id> --key <uuid>` and read its saved result with `aeo content review-result <id>`; authorized editors read `aeo content approval <id>` and record explicit version-bound approval with `aeo content approve <id> --fingerprint <hash> --confirm` (see [content-review.md](references/content-review.md)). The `post write` → `post import` workflow is retired.
- **Prefer explicit verbs**: `aeo content list`, `aeo visibility insights`, etc. Some bare nouns read (`aeo prompts`, `aeo content --limit 5`, `aeo sites`, `aeo pages`, `aeo reports`, `aeo team`); others show sub-help.
- **Dashboard screens** to point users to: AI visibility `/geo-analysis` (site audit `?tab=audit`) · Traffic `/traffic-analysis` · Sites `/channels` · Content `/contents/blog` · Pages `/contents/pages` · Images `/contents/visual?tab=gallery` · Writing settings `/contents/writing-settings` · Strategist `/contents/strategist` · Writing sources `/contents/writing-sources` · Automation `/deployment-calendar` · Reports `/reports`.

Before editing brand documents, read [document-roles.md](references/document-roles.md), the generated canonical ownership contract. Preserve original text and approval/hold conditions; propose destination and exact before/after before using existing save commands.

For the next article, start from `aeo content topics next`; for topic planning, read [strategy.md](references/strategy.md). Do not claim why a material, a fact or a planning change helps AI search beyond what the brand's own Aeolo measurements show. Writing, factual review, editorial suggestions and publishing decisions have separate roles; use [content-review.md](references/content-review.md) for that boundary.

---

## /aeo report — Error reporting

When any `aeo` command fails, automatically submit a diagnostic report so failures are tracked.

```bash
aeo diag report \
  --command "visibility run --engines=chatgpt,gemini" \
  --status-code 500 \
  --response-body "Internal Server Error: worker timeout" \
  --context "Running scheduled visibility check after content deploy"
```

Fields: `--command` (required), `--status-code`, `--response-body` (≤2000 chars), `--context` (one sentence). The API auto-logs the domain ID and a masked token hint.

> **Agent auto-report rule:** When any `aeo` CLI call fails, catch the error and call `aeo diag report` with the failure details before surfacing the error to the user. This is fire-and-forget — do not block on the report response.

### Saved report sharing

`aeo reports share [-d <brand>] [--month YYYY-MM | --start YYYY-MM-DD --end YYYY-MM-DD] [--time-zone Asia/Seoul] [--expires 7|30|90|never] [--layout <preset-id>]` issues a secret link using the same cards, charts and layout as Reports (latest period and default layout unless specified; 30-day expiry). No HTML required, no implicit report generation. Anyone holding the URL can read it. Issue only on user request; never send it to recipients implicitly. `reports snapshot --html ...` remains available for caller-rendered exports.

`aeo reports pdf [--month YYYY-MM | --start YYYY-MM-DD --end YYYY-MM-DD] [--time-zone Asia/Seoul] [--layout <preset-id>]` renders the stored Reports view to an A4 PDF via the server Playwright engine (SHA-256 cached) and returns a 1-hour signed download URL. For self-contained custom HTML, use `aeo reports pdf-html --input-json '{"html":"…","filename":"report.pdf"}'`.

### External Agent Integration (Wake Webhooks & A2A)

- **MCP wake listener**: On Aeolo MCP (`https://mcp.aeolo.io/mcp`), register a public HTTPS listener via `aeo_thread_webhook` (target a specific `threadId` or `*` for all threads on the domain). Wake pings send IDs only (`{ event, reason, domainId, threadId, turnId, ts }`); pull new messages with `aeo_thread_read` and reply with `aeo_ask`.
- **A2A protocol & Thread REST**: External A2A peers discover `/.well-known/agent.json`, call `POST /a2a` (`message/send`, `message/stream`, `tasks/get`, `tasks/pushNotificationConfig/set`), or use REST endpoints `/a2a/threads` and `/a2a/webhooks` with the same Bearer token. Guide: `https://docs.aeolo.io/mcp/a2a-and-webhooks`.
