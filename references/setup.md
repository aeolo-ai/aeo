# Setup, Auth & Onboarding Checklist

Everything needed before running GEO commands: install the CLI, authenticate,
and walk a new brand through the six onboarding steps.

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
3. To switch domains: `aeo brand switch` or `--domain <id>` flag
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

## /aeo brand setup get — Onboarding checklist

```bash
aeo brand setup get
```

Returns an onboarding status checklist aligned with the dashboard Brand Setup view.

| # | Item | Clear it with |
|---|------|---------------|
| 1 | Brand family & aliases | `aeo brand alias list`, then `aeo brand update --family-json '[...]'` |
| 2 | Market & language | `aeo brand update --markets ko-KR,en-US` |
| 3 | Topics | `aeo content topic candidate run` → `aeo content topic create` |
| 4 | Prompts | `aeo prompt generate` |
| 5 | First visibility check | `aeo visibility run` |
| 6 | Somewhere to publish | `aeo site create --url <site>` |

Re-read `aeo brand setup get` after filling gaps to confirm completion.

A "Next" section lists Google (property selected) and content strategy. Those
are real but do NOT count toward the setup completion gate.

If the header says **⏳ Still analyzing the site**, the `brand create` crawl is
still building the brand understanding. Wait a minute and re-run rather than
acting on a half-built brand.

## Walking the steps

### 1. Brand family & aliases

The identity roster the mention axis matches on. Read it first — the command
also proposes alias candidates for the markets already selected:

```bash
aeo brand alias list
```

It suggests only; nothing is saved. Confirm the spellings with the user, then
write the whole roster:

```bash
aeo brand update --family-json '[
  {"name":"Acme","role":"self","aliases":{"ko-KR":["애크미","Acme"]},"contested":["Acme"]},
  {"name":"Acme Studio","role":"product","urls":["acmestudio.example"]}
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
aeo content topic candidate run                  # ~2-3 min, then:
aeo content topic candidate poll <jobId>
```

Each candidate comes back with its evidence and a `--demand-token`. **Nothing is
created.** Confirm the picks with the user, then create only those:

```bash
aeo content topic create --name "레티놀 입문" --demand-token <token>
```

Pass the token — it carries demand the job already measured and avoids duplicate
provider work. Existing automatic lifecycle sweeps are platform-funded, not a
silent customer credit charge. For saved Topics, read `aeo content topic demand get` for
freshness and a quote; explicitly refresh with `aeo content topic demand run --max-credits 2`
and poll with `aeo content topic demand poll <jobId>`. See [topics.md](topics.md) for
batch limits, credit budgets, and the distinction between Topic demand and exact
conversational Prompt volume.


> `aeo content topic candidate run` is NOT `/aeo content topic suggest`. The latter is an
> agent-only workflow where you read live context and judge a 3–5 Topic
> architecture ([topic-suggest.md](topic-suggest.md)). Same word, different
> product.

### 4. Prompts

The dashboard's onboarding has its own question step: the user reviews 30
questions on screen, and confirming them runs the brand's one free first
visibility check. That step is web-only. If the user wants the free check or
wants to review questions one by one, send them to the dashboard
(https://www.aeolo.io) to finish onboarding there, and do not run the commands
below first: they would save a different, unreviewed set.

```bash
aeo prompt generate                     # then:
aeo prompt poll <jobId>
```

Writes tracked Prompts for every active Topic that has none yet — 20~30 per run,
capped by the plan's remaining slots. Progressive: run it again and it targets
whatever is still empty.

### 5. First visibility check

```bash
# Standard credit-metered check:
aeo visibility run                       # then:
aeo visibility poll <jobId>
```

Needs at least one tracked prompt and a set market.

### 6. Somewhere to publish

```bash
aeo site create --url <site>
```

Wider than "a push integration": a `custom` channel publishes by pull. See
[channels.md](channels.md).

## Next (Optional for completion, required for traffic & strategy)

### Google

```bash
aeo traffic google get                   # connected? property selected?
aeo traffic google property list         # GA4 properties to choose from
aeo traffic google site list             # GSC sites to choose from
aeo traffic google update --ga4-property <id> --gsc-site <url>
```

`ready` means SELECTED, not merely connected — a connection with nothing
selected turns the status dots green while every read still returns nothing.

The OAuth grant itself needs a browser. If `google get` reports not connected, ask
the user to connect Google in the dashboard on Traffic (`/traffic-analysis`) or at
`/connect/google?domain=<domain id>`; you cannot do it from here.

### No GA4 yet

Without GA4 nobody can say how many inquiries the site gets. When the owner asks about visitors,
inquiries or results and it is missing, offer to set it up in **their own** Google account. Each step
waits for their yes, and needs a browser where they are signed in to Google.

1. **Look first.** `aeo seo onpage get --url <home page>`: `measurement` lists `ga4` and `tagManager`.
   A tag that nobody here can read belongs to a teammate or an agency. Get access to that one, because
   a second property starts from zero.
2. **Create** the property and the web stream at analytics.google.com, with the time zone and currency
   of the country they sell in and enhanced measurement on. An account that is new to Analytics must
   accept Google's terms. The owner reads and presses that button.
3. **Put the tag in one place**: the Google Analytics field of the site builder, the Tag Manager
   container the site already loads, or else the head all pages share. Twice counts every visit twice. Load it through the consent tool when there is one.
   Search Console can then confirm who owns the site by that tag.
4. **Choose two or three things that count**, such as a sent form, a chat, a booking or an order. GA4
   already records links to another site (`click` with `link_url`) and many forms (`form_submit`).
   Create a named event from that record and mark it as a key event. Add code only for what GA4 does
   not record, often a phone number.
5. **See one arrive** in the Realtime report before you say it works. A new tag can take half an hour, a
   new event more than an hour, ordinary reports a day or two.

Then connect Google and pick the property as above. The key events become the conversions Aeolo reads.
Use `aeo traffic conversion-event update` only to count something else.

## After setup

Only then start the loops — daily content and the weekly report. A loop started
on a half-set-up brand measures a market nobody chose and writes against an
empty topic set.

## Inspect completion without the browser

`aeo brand setup get --format json` reads the same server state as the onboarding page: required tasks in `onboarding`, optional tasks in `next`, and `done` / `total`. `strategy` contains `saved`, `source` (`content_strategy`), the canonical `manifest`, and `updatedAt`. An empty strategy row is not saved. `competitorCandidates` counts guest-snapshot candidates independently of saved strategy.

Strategy and connector guidance stay available in onboarding but viewing or leaving those screens does not complete a task. Strategy is optional and uses the saved document rather than browser history. Google still requires a selected property/site; starting OAuth alone is not evidence of that selection. Use `aeo traffic google get` for connection details.
