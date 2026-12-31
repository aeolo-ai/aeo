# aeo traffic — Article & Site Performance

Track deployed article performance and site-level search traffic via Google Analytics (GA4) and Google Search Console (GSC).

> **Canonical noun is `traffic`** (`traffic page list`, `traffic search-console get`, `traffic article get <id>`). Failure diagnostics are `aeo diag report` (see the bottom of this file).

## Prerequisites

- Domain must have Google Analytics and/or Search Console connected and a property/site selected (connect in Traffic, `/traffic-analysis`, or `/connect/google?domain=<id>`; select with `aeo traffic google update`, see [setup.md](setup.md))
- Articles must be deployed (`deploy_status = 'deployed'`) with a `published_url`

## Commands

For every published page with GA4 and Search Console numbers, use `aeo traffic page list --published-only true`. For site-level queries, pages, countries and devices, use `aeo traffic search-console get` (both below).

### `aeo traffic article get <contentId>`

```bash
aeo traffic article get <contentId> [-d <domainId>]
```

Detailed stats for a single article:

**GA4 section:**
- Page Views, Sessions, Active Users
- Traffic Sources breakdown (source/medium + sessions)

**GSC section:**
- Clicks, Impressions, CTR, Avg Position
- Top 10 queries with per-query clicks/impressions/position

Period: last 30 days.

## Interpreting Results

- **AI traffic**: Look for `sourceMedium` containing `chatgpt`, `perplexity`, `gemini`, or `you.com` in the traffic sources table (article-level)
- **Dark-AI leakage & proxy instrumentation**: Because mobile apps, stripped referrers, copied URLs, and zero-click answers push true AI-driven visits into `Direct` and `Organic / Branded Search`, treat explicit GA4 AI referrals strictly as a **lower bound**. Pair explicit AI referrers with: (1) a **GA4 Direct landing-page segment filtering new visitors on deep article, `/compare`, and `/pricing` URLs**, (2) **GSC Branded Search query impression/click trends**, and (3) self-reported conversion attribution ("How did you hear about us?"). Evaluate ROI on a **90-day controlled experiment / DiD cadence** alongside `k>=3` visibility variance / Flip Rate bounds (wait >=28 days post-index before scoring new articles, and segment conversion rates by funnel intent so educational traffic doesn't obscure pipeline growth).
- **High impressions + low clicks** = ranking but not getting clicked → improve title/meta
- **Top queries** show what people actually search to find the article — compare with `target_keywords`
- **Site-level traffic** (`traffic search-console get`) shows overall search presence — useful for spotting new keyword opportunities and tracking GEO impact across all pages

### `aeo traffic` — the Traffic screen, card by card

Each read returns what one part of the dashboard's Traffic page shows, through the same loader and window. Window: `--days 30|60|90|180|365` (ends 3 days ago, like the screen's period picker) or `--start YYYY-MM-DD --end YYYY-MM-DD`. Add `--format json` for the full payload. No credits.

| Screen | Command |
|---|---|
| Overview: GA4 users/sessions/page views, daily trend, channels, countries, AI-assistant sessions by engine, enquiry/order/sign-up counts + Search Console totals | `aeo traffic summary get` |
| Detail cards: sources, landing pages by source, top pages, countries, devices, funnel | `aeo traffic detail get` |
| AI engine traffic: source → landing → next page, landing ownership | `aeo traffic journey get [--view journey\|ownership] [--mode ai\|all]` |
| Purchase/traffic events: summary, recent rows, breakdowns | `aeo traffic event list [--kind purchase\|traffic] [--rows true] [--breakdown page\|country\|source\|device]` |
| Custom tracked events | `aeo traffic tracked-event list` |
| Published page performance | `aeo traffic page list [--published-only true]` |
| Store inflow from Aeolo content | `aeo traffic attribution get [--detail campaign\|key-events\|purchase-trend\|conversions\|content-touches]` |
| Indexing tab | `aeo seo indexing list [--verdict indexed\|not_indexed\|blocked\|pending] [--q text]`. Without `--verdict`: the posts not indexed yet, blocked first, then the longest wait |
| GSC tab: AI Overview / AI Mode impressions | `aeo traffic ai-overview get` |
| GSC and GA4 tabs: explorer rankings | `aeo traffic explore get --kind gsc\|ga4 [--dimension query\|page\|source\|device] [--country XX]` |
| Search Console tab: full report (queries, pages, countries, devices, daily, Discover) | `aeo traffic search-console get [--source <gscSiteUrl>] [--limit 25]` |
| What fell or rose on Google between two periods, and why | `aeo traffic search-console get --compare previous\|year [--rank clicks\|impressions]` |
| Queries where two or more of our own pages compete | `aeo traffic search-console get --view overlap` |
| Managed site / customer-site tracker | `aeo traffic site get` |

GA4 detail, journey and event reports are built by a background job, as on the screen. When one is not built yet the read says so and returns the job id; read again in a minute rather than retrying in a loop.

### "Why did our Google traffic drop?"

1. `aeo traffic search-console get --compare previous`. Without a window it sets the last four settled weeks beside the four before. Read the week table first: if the fall is in one or two weeks, run it again with just those days as `--start` and `--end`. A four-week total can be up while last week collapsed.
2. Read where the click change comes from.
   - Shown less often: the pages lost ground or left the index, or fewer people searched. Position held and impressions fell on the brand's own name means fewer people looked for the brand.
   - Position moved: ranking. Compare the week it began with the Google updates listed in the same answer.
   - Same position, fewer clicks: the result page changed around the listing (`aeo seo result-page get --keyword "<query>"`, see [search-data.md](search-data.md)), or the title stopped earning the click.
   - Queries Google does not name: say that part cannot be explained by query, and use the page list.
3. "Places Google suddenly shows far less" is the daily check. Its starting week can be a one-off peak, so set it against the totals. "Not checked yet" and "could not be read" are not "no drop".
4. `aeo brand change list --since <the week before> --until <the week it began>` for what changed on our side: articles taken down, pages replaced, site edits.
5. `aeo seo indexing list --q <word from the address>` for each lost page as it stands today.
6. For a season, `--compare year`.

Say which cause the numbers support and which is only possible. A Google update in the same week is a possible cause. A manual action shows only in Search Console under Manual actions: open it in the browser and read it before you call it a penalty or rule one out ([when you cannot get in](gsc-indexing.md#3-gsc-접근-확인)).

### "Do our own articles compete with each other?"

`aeo traffic search-console get --view overlap`. Two pages near the top are fine. It is a problem when both sit low or both miss the same intent: keep the stronger page, fold the other into it, and redirect. Read both pages before recommending that; the table shows a shared query, not a shared purpose.

### "We have done this for months. Should we go on?"

You speak for the company that sells this work. Say what the numbers say, also when they say stop. Money already spent is not a reason to go on.

1. **Before and now.** `aeo visibility history list` for the first check, then `aeo visibility compare get --compare-to <its date>`. Only questions asked both times count, and it says whether a move is bigger than ordinary wobble. No early check: say there is no starting point, and take today as one.
2. **What it brought.** `aeo traffic summary get` for the first months and the latest ones, and `aeo traffic attribution get --days 180 --detail conversions`. Visits from AI are undercounted, so ask what new customers answered to "how did you hear about us?".
3. **What it cost.** The plan's price is in `aeo account plan list`. A contract's price, outside placements and the hours people spent reviewing are not on file: ask for them. Without them, say the sum is incomplete.
4. **One sum.** All of the cost divided by the inquiries or orders that can be traced here, beside what one costs them elsewhere, such as in ads. Call it an upper limit, because some buyers cannot be traced.
5. **What else happened.** Season (`aeo traffic search-console get --compare year`), ads or press in the same months, and `aeo brand change list` for our own changes.

| What the numbers show | Advice |
|---|---|
| Named more in questions buyers ask, and visits or inquiries rose | Go on, and put more into what worked |
| Named more, but no visits or inquiries | Go on only with a change: questions closer to buying, and pages that lead to an inquiry. Not more articles of the same kind |
| Nothing moved, although the articles have been indexed for three months | Stop adding articles. Find what blocks it (not indexed, crawlers refused, nobody else writes about the brand), fix that, and measure once more |
| Nothing moved, and what blocks it will not be fixed | Stop |

**Agree now on when to stop:** which questions, which number, which date. For example: "If by the end of March these ten questions do not name us more often than today, and no inquiry can be traced here, we stop."

### `aeo diag report --command <cmd>`

```bash
aeo diag report --command "<cmd>" [--status-code <code>] [--response-body <text>] [--context "<one sentence>"]
```

Submit command-execution diagnostics when a command fails. Required flag: `--command`. Optional: `--status-code`, `--response-body`, `--context`. Not the same as `aeo report snapshot create`, which creates a shareable report link.
