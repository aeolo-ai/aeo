# Retired Surfaces (TBD 2026-07-27)

Three output channels are sunset. **Do not offer them to the user, and do not call
their output commands.** Route every content request to a blog article
(`content generate` or draft directly + `content import` → `content deploy`).

| Surface | Retired (HTTP 410) | Existing rows only (do not use for new work) | Instead |
|---------|--------------------|-----------------------------------------------|---------|
| Card news | `carousel create`, `carousel update`, `carousel list\|get\|delete` (2026-11-03) | none | blog article |
| Channel posts / Threads | `post import` (`posts import`), `post write`, `post preview`, `post approve`, `post publish` (`posts publish`), `content strategist`, `account agency-request` | none | blog article |
| Shortform video output | `video generate`, `media generate` | none | blog article |

The loop never closed for any of the three: Threads publishing was gated on a Meta
app review that never landed, and reels drive Google SERP discovery but not chatbot
citations. Blog articles are the only channel where diagnose → write → deploy →
index → citation closes inside the product.

> **Only output generation is retired — reference input is fully live.** Analyzing
> someone else's Reel, TikTok, or post as *reference* to brief a blog article is
> unaffected: `content reference analyze`, `content reference tone run|list|get`,
> `image poll` (reads visual generation jobs by ID; video analysis itself is synchronous), `content reference style get` all stay. Legacy output commands (`aeo posts import`, `aeo posts publish`, `aeo media generate`, `aeo account agency-request`, `aeo content strategist`) are also removed.

The retired writes are deliberately **absent from the skill's CUD confirmation
list** — they are not "confirm first" commands, they are not-at-all commands.

## Card news (carousel) — RETIRED

All `carousel` commands are retired and removed from the command registry (returns 410 / error; no credits charged).

| Command | What it does |
|---------|-------------|
| `/aeo carousel list [--limit N]` | **RETIRED** — removed from the command registry |
| `/aeo carousel get <jobId>` | **RETIRED** — removed from the command registry |
| `/aeo carousel create [--topic "..."]` | **RETIRED** — returns 410. Write a blog article instead. |
| `/aeo carousel update <jobId>` | **RETIRED** (2026-11-03) — returns an error; captions of existing decks are no longer edited |
| `/aeo carousel delete <jobId>` | **RETIRED** — removed from the command registry |

## Channel posts (social distribution) — RETIRED (output only)

Threads led this surface and its publishing was gated on a Meta app review that
never landed, so the loop never closed. The `post` group is platform-agnostic, so
the retirement covers every platform it served (threads / linkedin / reddit /
instagram / x). Do not draft, import, approve, or publish channel posts.

> The `content posts` surface is retired; reference analysis lives under `content reference analyze` / `content reference tone run|list|get` / `content reference style get`.

| Command | What it does |
|---------|-------------|
| `/aeo content reference analyze --url <URL> --media <valid_type>` | **LIVE** (reference input) — analyze one reference URL (`--media linkedin_post\|threads_post\|visual_asset\|instagram_reels\|tiktok_reels\|pinterest\|pinterest_board\|instagram_feed`, optional `--language`). Detail: [tov-extract.md](tov-extract.md) |
| `post write` | **RETIRED** — draft a blog article instead |
| `/aeo post import` / `aeo posts import` | **RETIRED** — do not import new channel-post drafts |
| `/aeo post preview <id>` | **RETIRED** (2026-11-03) — returns an error |
| `/aeo post approve <id>` | **RETIRED** (2026-11-03) — returns an error |
| `/aeo post publish <id>` / `aeo posts publish` | **RETIRED** (2026-11-03) — returns an error. Publishing only ever reached Threads/LinkedIn |
| `aeo content reference video` | **RETIRED** — use `aeo content reference analyze --url <URL> --media instagram_reels` (or `tiktok_reels`) instead |
| Legacy read/compat commands | `aeo content posts ...`, `aeo content research`, `aeo content planning`, `aeo content topic-preview`, `aeo content competitors`, `aeo content unpublish-pangolingo`, `aeo content writing` | **RETIRED** — use canonical `content reference ...`, `visibility get`, `content topic ...`, `brand competitor ...`, `content unpublish` instead |

## Shortform video output — RETIRED

Reels drive Google SERP discovery, not chatbot citations. Only generation is closed;
every command that *reads* an external Reel/TikTok to brief an article stays live
(see `content reference analyze`, `content reference style get` in the main command reference).

| Command | What it does |
|---------|-------------|
| `/aeo video generate --prompt <text>` / `aeo media generate` | **RETIRED 2026-07-27** — brief a blog article instead |
| `/aeo image poll <jobId...>` | **LIVE**: reads visual generation jobs by ID; creates nothing |

## Folded reads (2026-11-03)

Three duplicate reads were folded into their screen-parity reads on 2026-11-03 (in the v3.0 CLI, `domain`, `diagnose`, `measure`, and `metrics` prefixes are replaced by canonical `<noun> [sub] <verb>` commands):

| Old read | Canonical command |
|----------|-------------------|
| `visibility show`, `diagnose visibility`, `measure visibility` | `visibility get` |
| `diagnose traffic`, `measure traffic`, `metrics traffic` | `traffic search-console get` |
| `measure overview`, `metrics overview`, bare `metrics` | `traffic page list` |
