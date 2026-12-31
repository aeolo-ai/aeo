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

> **Shortcuts**: `brand get` · `visibility get` · `content list` · `site list` · `page list` · `report monthly get` · `team get` (always pass `<noun> [sub] <verb>`). Use `aeo screen list [<noun>]` for dashboard-screen commands.

> **Retired surfaces (2026-07-27)** — 410: `carousel create`, `post import` (and `posts import` / `post write`), `media generate` / `video generate`; since 2026-11-03 also `carousel update` (`carousel list|get|delete` are also retired), `post preview/approve/publish` (`posts publish`), `account agency-request`, `content strategist`. **Never offer or call these** — route every content request to a blog article. Reference analysis stays live (`content reference analyze`, `content reference style get`, `content reference tone run|list`, `image poll`). [retired.md](references/retired.md)

| Area | Commands | Reference |
|------|----------|-----------|
| `brand` | `list` · `switch <id>` · `get` · `create [<url>]` · `update` (`--markets`, `--family-json`, `--voice-json`, `--competitors-json`, `--ceps-json`, `--description`, `--brand-context`) · `rescan` · `setup get [--format json]` · `action list [--channel-id <id>] [--with-site]` (what to do first on one site, and who does it) · `alias list` · `strategy get\|update` · `data-source get\|update` · `glossary get\|update` · `reference-policy get\|update` · `style get\|update` · `product list\|create\|discover\|rescan\|token list` · `competitor list\|discovery run\|discovery get` · `change list [--since] [--until]` (what was published, edited or measured differently, by day) | [brand.md](references/brand.md), [setup.md](references/setup.md), [data-access.md](references/data-access.md), [image-thumbnails.md](references/image-thumbnails.md) |
| `agent` | `ask "<message>"` · `approve --thread <id> "<approval>"` · `result get <turnId>` (terminal only, paid plans) · `manual list\|get <page>` (these references, for an agent without the files) | [brand.md](references/brand.md) |
| `visibility` | `summary get [--market KR\|US] [--engine chatgpt] [--check-id UUID] [--format json]` · `get [--lens …]` · `history list` · `answer list [--brand "<rival>"]` · `gap list` (questions rivals win and we miss) · `source get <domain>` · `own-citation list` · `compare get` · `fanout list` · `run [--location <code>]` · `poll <jobId>` | [visibility.md](references/visibility.md), [polling.md](references/polling.md) |
| `prompt` | `portfolio <domain_id>`† (the **only** safe way to restructure a live tracked set) · `audit <domain_id>`† · `list` · `create` · `update <id>` (`--regions US,GB` = standing target markets, measured once per market per check) · `delete <id>` · `result get <id>` (one prompt's answers per engine) · `segment list` · `generate` (prompts for every Topic that has none; create Topics first) · `poll [jobId]` | [brand.md](references/brand.md), [prompt-portfolio.md](references/prompt-portfolio.md), [prompt-audit.md](references/prompt-audit.md) |
| `traffic` | `summary get` · `detail get` · `journey get` · `event list` · `tracked-event list` · `page list` · `attribution get` · `ai-overview get` · `explore get` · `search-console get` · `site get` · `article get <id>` · `google get\|property list\|site list\|update` | [metrics.md](references/metrics.md) |
| `site` | `list` · `create` · `update <id>` · `delete <id>` · `connect <id>` · `disconnect <id>` · `folder list` · `template get\|source get\|update\|revision list\|rollback <n>\|recapture` · screen tabs (`host`, `wordpress`, `custom-site`) | [channels.md](references/channels.md), [setup.md](references/setup.md), [dashboard-screens.md](references/dashboard-screens.md) |
| `seo` | `onpage get --url <url>` · `crawl get` (whole site: broken links, sitemap, unlinked pages, language versions) · `structure get` · `keyword get\|run` (Google searches a month) · `result-page get` (what Google's page carried, by date) · `backlink get\|run [<domain>]` (who links to a site) · `audit get` · `audit run` (8 credits per started 10 pages; default 10, max 50) · `audit poll <jobId>` · `indexing list\|update <id> --enabled true\|false [--backfill]` · `sitemap get\|submit` · `probe get` | [site-check.md](references/site-check.md), [search-data.md](references/search-data.md), [polling.md](references/polling.md), [workflows.md](references/workflows.md) |
| `content` | `idea <domain_id>`† · `list` · `feed get` · `get <id>` · `import` · `generate` (paid job; needs `--target-channel` or sole publish site) · `job list\|delete <jobId>` · `update <id>` · `slug update <id> <new-slug>` · `preview <id>` · `deploy <id>` · `redeploy <id>` · `unpublish <id>` · `publication list` (why an article is not live) · `edition create <id>` · `delete <id>` · `review get <id>` · `topic suggest <domain_id>`† / `topic list\|create\|update\|archive\|restore\|assign\|next\|demand get\|candidate run` · `reference analyze\|style get\|poll\|tone run\|tone list` · `source list\|youtube get <url>` | [content-manage.md](references/content-manage.md), [content-create.md](references/content-create.md), [content-idea.md](references/content-idea.md), [content-review.md](references/content-review.md), [strategy.md](references/strategy.md), [topics.md](references/topics.md), [topic-suggest.md](references/topic-suggest.md), [data-access.md](references/data-access.md), [tov-extract.md](references/tov-extract.md) |
| `page` | `channel list` · `list\|get` · `create\|update` · DOM `element list` · `edit` · `review` · `publication get` · `publish` · `trash\|restore` · `share\|unshare` (read-only preview_url; does not publish) · `build analyze\|get\|generate\|apply` · `comment list\|create\|update` (active Custom domain members; editor required for page changes; explicit reviewed-revision publishing) | [pages.md](references/pages.md) |
| `image` | `generate` (2 credits/candidate — `--brand-style`, `--product <id>`, `--sweep N`, or `--recommend <contentId>`) · `poll <jobId…>` · `thumbnail update <id> --url` · `upload` · `gallery list\|delete <assetId>` · `swap` (8 credits). Read `aeo brand style get` first. | [image-thumbnails.md](references/image-thumbnails.md) |
| `automation` | `schedule list [--format json]` · `schedule update --track visibility\|content` · `calendar get` | [workflows.md](references/workflows.md), [dashboard-screens.md](references/dashboard-screens.md) |
| `report` | `share create` · `pdf create` · `snapshot create` (freeze `--html`) · `pdf-html create` · `monthly get` · `delivery get\|update` · `check get` · `opportunity list` | [dashboard-screens.md](references/dashboard-screens.md) |
| `team` | `get` · `invite` (every brand of the team) · `member invite` (this brand only); roles and removals are on Settings › Team | [dashboard-screens.md](references/dashboard-screens.md) |
| `account` | `get` · `subscription get` · `plan list` · `ledger list` · `chat-usage get` · `feedback create <message>` | this file |
| `diag` | `report` (command-failure diagnostics; distinct from `report snapshot create`) | [metrics.md](references/metrics.md) |
| `screen` | `list [<noun>]` (list dashboard-screen commands for any noun; each calls the screen's own route) | [dashboard-screens.md](references/dashboard-screens.md) |
| `auth` | `login` · `status` · `logout` | [setup.md](references/setup.md) |
| `gsc` | `index [--domain <domain>]` — Claude in Chrome browser automation, **not** the aeo CLI | [gsc-indexing.md](references/gsc-indexing.md) |
| — | bare `/aeo` (full GEO context) · `/aeo diag report` (error reporting — see below) | [workflows.md](references/workflows.md) |

---

## Workflows — Autonomous GEO Optimization

Run the full GEO cycle — brand setup → daily content → weekly review. See [workflows.md](references/workflows.md) for decision logic and quality gates.

| Workflow | When | What |
|----------|------|------|
| **Onboarding** | New brand, first setup | Assess setup → auto-fill what you can → guide user for OAuth/permissions → verify checklist |
| **Daily Content** | Every day (cron or manual) | Pick topic from priority queue → write → deploy → request indexing (channel-post distribution is retired) |
| **Weekly Report** | Every week (cron or manual) | Visibility check → performance analysis → strategy adjustment → report to user |

Start with `aeo brand setup get` — the onboarding checklist and saved strategy overview. Read what is done, fill missing profile fields with `aeo brand update`, and verify completion by re-reading `aeo brand setup get`. Install/auth and the per-step walkthrough are in [setup.md](references/setup.md).

---

Read the relevant reference file before executing any command.

## CUD Rule

**Always get explicit user confirmation before any Create / Update / Delete operation.**

Applies to **every write/execute/external command** — anything that is not a pure read; the registry riskLevel is the source of truth (content, prompt, brand/strategy/data-source/topic, site, image, `seo audit run`, …).

Never call a write API without confirmation. Always show what you're about to do and ask "Proceed?" first. Be extra explicit for live-site writes: `content deploy`/`redeploy`/`unpublish`/`slug update`, `page publish`, `site template update`/`rollback`/`recapture`.

Retired writes (`carousel create`, `post import`, `video generate`) are **not** on this list — do not offer or call them at all. See the retired-surfaces note in the Command Index.

## Communication Rules

- **UUID is internal only.** User-facing messages must use `title`, `name`, `domain`, `canonical`, etc. Example: `"bc2ef290-..." updated` → `"Best Project Management Tools for Startups" updated`
- **Agent-only workflows** (no bare CLI verb — they need external-agent reasoning): `/aeo content topic suggest <domain_id>` proposes a durable Topic architecture without saving (distinct from `aeo content topic candidate run`, the server job that generates and demand-prices candidates); `/aeo content idea <domain_id>` recommends one next article; `/aeo prompt audit <domain_id>` judges Prompt validity/utility read-only; `/aeo prompt portfolio <domain_id>` safely restructures the tracked Prompt set (preview → confirm → atomic write → verify). From a terminal, `aeo agent ask "<request>"` hands such a judgment to the hosted Aeolo agent, which knows the brand; relay its proposal and run `aeo agent approve --thread <id> "<the user's words>"` only after the user agrees. The hosted agent itself never calls these. Manual drafting writes directly then `aeo content import`. `aeo content generate` is the explicit paid server-side job; `aeo content review get <id>` loads the review workspace; staff can run an independent review with `aeo content review run <id> --key <uuid>` and read its saved result with `aeo content review result get <id>`; authorized editors read `aeo content approval get <id>` and record explicit version-bound approval with `aeo content approve <id> --fingerprint <hash> --confirm` (see [content-review.md](references/content-review.md)). The `post write` → `post import` workflow is retired.
- **Prefer explicit `<noun> [sub] <verb>` syntax**: `aeo content list`, `aeo visibility get`, `aeo prompt list`, `aeo site list`, `aeo page list`, `aeo report monthly get`, `aeo team get`.
- **Dashboard screens** to point users to: AI visibility `/geo-analysis` · Site audit `/search-setup?tab=audit` · Traffic `/traffic-analysis` · Sites `/channels` · Content `/contents/blog` · Pages `/contents/pages` · Images `/contents/visual?tab=gallery` · Writing settings `/contents/writing-settings` · Writing sources `/contents/writing-sources` · Automation `/deployment-calendar` · Reports `/reports`.

Before editing brand documents, read [document-roles.md](references/document-roles.md), the generated canonical ownership contract. Preserve original text and approval/hold conditions; propose destination and exact before/after before using existing save commands.

When authoring or cleaning saved writing inputs, use [writing-inputs.md](references/writing-inputs.md) for ownership, scope and examples.

Before writing or reviewing content, read [writing-policy.md](references/writing-policy.md), the shared authoring criteria generated from the runtime policy. For topic planning, also read [geo-strategy.md](references/geo-strategy.md) and [strategy.md](references/strategy.md). Do not claim that a material, a fact or a planning change helps AI search beyond what the brand's own Aeolo measurements show. Writing, factual review, editorial suggestions and publishing decisions have separate roles; use [content-review.md](references/content-review.md) for that boundary.

---

## /aeo diag report — Error reporting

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

`aeo report share create [-d <brand>] [--month YYYY-MM | --start YYYY-MM-DD --end YYYY-MM-DD] [--time-zone Asia/Seoul] [--expires 7|30|90|never] [--layout <preset-id>]` issues a secret link using the same cards, charts and layout as Reports (latest period and default layout unless specified; 30-day expiry). No HTML required, no implicit report generation. Anyone holding the URL can read it. Issue only on user request; never send it to recipients implicitly. `report snapshot create --html ...` remains available for caller-rendered exports.

`aeo report pdf create [--month YYYY-MM | --start YYYY-MM-DD --end YYYY-MM-DD] [--time-zone Asia/Seoul] [--layout <preset-id>]` renders the stored Reports view to an A4 PDF via the server Playwright engine (SHA-256 cached) and returns a 1-hour signed download URL. For self-contained custom HTML, use `aeo report pdf-html create --input-json '{"html":"…","filename":"report.pdf"}'`.

### External Agent Integration (Wake Webhooks & A2A)

- **MCP wake listener**: On Aeolo MCP (`https://mcp.aeolo.io/mcp`), register a public HTTPS listener via `aeo_agent_thread_webhook` (target a specific `threadId` or `*` for all threads on the domain). Wake pings send IDs only (`{ event, reason, domainId, threadId, turnId, ts }`); pull new messages with `aeo_agent_thread_get` and reply with `aeo_agent_ask`.
- **A2A protocol & Thread REST**: External A2A peers discover `/.well-known/agent.json`, call `POST /a2a` (`message/send`, `message/stream`, `tasks/get`, `tasks/pushNotificationConfig/set`), or use REST endpoints `/a2a/threads` and `/a2a/webhooks` with the same Bearer token. Guide: `https://docs.aeolo.io/mcp/a2a-and-webhooks`.
