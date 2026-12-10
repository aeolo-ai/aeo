<div align="center">

# aeo

**Get your brand cited by AI search — from the terminal.**
**AI 검색이 인용하는 브랜드를, 터미널에서.**

[![Release](https://img.shields.io/github/v/release/aeolo-ai/aeo?color=black)](https://github.com/aeolo-ai/aeo/releases)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

</div>

`aeo` is the official command-line interface for [Aeolo](https://aeolo.io), a Generative Engine Optimization platform. Track how your brand shows up in **ChatGPT, Perplexity, Gemini, and Grok**, manage the strategy + content that fixes it, and deploy directly to your channels — all without leaving your terminal.

`aeo` 는 [Aeolo](https://aeolo.io) 의 공식 CLI 다. **ChatGPT, Perplexity, Gemini, Grok** 이 브랜드를 어떻게 인용하는지 추적하고, 가시성을 끌어올릴 전략·콘텐츠를 관리하고, 채널로 바로 배포하는 — 이 모든 걸 터미널에서.

> Built to be driven by AI coding agents (Claude Code, Cursor, Codex). One install, and your agent gets a full GEO toolchain. → [Use with your coding agent](#use-with-your-coding-agent)

---

## Install

```bash
curl -fsSL https://skills.aeolo.io | sh
```

Single static Go binary. No runtime dependencies. macOS + Linux, amd64 + arm64.

To upgrade:

```bash
aeo update
```

After successful commands, aeo checks for new releases at most once every 24 hours
and prints an update notice to stderr. Checks time out after 2 seconds and failures
are silent. Set `AEO_NO_UPDATE_CHECK=1` to disable checks and notices.
Updates are installed only when you run `aeo update`.


## 60-second tour

```bash
aeo auth login                   # browser-based OAuth → API key in ~/.config/aeo/
aeo brand list                   # pick a brand
aeo brand switch <id>

aeo visibility get               # last snapshot across AI engines
aeo content list                 # what's drafted, scheduled, deployed
aeo account subscription get     # subscription tier + production credit balance
aeo traffic summary get --days 30 # GA4 + Search Console for the same brand
```

Sample output:

```
$ aeo visibility get

# aeolo.io — Visibility Snapshot

| Engine     | Mentioned | Rate |
|------------|-----------|------|
| chatgpt    |   9/12    |  75% |
| perplexity |   7/12    |  58% |
| gemini     |   5/12    |  42% |
| grok       |   4/12    |  33% |

## Visibility Gaps (Not Mentioned)
- best GEO platform for Shopify
- how to optimize for ChatGPT citations
- ...

_Full report: https://www.aeolo.io/report/.../visibility_
```

## What you can do (14 domain nouns)

| Area | Commands |
|------|----------|
| **Brand & Strategy** | `aeo brand list / switch / get / create / update / rescan / setup get / strategy / data-source / style / glossary / product / location / competitor` |
| **Agent** | `aeo agent ask / approve / result get / card get / voice / share` |
| **AI Visibility** | `aeo visibility get / summary get / history list / source get / own-citation list / compare get / fanout list / run / poll` |
| **Prompts** | `aeo prompt list / create / update / delete / result get / generate / segment list` |
| **Traffic** | `aeo traffic summary get / detail get / journey get / event list / page list / attribution get / citation list / search-console get / article get <id> / google get` |
| **Sites** | `aeo site list / create / update / delete / connect / disconnect / host / template / folder` |
| **SEO & Indexing** | `aeo seo audit get / run / poll / list / indexing list / update <id> / probe get / sitemap / indexnow / trend get` |
| **Content** | `aeo content list / get / import / generate / update / deploy / preview / review / approve / topic / source / reference` |
| **Pages & Images** | `aeo page list / get / create / update / edit / publish` · `aeo image generate / poll / upload / gallery list / swap / thumbnail update` |
| **Automation, Reports, Team** | `aeo automation schedule list / update / calendar get` · `aeo report share create / pdf create / snapshot create / monthly get / discover` · `aeo team get / member / invitation` |
| **Account & Diagnostics** | `aeo account get / subscription get / ledger list / plan list / feedback create` · `aeo diag report` · `aeo screen list [<noun>]` · `aeo auth login / status / logout` |

Production actions reserve and capture Aeolo credits server-side. Failed background jobs are refunded by the worker finalizers. Manual visibility checks cost 2 credits per prompt × target market × engine × repeat; scheduled subscription-funded checks have no additional credit charge. Site audit starts at 3 credits per 5 pages. Other action prices are quoted by the server before execution.

Run `aeo --help` for the complete reference, or `aeo <command> --help` for detail on any verb.

## Use with your coding agent

`aeo` ships an [agent skill](SKILL.md) that turns your coding agent into a full GEO co-pilot. Install it once with `npx skills add aeolo-ai/aeo` — it lands in every skills-compatible agent on your machine (Claude Code, Codex, Cursor, …); see [SKILL.md](SKILL.md) for the trigger phrases — then ask in plain language:

```
> 우리 브랜드 가시성 어때?
> Show me where ChatGPT misses aeolo.io.
> Write a 1500-word article about GEO best practices and deploy it to Shopify.
```

The agent picks the right `aeo` commands, parses results, and chains them into multi-step workflows. Same pattern works in Cursor, Codex CLI, and any agent that can call shell commands — `aeo` outputs clean Markdown / JSON specifically so it can be consumed by an LLM downstream.

## How auth works

`aeo auth login` opens a browser device-flow against [Aeolo](https://www.aeolo.io). On success, an API key is written to `~/.config/aeo/config.json` and used as a Bearer token on all subsequent calls. No telemetry, no background processes — every command is a single HTTPS request to the Aeolo API.

To use a non-default API base (self-hosting, staging):

```bash
aeo auth login --api-base https://api.example.com
# or via env
AEOLO_API_BASE=... AEOLO_API_KEY=... aeo account whoami
```

## Development (monorepo)

This repo is consumed as a git submodule in the [Aeolo monorepo](https://github.com/aeolo-ai/aeolo). Standalone development is supported — clone this repo directly and `go build .`.

```bash
git submodule update --init --recursive
git config submodule.recurse true   # auto-update submodules on pull
```

### Releasing

Tags must be created **inside the submodule** (not the monorepo root):

```bash
cd packages/cli
git tag -a v1.X.Y -m "description"
git push origin v1.X.Y
```

This triggers GitHub Actions, which:
1. **GoReleaser** — builds linux/darwin × amd64/arm64
2. Creates GitHub Release + uploads `install.sh`
3. Publishes the release binaries used by the installer

## Contributing

Bug reports and feature ideas are welcome — open an [issue](https://github.com/aeolo-ai/aeo/issues), or send feedback inline:

```bash
aeo account feedback create "your message here"
```

PRs welcome for bug fixes and small improvements. For larger changes, please open an issue first to discuss direction.

## License

[Apache License 2.0](LICENSE) — see [NOTICE](NOTICE) for attribution.
