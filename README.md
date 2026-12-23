<div align="center">

# aeo

**Get your brand cited by AI search, from the terminal.**
**AI 검색이 인용하는 브랜드를 터미널에서 만듭니다.**

[![Release](https://img.shields.io/github/v/release/aeolo-ai/aeo?color=black)](https://github.com/aeolo-ai/aeo/releases)

</div>

`aeo` is the official command-line interface for [Aeolo](https://www.aeolo.io), a Generative Engine Optimization platform. See how your brand shows up in **ChatGPT, Perplexity, Gemini, Google AI Overviews, and Google AI Mode**, manage the strategy and content that improve it, and publish to your channels without leaving the terminal.

`aeo`는 [Aeolo](https://www.aeolo.io)의 공식 CLI입니다. **ChatGPT, Perplexity, Gemini, Google AI Overview, Google AI Mode**에 브랜드가 어떻게 나오는지 확인하고, 전략과 콘텐츠를 관리하고, 연결한 채널에 바로 발행합니다.

It is built for AI coding agents such as Claude Code, Codex, and Cursor. See [Use with your coding agent](#use-with-your-coding-agent).

## Before you start

You need an Aeolo account with a **paid plan or an active trial**. On a free plan or after a trial ends, commands that read or change brand data return a link to [billing](https://www.aeolo.io/settings/billing). Compare plans on the [pricing page](https://www.aeolo.io/lp/pricing).

유료 플랜이나 진행 중인 체험이 있는 Aeolo 계정이 필요합니다. 무료 플랜과 체험이 끝난 계정에서는 브랜드 데이터를 읽거나 바꾸는 명령이 실행되지 않습니다.

## Install

```bash
curl -fsSL https://skills.aeolo.io | sh
```

Or with Homebrew:

```bash
brew install aeolo-ai/aeo/aeo
```

`aeo` is a single binary with no runtime dependencies, for macOS and Linux on amd64 and arm64. To upgrade:

```bash
aeo update
```

After a successful command, `aeo` looks for a new release at most once every 24 hours and prints a notice to stderr. It never updates itself. Set `AEO_NO_UPDATE_CHECK=1` to turn the check off.

## First commands

```bash
aeo auth login                       # sign in with your browser
aeo brand list                       # find your brand's ID
aeo brand switch <id>                # make it the default brand

aeo visibility get                   # latest AI search results
aeo content list                     # drafts, scheduled and published articles
aeo traffic summary get --days 30    # Google Analytics summary
aeo account subscription get         # plan and remaining credits
```

To run one command for another brand, add `--domain <id>`.

Example output of `aeo visibility summary get`, shortened, for a made-up brand:

```
- Visibility score: 55% (22/40 brand-bearing answers)
- Mention rate: 44% (22/50 valid answers)
- Distinct prompts measured: 10

| Engine | Visibility (brand-bearing) | Mention rate (valid answers) |
| --- | --- | --- |
| chatgpt | 75% (6/8) | 60% (6/10) |
| perplexity | 63% (5/8) | 50% (5/10) |
| gemini | 50% (4/8) | 40% (4/10) |
| google-aio | 50% (4/8) | 40% (4/10) |
| google-ai-mode | 38% (3/8) | 30% (3/10) |
```

Which engines you can measure depends on your plan.

## What you can do

| Area | Start with |
|---|---|
| Brand and strategy | `aeo brand get`, `aeo brand update`, `aeo brand strategy get`, `aeo brand voice get`, `aeo brand competitor list` |
| Ask the Aeolo agent | `aeo agent ask "<question>"`, `aeo agent approve`, `aeo agent result get` |
| AI visibility | `aeo visibility get`, `aeo visibility run`, `aeo visibility compare get`, `aeo visibility own-citation list` |
| Prompts | `aeo prompt list`, `aeo prompt create`, `aeo prompt result get <id>` |
| Traffic | `aeo traffic summary get`, `aeo traffic page list`, `aeo traffic search-console get` |
| Sites | `aeo site list`, `aeo site create`, `aeo site connect <id>`, `aeo site template get` |
| SEO and indexing | `aeo seo audit get`, `aeo seo audit run`, `aeo seo indexing list`, `aeo seo sitemap get` |
| Content | `aeo content list`, `aeo content import`, `aeo content generate`, `aeo content review get <id>`, `aeo content deploy <id>` |
| Pages (Custom plan) | `aeo page list`, `aeo page create`, `aeo page publish <id>` |
| Images | `aeo image generate`, `aeo image upload`, `aeo image gallery list` |
| Automation | `aeo automation schedule list`, `aeo automation calendar get` |
| Reports | `aeo report monthly get`, `aeo report share create`, `aeo report pdf create` |
| Team and account | `aeo team get`, `aeo team member list`, `aeo account get`, `aeo account ledger list` |

Run `aeo --help` for every command group and `aeo <command> --help` for its flags. The [CLI docs](https://www.aeolo.io/docs/cli/overview) cover each area in depth.

## Credits

Reading data is free. Visibility checks, article writing, images, and site audits use the monthly credits in your plan, including the ones that run on a schedule.

```bash
aeo visibility quote get             # cost of a visibility check, before you run it
aeo account ledger list              # what was charged and refunded
```

Current amounts are in [Credits and risk](https://www.aeolo.io/docs/concepts/credits-and-risk-levels).

The CLI runs what you type. It does not ask again before a command that spends credits or publishes, so have your agent confirm those with you first.

## Use with your coding agent

Install the [agent skill](SKILL.md) once. It works in Claude Code, Codex, Cursor, and other agents that support skills:

```bash
npx skills add aeolo-ai/aeo
```

Then ask in plain language:

```
우리 브랜드가 AI 검색에 얼마나 나와?
Show me the questions where ChatGPT leaves us out.
Write an article for our top buying question and save it as a draft.
```

The agent picks the commands and reads the results. Output is Markdown, and many commands also take `--format json`.

## Sign-in and data

`aeo auth login` opens your browser to approve the sign-in. The CLI then stores a session in `~/.config/aeo/config.json` and renews it for you. `aeo auth logout` removes it.

For scripts and CI, create an API token in Aeolo under Settings, Developer, and set it as an environment variable:

```bash
AEOLO_API_KEY=<token> AEOLO_DOMAIN_ID=<brand id> aeo content list
```

The CLI has no usage analytics and runs nothing in the background. It sends your commands and its version number to the Aeolo API, and the update check above goes to GitHub.

The agent skill tells your agent to report failed commands to Aeolo with `aeo diag report`. A report contains the command, the status code, and the error text. Tell your agent not to send them if you prefer.

## Feedback

Open an [issue](https://github.com/aeolo-ai/aeo/issues), or send it from the terminal:

```bash
aeo account feedback create "your message here"
```

## About this repository

This repository distributes `aeo`: the installer, the agent skill, and the release binaries. The CLI source code is not published here.

The files in this repository are available under the [Apache License 2.0](LICENSE). See [NOTICE](NOTICE) for attribution.
