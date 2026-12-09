# Retired Surfaces (TBD 2026-07-27)

Three output channels are sunset. **Do not offer them to the user, and do not call
their output commands.** Route every content request to a blog article
(`content generate` or draft directly + `content import` → `content deploy`).

| Surface | Retired (HTTP 410) | Existing rows only (do not use for new work) | Instead |
|---------|--------------------|-----------------------------------------------|---------|
| Card news | `carousel create`, `carousel update` (2026-11-03) | none | blog article |
| Channel posts / Threads | `post import` (and the `post write` workflow), `post preview`, `post approve`, `post publish` (2026-11-03) | none | blog article |
| Shortform video output | `video generate` | none | blog article |

The loop never closed for any of the three: Threads publishing was gated on a Meta
app review that never landed, and reels drive Google SERP discovery but not chatbot
citations. Blog articles are the only channel where diagnose → write → deploy →
index → citation closes inside the product.

> **Only output generation is retired — reference input is fully live.** Analyzing
> someone else's Reel, TikTok, or post as *reference* to brief a blog article is
> unaffected: `content reference analyze`, `content reference video`,
> `images poll` (reads visual generation jobs by ID; video analysis itself is synchronous), `content reference style`,
> and `content posts analyze` all stay. So do reads and
> cleanup on rows that already exist (`carousel list`/`get`/`delete`,
> `content posts list`/`get`/`delete`).

The retired writes are deliberately **absent from the skill's CUD confirmation
list** — they are not "confirm first" commands, they are not-at-all commands. The
surviving verbs that still mutate (`carousel delete`, `content posts delete`, `content posts analyze`)
need explicit user confirmation as usual, and only ever act on rows that already exist.

## Card news (carousel) — RETIRED

Generation is closed server-side (HTTP 410, no credits charged); the read/cleanup
verbs stay so existing decks remain visible and removable.

| Command | What it does |
|---------|-------------|
| `/aeo carousel list [--limit N]` | List carousel decks that already exist for the domain |
| `/aeo carousel get <jobId>` | Get an existing deck (slides + caption) by job ID |
| `/aeo carousel create [--topic "..."]` | **RETIRED** — returns 410. Write a blog article instead. |
| `/aeo carousel update <jobId>` | **RETIRED** (2026-11-03) — returns an error; captions of existing decks are no longer edited |
| `/aeo carousel delete <jobId>` | Soft-delete a deck (cancels active work; assets stay recoverable) |

## Channel posts (social distribution) — RETIRED (output only)

Threads led this surface and its publishing was gated on a Meta app review that
never landed, so the loop never closed. The `post` group is platform-agnostic, so
the retirement covers every platform it served (threads / linkedin / reddit /
instagram / x). Do not draft, import, approve, or publish channel posts.

`content posts analyze` is **not** retired: it reads an owned or competitor post as reference
voice evidence for an article brief. `content posts list`/`get`/`delete` stay for reading and
cleaning up rows that already exist.

| Command | What it does |
|---------|-------------|
| `/aeo content posts analyze --url <URL>` | **LIVE** (reference input) — analyze one channel/reference URL for voice evidence (`--provider blog\|threads\|tiktok\|instagram`, `--mode owned\|reference`, `--limit`). Detail: [tov-extract.md](tov-extract.md) |
| `post write` | **RETIRED** — draft a blog article instead |
| `/aeo post import` | **RETIRED** — do not import new channel-post drafts |
| `/aeo post preview <id>` | **RETIRED** (2026-11-03) — returns an error |
| `/aeo post approve <id>` | **RETIRED** (2026-11-03) — returns an error |
| `/aeo post publish <id>` | **RETIRED** (2026-11-03) — returns an error. Publishing only ever reached Threads/LinkedIn |
| `/aeo content posts list` / `/aeo content posts get <id>` / `/aeo content posts delete <id>` | Read/cleanup on existing rows (`--platform`, `--status`, `--limit`, `--offset`) |

## Shortform video output — RETIRED

Reels drive Google SERP discovery, not chatbot citations. Only generation is closed;
every command that *reads* an external Reel/TikTok to brief an article stays live
(see `content reference analyze`, `content reference video` in the main command reference).

| Command | What it does |
|---------|-------------|
| `/aeo video generate --prompt <text>` | **RETIRED 2026-07-27** — brief a blog article instead |
| `/aeo images poll <jobId...>` | **LIVE**: reads visual generation jobs by ID; creates nothing |

## Folded reads (2026-11-03)

Three duplicate reads were folded into their screen-parity reads on 2026-11-03 (in the v2 CLI, only `visibility show` remains as a shorthand; old `diagnose`/`measure`/`metrics` prefixes were removed):

| Old read | Canonical command |
|----------|-------------------|
| `visibility show` (shorthand still works), `diagnose visibility`, `measure visibility` | `visibility insights` |
| `diagnose traffic`, `measure traffic`, `metrics traffic` | `traffic search-console` (no `--query` filter) |
| `measure overview`, `metrics overview`, bare `metrics` | `traffic pages` |
