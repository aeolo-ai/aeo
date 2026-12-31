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

`aeo visibility get` returns the AI search tab as the customer sees it: score and per-engine rates with change, prompts won and contested, Share of Voice with rank moves, cited sources, and brand × engine/market/topic matrices. For the questions we keep missing, run `aeo visibility gap list`; `aeo prompt result get <id>` opens one prompt.

If no check has been run, ask whether to run `/aeo visibility run`.

## Visibility over time

`aeo visibility history list [--limit N]` (default 30, max 50). Wherever a command takes `--check-id` or `--compare-to`, one of these dates works.

One row per check: date, visibility score (our share of the answers that name
any brand), mention rate (our share of all answers) and each engine's mention
rate. Never compare a score with a rate. Use it whenever the question is about a trend — "is it improving", "how
has it changed", "compare to last month" — instead of reading `visibility get`
repeatedly, which only ever returns the latest check.

It reads the same server-side aggregate the dashboard chart and the ChatGPT
widget draw from, so the numbers you quote match the ones the user sees.

Two readings the table makes explicit:

- An engine shows `—` when it was not run in that check and `0%` when it ran and
  earned nothing. A newly added engine is not a regression.
- When the tracked prompt set changed inside the window, the output says so.
  Part of any step is then the new questions: say it rose or fell only from
  `aeo visibility compare get`, which counts the questions both checks asked.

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
| Cited sources (paged), whose site each one is, how often each engine cited it, and each engine's citations split into ours, competitors and others | `aeo visibility get --lens sources [--limit 25] [--offset 0]` |
| One source's cited pages, prompts and engines | `aeo visibility source get <domain>` |
| Brand × engine / market / topic matrices | `aeo visibility get --lens compare` |
| Why it moved: which engine moved more than answers normally vary, the questions that name us less or more, what each engine's answers cited, and which earlier pair of checks holds a larger change | `aeo visibility compare get [--check-id] [--compare-to <id or date>] [--engines] [--markets] [--limit 10] [--offset 0]` |
| What was done in between, by day | `aeo brand change list [--since 2026-12-01] [--until 2026-12-28] [--kind articles]` |
| Fan-out: searches engines ran, by query | `aeo visibility fanout list [--query text] [--engine chatgpt] [--brand own|other|none] [--limit 50]` |
| What AI answers say about us, or about one rival, in their own words | `aeo visibility answer list [--brand "<name>"] [--engine chatgpt] [--market KR] [--checks 3] [--limit 20] [--open-sources]` |
| Questions that name others and leave us out, check after check | `aeo visibility gap list [--checks 2] [--engine chatgpt] [--market KR] [--limit 25] [--offset 0]` |
| Our pages AI cited, per prompt × engine | `aeo visibility own-citation list` |
| One prompt's answers per engine (text, brands, searches, citations) | `aeo prompt result get <promptId> [--full]` |

### "How does AI describe us?"

1. Run `aeo visibility answer list`. Quote the sentences with their engine and date. Do not restate what an AI would probably say.
2. Compare each sentence with `aeo brand get` and the brand's own site. Name what is wrong or out of date, and the page that should say it correctly.
3. If the output says no measured question asks about the brand by name, the answers only list it among others. Offer to add one question such as "What is <brand>, and who is it for?", say what the measurement costs, and wait for a yes.

### "Why does AI recommend them, not us?"

1. Run `aeo visibility answer list --brand "<rival>" --open-sources`. If the name is not found, it lists the names the answers did use.
2. Say what the answers give as the reason for the rival, in their words.
3. Then say where we stood, because the fix differs:
   - **Read, left out**: the engine opened our page and still did not name us. Our page lacks the condition the question asked for. Improve that page.
   - **Absent**: our page was not among the sources. Look at the pages it did read. A page that belongs to neither side, names the rival and not us, is a place to get into. If most sources are the rival's own pages, we need a page that answers the same question.
4. A page that could not be opened is unknown, not a no.

### "Which questions do rivals win and we miss?"

Run `aeo visibility gap list`. It keeps only the questions that left us out in every one of the last two checks, with the engines and who was named instead. One miss is chance, so with a single check say "missed once", not "always". "Our article for it" says whether one is written already: improve that one, or wait when it is under four weeks old, and suggest a new article only for the others. Give the questions closest to a purchase first. A question where nobody was named is a different case: no rival holds it yet.

### "Which sites does AI cite in our field?"

Run `aeo visibility get --lens sources`. Report each engine separately, since engines cite different sites: a site's total is all engines together, and the "By engine" column has the number for one. If our own site is already cited, improving those pages comes first. If the engines mostly read third-party pages, start with those that name competitors and not us: `aeo visibility source get <domain>` lists the cited pages. `other` means no known competitor owns the site, not that it is independent. Open a page before you suggest asking it for a mention, and give its address. A competitor's own site is not one to ask.

### "Which engine first?"

Pick one, and say why. Three readings decide it, in this order:

1. **Where visitors already come from.** `aeo traffic summary get` splits AI visits by engine. An engine that already sends people is worth more than one that might.
2. **Where we are missing.** `aeo visibility summary get` gives each engine's rate, and `aeo visibility gap list --engine <id>` the questions behind it.
3. **What the work carries over to.** `aeo visibility get --lens sources` shows what each engine reads. A site that several engines read counts for all of them.

Engines choose different sources, so a gain in one does not carry to the next by itself. Being in Bing's index does not guarantee a citation in ChatGPT. With no visits and no check yet, start with the engine this market's buyers use, and say that is a guess until the first check. Do not answer "all of them at once".

### "How do we look in Naver's AI Tab?"

1. Answer from the stored check, with its date: `aeo visibility summary get --engine naver` and `aeo visibility gap list --engine naver`. If `naver` is not among the engines, it was not measured. Say so, and that it comes with the plans listed under `--engines` above.
2. The tab answers much like a shop, with product listings. For someone who sells products, the Naver Shopping listing comes before articles: product name, category, attributes, price, reviews. Do not give the advice meant for Google.
3. For a service, a clinic or a B2B company, say what the stored answers show and no more. The shopping advice does not apply to them.
4. Naver Search Advisor and Naver Analytics do not report the AI Tab apart from the rest. Say that instead of reading a number from them.

### "Do you measure through an API or the real screen?"

The outputs above state how the brand was measured. Quote that line. An app and a developer API can answer the same question differently, and customers see the app.

### "Why did it drop?" and "was it our work?"

1. **Which engine, and which weeks.** Run `aeo visibility compare get`. Judge each engine on its own: its table says which one moved more than answers normally vary, and a steady total can hide one engine that fell by half. If "Recent checks" names an earlier pair with a larger change, compare that pair. People ask about the drop they saw, not about the last two checks. If no engine moved more than usual, say that first: the same questions give slightly different answers every time.
2. **Can it be compared?** If the score is blank with `analysis_changed`, the way other brands' names are read changed between the two checks. Say the score and ranks cannot be compared this time, and answer with the questions that name us less or more, which stay comparable.
3. **What it reads now.** "What the answers cited" separates three cases. It stopped citing our pages: say which pages, and which sites it cites instead. It cites them and says our name less: read those answers with `aeo prompt result get <promptId>`. It answers without sources: our pages had no chance in those answers. The same table splits answers that said our name from answers where only a cited page's title or address carries it. Both count as naming us, but call the second a citation, not a recommendation.
4. **The engine, or only us?** When the output says whether the engine changed for everyone, report both halves: whether it searches differently now, and whether brands in general lost or gained. When that part is missing, do not say other brands moved too. A model announced that week happened at the same time. It is not a confirmed cause, because the engines do not publish which change moved which answer.
5. **What we changed.** Run `aeo brand change list` from a few weeks before the earlier check. First rule out the measurement itself: engines, questions, or repeats that changed. Then look at articles taken down, updated or published, and at names counted as this brand.
6. **Was it our work?** A date that fits is not a cause. To say our work did it, show that the answers now cite the page: `aeo visibility own-citation list` marks Aeolo articles, and `aeo prompt result get <promptId>` shows the answer. Otherwise say it happened at the same time and the link is not confirmed.
7. **What to do.** If one engine changed what it reads and the others still cite our pages, do not rewrite those pages. Open the sites it reads now for the questions we lost, and propose being present there. Say when the next check will show whether it lasts.

Answer in this order: which engine moved and by how much, what it reads instead, whether that is the engine or us, what is not confirmed, and the one thing to do next.

Tone on a prompt is a per-answer model judgment that changes when the same question is asked again. Quote the sample counts with it, and never present tone as a score; it is not part of the GEO score.

`visibility get` with no `--lens` prints all four lenses. Fan-out folds the last 10 checks like the tab; `--checks N` widens it and `--check-id` pins one. Its brand column uses our name and aliases plus registered and brand-layer competitors, so `--brand own` lists the searches that already name us.

`aeo visibility poll <jobId>` includes recorded progress, current step and last heartbeat while running. Missing telemetry is reported as unavailable. Cancellation is terminal; a percentage alone never means completion. Completed reports use paged results, including runs above 1,000 samples.
