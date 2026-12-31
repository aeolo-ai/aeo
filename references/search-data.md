# Search volume, Google's result page, and who links to a site

| The question | Command | Credits |
|---|---|---|
| How often is this searched each month? | `aeo seo keyword get\|run --keywords "a, b"` | `run`: 1 for up to 100 terms |
| Our position held, so why did clicks fall? | `aeo seo result-page get --keyword "a"` | None. 100 new searches a day for each brand |
| Who links to us, and to which of our pages? | `aeo seo backlink get\|run` | `run`: 3 per site |
| Is this site worth buying a link or an article on? | `aeo seo backlink get\|run <domain>` | `run`: 3 per site |

`get` shows what was already looked up and never costs anything. `run` looks up what is missing: say the price and get a yes first. What was looked up stays free for everyone (search terms 30 days, links 14 days), so read `get` before `run`. A lookup that fails takes no credits.

All of it is for one country. The default is the brand's own market; `--market US` changes it.

## How often a term is searched

- Give the number with its source, country and month: "Google, Korea, about 1,900 a month, average of the last twelve months".
- "No number" is not zero. Google leaves out rare terms and some sensitive ones. A term customers clearly use is still worth writing about.
- These are Google searches only. **Naver's counts are not here.** Naver shows them in the keyword tool of its own ads account, so tell the person to look there, and read what they paste. Naver's trend index is relative and its number of documents counts supply, not demand: never call either of them search volume.
- Nobody publishes how often people ask an AI assistant something. Do not turn a search count into one.
- Compare the latest month with the same month a year before. One month against the next is mostly season.

## Same position, fewer clicks

1. `aeo traffic search-console get` finds the searches where the position held and the click rate fell.
2. `aeo seo result-page get --keyword "<that search>"` shows what the page carried on each date we have: an AI overview, map results, "People also ask", videos.
3. If something large appeared above the results in the same period, that is the likely cause. Rewriting the title will not bring those clicks back. Aim to be cited in the AI overview, and judge the page by the visitors and inquiries it still brings.
4. If nothing on the page changed, look at the average itself: a position averaged over many searches or countries can hide a fall in the one that mattered.

A change happened somewhere between two dates, not on the later date. Rare searches often have no kept copy: say the history is unknown and look at the page as it is now.

## Is a site selling links worth it?

Read the site itself, one article it already sold, and `aeo seo backlink run <domain>`. Reasons not to buy:

| What to look at | Reason to refuse |
|---|---|
| Visits from Google | Close to none, or far below what the seller claims |
| Sites linking, month by month | Hundreds appeared in one or two months and then nothing |
| Separate networks | Many linking sites on few networks: probably one owner |
| Strongest sites linking here | Names that have nothing to do with its subject: casinos, loans, coupons |
| Its articles | Unrelated subjects side by side, no named author, every article linking out to a shop |
| Paid articles | Not marked as advertising. Undisclosed paid links break Google's rules for both sides |

Strength out of 100 is an index's estimate. It can be bought too, so it is never the reason to say yes. A link count does not carry over into AI citations: what helps there is an independent article that names the brand and gives a reader a reason to choose it. If the offer is "N links" and not "an article people will read", the answer is no.

Do not buy links to raise a ranking. Paid placement is advertising: judge it by the readers it brings, and have it marked as such (`rel="sponsored"`).

## May an old article go?

Read three things for the address before deciding: visits (`aeo traffic page list`), citations in AI answers (`aeo visibility own-citation list`), and links from other sites ("Pages they link to" in `aeo seo backlink get`).

| What it has | What to do |
|---|---|
| Cited in AI answers, or linked from other sites | Keep the address. Correct the article in place |
| Same subject as a better article of ours | Merge into the better one and redirect the old address there (301) |
| None of the three, and still true and useful | Leave it. Few visits is not a reason to delete |
| None of the three, and wrong, thin or about something no longer sold | Take it down. Redirect only if a close replacement exists |

"No links" can only be said after a lookup: "not looked up" is unknown.

## What these numbers are not

Strength, spam signs and visits from Google are estimates from an index of the web. Never put them beside Google Analytics or Search Console numbers, and never call them measured.
