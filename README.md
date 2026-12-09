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
aeo domain list                  # pick a domain
aeo domain switch <id>

aeo visibility insights          # last snapshot across AI engines
aeo content list                 # what's drafted, scheduled, deployed
aeo account subscription         # subscription tier + production credit balance
aeo traffic summary --days 30    # GA4 + Search Console for the same domain
```

Sample output:

```
$ aeo visibility insights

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

## What you can do (15 canonical nouns)

| Area | Commands |
|------|----------|
| **Domain & Brand** | `aeo domain list / switch / setup / rescan` · `aeo brand update / aliases / glossary / products` |
| **Agent** | `aeo agent context` · `aeo agent ask / approve / result` |
| **AI Visibility** | `aeo visibility insights / summary / history / source / own-citations / compare / fanout / run / poll` |
| **Prompts** | `aeo prompts list / add / update / delete / results / generate / segments` |
| **Traffic** | `aeo traffic summary / details / journey / events / pages / attribution / citations / search-console / article <id>` |
| **Sites** | `aeo sites list / add / update / delete / connect / disconnect / template / folders list / google` |
| **SEO & Indexing** | `aeo seo audit / audit run / audit poll / indexing <id>` |
| **Content & Strategy** | `aeo content list / get / import / generate / update / deploy / preview / strategy / data-sources / topics / reference / posts / sources youtube` |
| **Pages & Images** | `aeo pages list / get / create / update / edit / publish` · `aeo images style / generate / poll / upload / gallery / swap` |
| **Automation, Reports, Team** | `aeo automation schedules / schedule set` · `aeo reports share / pdf / snapshot / monthly` · `aeo team members / invitations` |
| **Account & Diagnostics** | `aeo account whoami / subscription / credits / ledger / feedback` · `aeo diag report` · `aeo screens [<noun>]` · `aeo auth login / status / logout` |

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
aeo account feedback "your message here"
```

PRs welcome for bug fixes and small improvements. For larger changes, please open an issue first to discuss direction.

## License

[Apache License 2.0](LICENSE) — see [NOTICE](NOTICE) for attribution.
