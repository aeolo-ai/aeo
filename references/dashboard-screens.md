# Dashboard screens

<!-- Generated from packages/core/src/connector/screen-commands.ts. Edit that table, then run:
     pnpm --filter @geo/api exec tsx scripts/sync-screen-commands-doc.ts -->

Each command below reads or changes one dashboard screen through the same route the screen calls, so it returns what the screen shows and enforces the screen's rules (owner-only actions stay owner-only). `aeo <group>` alone prints that group's commands. Writes marked _(write)_, _(execute)_ or _(external)_ change something: show the user what will change and get their yes first.

## team — Members screen: team, roles, invitations

- `aeo team get` — What the signed-in person belongs to: the team they own (members, pending invitations), teams they joined, and domains they were invited to alone. Each owner has one team, and its members reach all the owner's domains.
- `aeo team invite --email <email> --role editor|viewer` — Invite a person to the team you own (sends the invitation mail). They reach ALL your domains, including future ones; to share one domain use `team member invite`. Confirm first; the response lists them in team_domains. _(external)_
- `aeo team member invite --email <email> --role editor|viewer|owner` — Invite to this domain only; for every domain of the team use `team invite`. Invite a person by email (sends the invitation mail). Owner/editor rules as on the Members screen. Confirm the address and role with the user first. _(external)_

## account chat-usage — Agent chat usage meter

- `aeo account chat-usage get` — Agent chat usage meter for the selected domain (used/limit and reset), as on Settings › Billing.

## account plan — Purchasable plans (read only)

- `aeo account plan list` — Purchasable plans with prices and credits, as on the Plans screen. Reading only: the agent never starts a checkout.

## report monthly — Stored monthly report (Reports screen)

- `aeo report monthly get [--month YYYY-MM | --start YYYY-MM-DD --end YYYY-MM-DD] [--time-zone Area/City]` — The stored report on the Reports screen for a month (default: this month, UTC) or a date range: score, trend, what changed, traffic, work completed, index status, per-engine scores. Reads the stored copy; it does not generate one.

## report delivery — Report email delivery

- `aeo report delivery get` — Report email delivery: on/off and recipients.
- `aeo report delivery update --input-json '{"enabled":true,"recipients":["a@x.com"],"locale":"en|ko","timeZone":"Asia/Seoul","revision":N}'` — Turn report emails on/off and replace recipients, language and time zone. Read `report delivery get` first and send its revision back. _(write)_

## report check — Stored report for one check

- `aeo report check get <checkId>` — The stored report for one visibility check (reads the stored copy; does not generate).

## report opportunity — Visibility × Search Console opportunities

- `aeo report opportunity list [--limit 20]` — Opportunities that cross AI visibility with Search Console (the traffic report's gap-first list).

## automation calendar — Automation calendar month

- `aeo automation calendar get [--month YYYY-MM]` — The Automation calendar month: every booked writing, visibility, review and deploy event with totals.

## content history — Article revision history

- `aeo content history list <id> [--limit 50]` — An article's revision history (who/when/what changed).

## content revision — Article revisions and restore

- `aeo content revision get <id> <revision>` — One stored revision of an article: the passages it added and dropped, then its text.
- `aeo content revision restore <id> <revision> [--expected-updated-at ISO]` — Restore an article to a stored revision (the current text is kept as a new revision). _(write)_

## content refresh — Refresh a published article at its live URL

- `aeo content refresh get <id>` — Refresh state of a published article: the live text, the latest refresh job, its draft (compare before applying), applied refreshes and when the next one is allowed (28 days apart).
- `aeo content refresh run <id> [--mode fast|default|deep]` — Start a refresh of a published article: writes an improved draft of the same article (same URL, same reader question) for review. Costs writing credits. Nothing on the live page changes until apply. _(execute)_
- `aeo content refresh apply <id> --job <writingJobId> --expected-updated-at ISO` — Replace the live article with its reviewed refresh draft and push it to the site. Keeps URL, publish date and cover. Show the user the draft and get their approval first; refused if the live article or the site post changed since. _(external)_
- `aeo content refresh verify <id>` — Check that the live page now shows the applied refresh (fetches the public URL; the result is kept on the refresh). Run after apply; the managed site can take a few minutes. _(write)_

## content comment — Article comment threads

- `aeo content comment list <id>` — Comment threads on an article (anchors, messages, status).
- `aeo content comment reply <id> <threadId> --body "…"` — Reply in a comment thread. _(write)_
- `aeo content comment update <id> <threadId> --input-json '{"status":"resolved"}'` — Resolve/reopen or edit a comment thread. _(write)_

## content schedule — Timed publishing

- `aeo content schedule --input-json '{"items":[{"content_id":"…","publish_at":"ISO",…}]}'` — Book timed publishing for articles (the Articles screen's schedule). Items as the screen sends them. _(write)_

## content unschedule — Cancel timed publishing

- `aeo content unschedule --input-json '{"items":[{"content_id":"…"}]}'` — Cancel booked timed publishing. _(write)_

## content publication — Why an article is not live

- `aeo content publication list [--id <contentId>] [--limit 10] [--offset 0]` — Start here when the user asks why an article did not go up. Articles that were booked, approved or sent and are not live, missed bookings first, with the one thing that stops each (`why`), what to do (`next`) and whether it goes out by itself (`retriesItself`). `--id` answers for one article, live or not. Articles whose time has not come are under `upcoming`; `automaticWriting` says whether new articles are being written at all.

## content job — Writing jobs: stop or retry

- `aeo content job cancel <jobId>` — Stop a writing job that is still running (use `content job delete` to remove finished jobs). _(write)_
- `aeo content job retry <jobId>` — Retry a failed writing job with its original inputs (credit-metered). _(execute)_

## content thumbnail — Cover-only push to live post

- `aeo content thumbnail publish <contentId> --platform shopify|wordpress` — Push only the cover image to the live post (body and title untouched). _(external)_

## content wordpress — Pull live WordPress post back into draft

- `aeo content wordpress pull <id>` — Copy the live WordPress post back into the article (the fix when a redeploy refuses with REMOTE_MODIFIED). _(write)_

## content family — Article language family

- `aeo content family get <id>` — An article's language family: the original and every edition with status (the edition switcher).

## content schema — Article structured data

- `aeo content schema get <id>` — The structured data (JSON-LD) the article ships with.

## content legal — Regulatory/legal review state

- `aeo content legal get <id>` — An article's regulatory/legal review state: submissions, findings and who approved.

## content setting — Writing inputs, web research scope, per-site review language and regulatory review, planning overview, models

- `aeo content setting planning-overview get [--channel-id <id>]` — The planning overview the agent panel shows: what the next articles are built from, for the brand or one site.
- `aeo content setting regulatory get --channel-id <id>` — One site's regulatory review setting (the brand default unless that site overrides it).

## content source — Source library: channels, documents, suggestions, Drive

- `aeo content source list` — The source library: registered channels (owned/other, on/off) the writer may draw from.
- `aeo content source document list [--channel-id <id>]` — Ingested source documents (articles, videos, Drive docs).
- `aeo content source document get <documentId>` — One ingested source document.
- `aeo content source convert <documentId> --input-json '{...}'` — Turn a source document into an article draft, as the screen's convert. _(execute)_
- `aeo content source drive-folder create --folder-id <id>` — Register a Google Drive folder as a source channel. _(write)_
- `aeo content source drive-document create --file-id <id> [--channel-id <sourceId>]` — Import one Google Drive document as a source document. _(execute)_

## content reference — Reference analysis jobs and destination tone analysis

- `aeo content reference tone list [--provider <p>]` — Tone analysis jobs for this brand.
- `aeo content reference tone run --input-json '{"provider":"…","channelId":"…",…}'` — Run a destination's tone analysis, as its Tone tab. _(execute)_

## brand setting — Regulatory profile, measured targets, store link UTM, OG template

- `aeo brand setting get` — Brand screen settings `brand update` does not show: regulatory_profile, prompt_targets (measured region × languages), store_link_params, og_template, writing_review_language (the language reviewers read drafts in) and the curated brand visual assets.
- `aeo brand setting update --input-json '{"regulatory_profile":{…}|"prompt_targets":[…]|"store_link_params":{…}|"og_template":{…}|"writing_review_language":"ko"}'` — Save one or more of those Brand screen settings. Only these keys are accepted; everything else stays with `brand update`. _(write)_

## brand memory — Dashboard screen

- `aeo brand memory list` — What the agent noted about this brand and nobody has confirmed yet, newest first, plus the last notes a person deleted. Not Brand Notes: writing does not read these.
- `aeo brand memory delete <noteId>` — Delete one unconfirmed note when the user says it is wrong or asks you to forget it. The agent stops reading it at once. Undo with `brand memory restore`. _(write)_
- `aeo brand memory restore <noteId>` — Bring back a deleted note (its id is under `deleted` in `brand memory list`). _(write)_

## brand change — What changed on the brand, by day

- `aeo brand change list [--since 2026-12-01] [--until 2026-12-28] [--kind measurement|questions|articles|pages|site|brand_names] [--limit 40] [--offset 0]` — Read this with `visibility compare get` when the user asks why a number moved or whether our work did it. What changed on the brand by day, newest first: how each measurement was set up, questions added or deleted, articles published, updated or taken down, pages, site edits, and names counted as this brand. Default: the last 30 days. It lists what happened and never proves a cause; `notRecorded` says what is missing.

## brand competitor — Tracked competitors, merges, blocklist, discovery

- `aeo brand competitor discovery get` — Brand setup's competitor discovery status and the competitors it found.
- `aeo brand competitor discovery run` — Start or continue brand setup's competitor discovery; save the picks with `brand update --competitors-json`. _(execute)_
- `aeo brand competitor list` — Tracked competitors as the comparison picker lists them.
- `aeo brand competitor merge list` — Competitor merge groups (names merged into one brand), revision and rebuild job.
- `aeo brand competitor merge create --input-json '{"checkId":"…","memberKeys":["a","b"],"representativeKey":"a","expectedRevision":N}'` — Merge competitor names into one brand, as the rankings card. _(write)_
- `aeo brand competitor merge delete <mergeId> --expected-revision N` — Undo a competitor merge. _(write)_
- `aeo brand competitor block list` — Excluded competitor names for this domain (brand_name_blocklist) and rebuild status.
- `aeo brand competitor block create --input-json '{"displayName":"Doctors"}'` — Exclude a non-brand or unwanted competitor name from visibility rankings and future extraction. _(write)_
- `aeo brand competitor block delete <nameKey>` — Restore an excluded competitor name back into rankings. _(write)_

## brand entitlement — Brand entitlements and billing scope

- `aeo brand entitlement get` — What this brand may use: engines, features, who is billed.

## brand capacity — Account brand slot capacity

- `aeo brand capacity get` — How many brands this account may add (used, limit, remaining).

## site hosted — Create/remove managed site and set languages

- `aeo site hosted create` — Create the managed site for this brand (Sites screen). _(write)_
- `aeo site hosted delete` — Remove the managed site. Its pages stop being served; confirm first. _(write)_

## site host — Managed site custom host

- `aeo site host get` — The managed site's custom host binding and its DNS/verify state.
- `aeo site host guide [--host <host>]` — Start here to connect the customer's own domain or subdomain to the managed site. Finds where the domain's DNS is hosted (nameservers -> Gabia, Cafe24, Whois, Cloudflare, GoDaddy, Route 53 …), the exact record to add (CNAME, or A for a root) shaped for that provider's form, the provider's click path, the rules (add only, never edit existing records; done = public DNS), and the next commands (bind -> add the record in the Desktop browser with approval -> poll `site host get`). Without --host it proposes the bound host or pages.<domain>. Read-only.
- `aeo site host guard --host <host>` — Run right after adding the record at the DNS provider: compares the zone's mail and site records (MX, TXT, apex/www/mail addresses, _dmarc) with the snapshot `site host guide` took, and lists anything besides the new record that changed. unchanged=false means stop and restore with the customer.
- `aeo site host bind --host <host> [--mode path]` — Bind a custom host to the managed site. _(write)_
- `aeo site host verify --article-path <path>` — Verify a path-mode host serves our articles at the given path.
- `aeo site host unbind` — Remove the managed site's custom host. _(write)_

## site folder — Create/rename/delete/sync managed site folders

- `aeo site folder sync` — Sync managed site folders with the destination. _(write)_

## site setting — Destination writing rules and footer

- `aeo site setting update <channelId> --input-json '{"writing_rules":"…"|"footer":{…}}'` — Save a destination's writing rules or the footer under its articles (the detail tabs `site update` does not carry). _(write)_

## site article — Articles served by the managed site

- `aeo site article list [--query limit=…&cursor=…&q=…&counts=1]` — What the managed site actually serves, with folder counts.

## site custom-site — Custom site verification tag, provision, verify and check

- `aeo site custom-site tag get <channelId>` — The verification meta tag to paste into a custom site's <head>.
- `aeo site custom-site check <channelId>` — Check whether a custom site serves our newest article.
- `aeo site custom-site provision <channelId> --url <articleBaseUrl>` — Issue a custom site's feed URL and channel-bound key before Verify, so the meta tag and the server-only AEOLO_KEY ship in one deploy. Mint-once: a repeat call returns the prefix with no key. _(write)_
- `aeo site custom-site verify <channelId> --url <articleBaseUrl>` — Verify a custom site's meta tag and connect it (the Sites screen Verify button). The first verify returns the channel-bound feed key once; set it as a server-only AEOLO_KEY. _(write)_

## site feed-key — Custom site feed key read and rotate

- `aeo site feed-key get <channelId>` — A verified custom site's feed key state (prefix, created) and its feed URL.
- `aeo site feed-key rotate <channelId>` — Issue a new channel-bound feed key and revoke the old one. The site stops reading the feed until AEOLO_KEY is replaced. _(write)_

## site wordpress — WordPress site info and categories

- `aeo site wordpress category list <channelId>` — The WordPress site's categories, to pick a publish target.
- `aeo site wordpress category update <channelId> --input-json '{"category_id":N|null,"category_name":"…"}'` — Set or clear the WordPress category. _(write)_

## site detect — Detect platform/stack for a URL

- `aeo site detect --url <url>` — What platform/stack a site runs (the add-site form's detection).

## seo indexing — Managed site search indexing switch

- `aeo seo indexing site get` — Whether search engines may index the managed site (open/hold).
- `aeo seo indexing site update --enabled true|false` — Open or hold search-engine indexing of the managed site. _(write)_

## seo sitemap — Search Console sitemap status and submit

- `aeo seo sitemap get [--channel-id <id>]` — Read Search Console connection and sitemap submission status for a site.
- `aeo seo sitemap submit [--channel-id <id>]` — Submit the sitemap to Google Search Console for one site (sitemap ping only — does NOT perform per-URL manual Request Indexing). _(external)_

## seo indexnow — IndexNow key adoption and URL submission

- `aeo seo indexnow key update --key <key> [--channel-id <id>]` — Adopt the IndexNow key a site already serves (as the Indexing screen's key step). _(write)_
- `aeo seo indexnow submit [--channel-id <id>]` — Send a site's article URLs to IndexNow now (Bing/Naver/Yandex only — Google ignores IndexNow; does NOT replace GSC manual URL indexing). _(external)_

## seo probe — Search engine setup site probe (robots, sitemap, llms, IndexNow key)

- `aeo seo probe get [--channel-id <id>] [--refresh true]` — Probe robots.txt, sitemap.xml, llms.txt, and self-served IndexNow key status for a site.

## seo status — Search Console connection and sitemap scope status

- `aeo seo status get [--query channelId=…&statuses=0]` — The Indexing screen's scope status: connection, sitemap linked in robots, on-read sitemap reconcile.

## seo audit — Past site-audit runs list

- `aeo seo audit list [--limit 10] [--channel-id <id>]` — Past site-audit runs, optionally for one site (the audit tab's history).

## page unpublish — Unpublish a page from its destination

- `aeo page unpublish <pageId> --channel-id <id>` — Take a published page off its destination and reset it to approved (managed sites only; the live URL starts returning the origin's response). _(external)_

## prompt deleted — Deleted and untracked prompts

- `aeo prompt deleted list [--q text] [--offset N]` — Deleted and untracked prompts (the restore list).

## prompt restore — Restore a prompt

- `aeo prompt restore <promptId>` — Restore a deleted or untracked prompt. _(write)_

## prompt research — Prompt research context

- `aeo prompt research get <promptId>` — A prompt's topic and market context for its region and language.

## prompt coverage — Tracked-prompt quota

- `aeo prompt coverage get` — Tracked-prompt quota (used/limit) and which prompts count toward measurement.

## prompt candidate — Candidate prompts and tracked quota management

- `aeo prompt candidate list` — Candidate prompts: not measured weekly, no tracked-prompt slot, runnable individually. Includes the tracked quota. Same data and rules as the dashboard screen.
- `aeo prompt candidate create --input-json <json>` — Add candidate prompts: {"prompts":[{"prompt":"...","language?":"ko","regions?":["KR"]}]}. Existing text comes back in `skipped`. Write each as a sentence a person would type, one concern per prompt. _(write)_
- `aeo prompt candidate promote --input-json <json>` — Move candidates into the weekly measured set: {"ids":["<promptId>"]}. Fails whole with TRACKED_PROMPT_LIMIT when the plan limit would be exceeded. Show the count and confirm first. _(write)_
- `aeo prompt candidate demote --input-json <json>` — Archive measured prompts back to candidates instead of deleting them: {"ids":["<promptId>"]}. They leave the weekly run and free their slot; past results stay; `prompt candidate promote` brings them back. _(write)_

## visibility source — Cited sources with filters

- `aeo visibility source list [--check-id <id>] [--engines chatgpt,gemini] [--locales KR,US] [--langs ko,en]` — Cited sources with the Sources lens filters (engine, market, language) for any check.

## visibility quote — Credit quote before visibility check

- `aeo visibility quote get [--engines chatgpt,gemini]` — The free credit quote before a visibility check: prompts, engines, credits.

## visibility active-job — Running visibility check status

- `aeo visibility active-job get` — The running visibility check, if any: phase, progress, estimate.

## traffic ga-event — GA4 event catalog and single-event report

- `aeo traffic ga-event list --query startDate=…&endDate=…[&propertyId=…][&siteHost=…]` — The GA4 event catalog (every event name and count) the event picker shows. Without propertyId: the property connected to this brand.
- `aeo traffic ga-event get --query startDate=…&endDate=…&eventName=…&scope=all|landing_page|aeolo_campaign|article_context[&propertyId=…]` — One GA4 event. scope=landing_page says which page the visits that sent it started on, our articles first: which article led to an enquiry. scope=all is by day and source.

## traffic conversion-event — GA4 conversion events setting

- `aeo traffic conversion-event list --query propertyId=…` — Which GA4 events count as conversions on the traffic flow. Empty = the property's own key events.
- `aeo traffic conversion-event update --input-json '{"propertyId":"123","eventNames":["consult_submit"]}'` — Replace the conversion events for one GA4 property (up to 10; [] = back to GA4 key events). Read `traffic ga-event list` for valid names first. _(write)_

## traffic page-ga — GA4 stats for one page URL

- `aeo traffic page-ga get --query propertyId=…&pageUrl=…&startDate=…&endDate=…` — GA4 stats for any page URL and dates.

## traffic page-gsc — GSC stats for one page URL

- `aeo traffic page-gsc get --query siteUrl=…&pageUrl=…&startDate=…&endDate=…` — Search Console stats for any page URL and dates.

## traffic history — Managed site traffic history

- `aeo traffic history list [--query days=30&sourceId=…]` — Managed-site traffic history for a source.

## traffic collector — Aeolo visit counter on the customer site: settings and tag

- `aeo traffic collector get` — Aeolo's own visit counter on the customer's site: on or off, accepted addresses and paths. Its tag, from siteId and pixelUrl: <script async src="{pixelUrl}" data-site-id="{siteId}" data-paths="{paths}"></script>. It counts visitors after they agree in the site's consent tool. On a site without one it counts nobody unless the tag also has data-posture="opt-out". Its numbers are in `traffic site get`.
- `aeo traffic collector update --input-json '{"origins":["https://www.example.com"],"paths":["/"],"enabled":true}'` — Turn on Aeolo's own visit counter for the customer's site, or pause it (enabled=false). Replaces the whole setting. It counts nothing until its tag is in the head of the site. _(write)_

## Not reachable on purpose

- Settings › Developer API tokens (list/create/revoke): Credential minting stays with the person: an agent that can mint tokens can hand out standing access.
- Settings › Account delete, Settings › Domains delete: Irreversible account/brand deletion stays a person's click.
- Settings › Billing checkout, customer portal, store billing sync: Purchases and payment-method changes are never made by the agent.
- Settings › Account dashboard language: Client-only preference of the viewer's browser.
- Article professional legal approval (legal-publication-review approvals): Approval by a qualified reviewer must be that person's own act; `content approve` states it does not grant it.
- Onboarding › 30-question review and confirm (topics/onboarding-questions draft, revise, confirm): A person reviews the 30 questions on screen, and confirming spends the brand's one free first visibility check, which cannot be retried. The CLI runs the `content topic` / `prompt` path instead (docs/decisions/onboarding-questions-stay-on-web.md).
- Gallery file upload: Needs the file bytes from the viewer's device; the agent pins an image by URL with `image thumbnail update` instead.
- Leads (/leads): Agency sales-lead prospecting workspace is a separate agency workflow and intentionally excluded from the standard aeo CLI surface.
