# Setup, Auth & Onboarding Checklist

Everything needed before running GEO commands: install the CLI, authenticate,
and walk a new brand through the seven onboarding steps.

## Setup check — run before any command

Check that the `aeo` CLI is installed:

```bash
aeo --version
```

If `aeo` is not found, guide installation first (single binary — no Go or Node.js required):

```
## aeo CLI Installation

Install with one command:

curl -fsSL https://skills.aeolo.io | sh

After install, verify: `aeo --version`

## Update

aeo update              # self-update to latest
```

Then verify the agent is authenticated:

```bash
aeo auth status
```

If not logged in, guide the user through authentication (see below).

## /aeo auth — Authentication

### /aeo auth login

```bash
aeo auth login
```

Opens a browser for device-flow authentication. On success, saves the API key and
default domain to `~/.config/aeo/config.json`.

```
## Aeolo Authentication

1. Run `aeo auth login` — this opens a browser for authentication
2. After login, your API key and default domain are saved automatically
3. To switch domains: `aeo domain switch` or `--domain <id>` flag
```

### /aeo auth status

```bash
aeo auth status
```

Shows current credentials (API key hint, active domain, source: config vs env).

### /aeo auth logout

```bash
aeo auth logout
```

Clears stored credentials.

## /aeo domain setup — Onboarding checklist

```bash
aeo domain setup
```

Returns a 6-item checklist. **The same list the dashboard's Brand Setup screen
renders** — one definition, two renderers, so the two surfaces can never
disagree about the same brand.

| # | Item | Clear it with |
|---|------|---------------|
| 1 | Brand family & aliases | `aeo brand aliases`, then `aeo brand update --family-json '[...]'` |
| 2 | Market & language | `aeo brand update --markets ko-KR,en-US` |
| 3 | Topics | `aeo content topics candidates` → `aeo content topics create` |
| 4 | Prompts | `aeo content topics prompts` |
| 5 | First visibility check | `aeo domain onboarding-check start` (free comp, 30 prompts) or `aeo visibility run` |
| 6 | Somewhere to publish | `aeo sites add --url <site>` (or `aeo domain setup publish-skip`) |

**Every ⬜ row carries the exact command that clears it.** Run the hint, then
re-read `aeo domain setup` to confirm the row flipped. If a row does not flip,
say so — do not run the same hint again in a loop.

A "Next" section lists Google (property selected) and content strategy. Those
are real but do NOT count toward the 6/6 completion gate (except Google if you
pick the primary-site onboarding path without `googleDeferred: true` or
`publish-skip`).

If the header says **⏳ Still analyzing the site**, the `domain add` crawl is
still building the brand understanding. Wait a minute and re-run rather than
acting on a half-built brand.

## Walking the steps

### 1. Brand family & aliases

The identity roster the mention axis matches on. Read it first — the command
also proposes alias candidates for the markets already selected:

```bash
aeo brand aliases
```

It suggests only; nothing is saved. Confirm the spellings with the user, then
write the whole roster:

```bash
aeo brand update --family-json '[
  {"name":"EO","role":"self","aliases":{"ko-KR":["이오","EO"]},"contested":["EO"]},
  {"name":"EO planet","role":"product","urls":["eoplanet.com"]}
]'
```

- `role` is one of `self`, `parent`, `sibling`, `product`, `channel`. `sibling`
  is recorded but NOT counted as ours on the mention axis.
- The write **replaces** the roster wholesale. Send the full list every time.
- A spelling that also names an unrelated entity goes in `contested`, never in
  `aliases` — contested spellings are never auto-matched.
- **`'[]'` is a real submission**, not an empty one: it records "reviewed, this
  brand has no family members" and completes the step. Use it for single-brand
  companies rather than leaving the row undone.

### 2. Market & language

```bash
aeo brand update --markets ko-KR,en-US,ja-JP
```

Sets the brand's whole reach in one call — the markets it competes in and the
content units it publishes. The FIRST entry is the primary. Bare halves work
too (`--markets ko,US`) and are normalized to canonical units; the reply prints
what was actually written.

`--markets` replaces `--region` / `--language` rather than combining with them.
Passing both is refused, because a silently-ignored region and a silently-widened
reach are both states you would have to re-read the row to discover.

### 3. Topics

Two lanes. The fast one is a server job:

```bash
aeo content topics candidates                    # ~2-3 min, then:
aeo content topics candidates poll <jobId>
```

Each candidate comes back with its evidence and a `--demand-token`. **Nothing is
created.** Confirm the picks with the user, then create only those:

```bash
aeo content topics create --name "레티놀 입문" --demand-token <token>
```

Pass the token — it carries demand the job already measured and avoids duplicate
provider work. Existing automatic lifecycle sweeps are platform-funded, not a
silent customer credit charge. For saved Topics, read `aeo content topics demand` for
freshness and a quote; explicitly refresh with `aeo content topics demand run --max-credits 1`
and poll with `aeo content topics demand poll <jobId>`. See [topics.md](topics.md) for
batch limits, credit budgets, and the distinction between Topic demand and exact
conversational Prompt volume.


### 4. Prompts

The dashboard's onboarding has its own question step: the user reviews 30
questions on screen, and confirming them runs the brand's one free first
visibility check. That step is web-only. If the user wants the free check or
wants to review questions one by one, send them to the dashboard
(https://www.aeolo.io) to finish onboarding there, and do not run the commands
below first: they would save a different, unreviewed set.

```bash
aeo content topics prompts                       # then:
aeo content topics prompts poll <jobId>
```

Writes tracked Prompts for every active Topic that has none yet — 20~30 per run,
capped by the plan's remaining slots. Progressive: run it again and it targets
whatever is still empty.

🚨 **Do not use `aeo prompts generate` for this step.** That is the FLAT
generator: it writes prompts with no `topic_id`, so the Topics you just
confirmed stay empty while unattached rows pile up beside them. `prompts
generate` seeds a brand-level set on a domain with no Topics; `content topics
prompts` is the onboarding step.

### 5. First visibility check

```bash
# Free one-time comped first check (when 30 tracked prompts exist and token is unspent):
aeo domain onboarding-check
aeo domain onboarding-check start --input-json '{"requestId":"<uuid>","promptIds":["<30 prompt uuids>"]}'

# Or standard credit-metered check:
aeo visibility run                       # then:
aeo visibility poll <jobId>
```

Needs at least one tracked prompt and a set market.

### 6. Somewhere to publish

```bash
aeo sites add --url <site>
# or connect/create managed site, or explicitly defer:
aeo domain setup publish-skip
```

Wider than "a push integration": a `custom` channel publishes by pull. See
[channels.md](channels.md).

## Next (Optional for completion, required for traffic & strategy)

### Google

```bash
aeo sites google status                  # connected? property selected?
aeo sites google properties              # GA4 properties to choose from
aeo sites google sites                   # GSC sites to choose from
aeo sites google set --ga4-property <id> --gsc-site <url>
```

`ready` means SELECTED, not merely connected — a connection with nothing
selected turns the status dots green while every read still returns nothing.

The OAuth grant itself needs a browser. If `status` reports not connected, ask
the user to connect Google in the dashboard on Traffic (`/traffic-analysis`) or at
`/connect/google?domain=<domain id>`; you cannot do it from here.

## After 6/6

Only then start the loops — daily content and the weekly report. A loop started
on a half-set-up brand measures a market nobody chose and writes against an
empty topic set.

## Inspect completion without the browser

`aeo domain setup --format json` reads the same server state as the onboarding page: six required tasks in `onboarding`, optional tasks in `next`, and `done` / `total`. `strategy` contains `saved`, `source` (`content_strategy`), the canonical `manifest`, and `updatedAt`. An empty strategy row is not saved. `competitorCandidates` counts guest-snapshot candidates independently of saved strategy.

Strategy and connector guidance stay available in onboarding but viewing or leaving those screens does not complete a task. Strategy is optional and uses the saved document rather than browser history. Google still requires a selected property/site; starting OAuth alone is not evidence of that selection. Use `aeo sites google status` for connection details.
