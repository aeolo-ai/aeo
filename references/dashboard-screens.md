# Dashboard screens

<!-- Generated from packages/core/src/connector/screen-commands.ts. Edit that table, then run:
     pnpm --filter @geo/api exec tsx scripts/sync-screen-commands-doc.ts -->

Each command below reads or changes one dashboard screen through the same route the screen calls, so it returns what the screen shows and enforces the screen's rules (owner-only actions stay owner-only). `aeo <group>` alone prints that group's commands. Writes marked _(write)_, _(execute)_ or _(external)_ change something: show the user what will change and get their yes first.

## team — Members screen: team, roles, invitations

- `aeo team member list` — Team members of this domain with role and join date. Same data and rules as the dashboard screen.
- `aeo team member invitation list` — Pending invitations of this domain (email, role, expiry). Same data and rules as the dashboard screen.
- `aeo team get` — What the signed-in person belongs to: the team they own (members, pending invitations), teams they joined, and domains they were invited to alone. Each owner has one team, and its members reach all the owner's domains.
- `aeo team rename --name <name>` — Rename the team you own. The default name is "{Owner}'s Team". _(write)_
- `aeo team invite --email <email> --role editor|viewer` — Invite a person to the team you own (sends the invitation mail). They reach ALL your domains, including future ones; to share one domain use `team member invite`. Confirm first; the response lists them in team_domains. _(external)_
- `aeo team invite-link create --role editor|viewer` — Create a one-time team invite link with no email and no mail. Whoever opens it first joins the team you own and reaches ALL your domains, including future ones; it expires in 7 days. Anyone holding the link can use it, so confirm the role first. Cancel with `team invite cancel`. _(write)_
- `aeo team invite cancel <invitationId>` — Cancel a pending invitation to your team. _(write)_
- `aeo team role update <userId> --role editor|viewer` — Change a team member's role on all your domains. _(write)_
- `aeo team delete <userId>` — Remove a person from your team and all your domains. Confirm first. _(write)_
- `aeo team leave --owner-id <ownerId>` — Leave a team you joined (owner_id from `team get`). You lose all its domains. Confirm first. _(write)_
- `aeo team member invite --email <email> --role editor|viewer|owner` — Invite to this domain only; for every domain of the team use `team invite`. Invite a person by email (sends the invitation mail). Owner/editor rules as on the Members screen. Confirm the address and role with the user first. _(external)_
- `aeo team member invite-link create --email <email> --role editor|viewer` — Create an invite link addressed to one email, without sending mail. This domain only. _(write)_
- `aeo team member invite cancel <invitationId>` — Cancel a pending invitation. _(write)_
- `aeo team member role update <memberId> --role owner|editor|viewer` — Change a member's role (owners only; the last owner cannot be demoted). memberId is the user_id from `team member list`. _(write)_
- `aeo team member delete <memberId>` — A team member is removed with `team delete`. Remove a member from this domain, or leave it yourself (your own user_id; memberId is the user_id from `team member list`). Irreversible for that member's access; confirm first. _(write)_
- `aeo team invitation list` — Invitations addressed to the signed-in user, across domains (the Home invitation banner).
- `aeo team invitation decline <invitationId>` — Decline an invitation addressed to the signed-in user. _(write)_
- `aeo team invitation accept --token <token>` — Accept an invitation from its link token (joins that brand). _(write)_

## account chat-usage — Agent chat usage meter

- `aeo account chat-usage get` — Agent chat usage meter for the selected domain (used/limit and reset), as on Settings › Billing.

## account plan — Purchasable plans (read only)

- `aeo account plan list` — Purchasable plans with prices and credits, as on the Plans screen. Reading only: the agent never starts a checkout.

## report monthly — Stored monthly report (Reports screen)

- `aeo report monthly get [--month YYYY-MM | --start YYYY-MM-DD --end YYYY-MM-DD] [--time-zone Area/City]` — The stored report on the Reports screen for a month (default: this month, UTC) or a date range: score, trend, what changed, traffic, work completed, index status, per-engine scores. Reads the stored copy; it does not generate one.

## report delivery — Report email delivery

- `aeo report delivery get` — Report email delivery: on/off and recipients.
- `aeo report delivery update --input-json '{"enabled":true,"recipients":["a@x.com"],"locale":"en|ko","timeZone":"Asia/Seoul","revision":N}'` — Turn report emails on/off and replace recipients, language and time zone. Read `report delivery get` first and send its revision back. _(write)_

## report layout — Report layout presets

- `aeo report layout list` — Saved report layout presets for the selected brand. Element order and widths only; data follows the selected report period.
- `aeo report layout create --input-json <json>` — Save a report layout preset (a report template): {name,spec:{version:2,blocks:[{id,type:"section",section,width:"full"|"half"}],only?:true,period?:"latest"|"this_month"|"last_month"|"last_7"|"last_30"|"last_90"}}. only=true shows just the listed sections; period opens the template on that relative period. Requires editor access. _(write)_
- `aeo report layout update <layoutId> --input-json <json>` — Update a report layout preset. Read `report layout list` first; send name, spec, and expectedUpdatedAt from the stored preset. Conflicting edits are rejected. _(write)_

## report check — Stored report for one check

- `aeo report check get <checkId>` — The stored report for one visibility check (reads the stored copy; does not generate).

## report opportunity — Visibility × Search Console opportunities

- `aeo report opportunity list [--limit 20]` — Opportunities that cross AI visibility with Search Console (the traffic report's gap-first list).

## report discover — Discover AI-search research sessions and shareable HTML/PDF reports

- `aeo report discover list` — List Discover AI-search research sessions for this domain with credit budget state and shareable HTML/PDF report links.
- `aeo report discover get <sessionId> [--section summary|prompts|competitors|citations|demand|audits|raw_sample]` — Read one Discover research session's stored findings, scores, demand data, URL audits, and shareable report links.

## automation calendar — Automation calendar month

- `aeo automation calendar get [--month YYYY-MM]` — The Automation calendar month: every booked writing, visibility, review and deploy event with totals.

## content history — Article revision history

- `aeo content history list <id> [--limit 50]` — An article's revision history (who/when/what changed).

## content revision — Article revisions and restore

- `aeo content revision get <id> <revision>` — One stored revision of an article.
- `aeo content revision restore <id> <revision> [--expected-updated-at ISO]` — Restore an article to a stored revision (the current text is kept as a new revision). _(write)_

## content refresh — Refresh a published article at its live URL

- `aeo content refresh get <id>` — Refresh state of a published article: the live text, the latest refresh job, its draft (compare before applying), applied refreshes and when the next one is allowed (28 days apart).
- `aeo content refresh run <id> [--mode fast|default|deep]` — Start a refresh of a published article: writes an improved draft of the same article (same URL, same reader question) for review. Costs writing credits. Nothing on the live page changes until apply. _(execute)_
- `aeo content refresh apply <id> --job <writingJobId> --expected-updated-at ISO` — Replace the live article with its reviewed refresh draft and push it to the site. Keeps URL, publish date and cover. Show the user the draft and get their approval first; refused if the live article or the site post changed since. _(external)_
- `aeo content refresh verify <id>` — Check that the live page now shows the applied refresh (fetches the public URL; the result is kept on the refresh). Run after apply; the managed site can take a few minutes. _(write)_

## content comment — Article comment threads

- `aeo content comment list <id>` — Comment threads on an article (anchors, messages, status).
- `aeo content comment create <id> --input-json '{"anchorQuote":"…","body":"…"}'` — Start a comment thread on a quoted passage. _(write)_
- `aeo content comment reply <id> <threadId> --body "…"` — Reply in a comment thread. _(write)_
- `aeo content comment update <id> <threadId> --input-json '{"status":"resolved"}'` — Resolve/reopen or edit a comment thread. _(write)_
- `aeo content comment delete <id> <threadId>` — Delete a comment thread. _(write)_
- `aeo content comment agent <id> <threadId> --block-html '<p>…</p>'` — Ask the editor's AI to answer a comment thread with a proposed patch (chat-metered). _(execute)_

## content customer-review — Customer confirmation of articles Aeolo approved and published on their behalf

- `aeo content customer-review set <id> --reviewed true|false` — Mark or unmark the customer's confirmation on a published article Aeolo approved on their behalf. _(write)_

## content schedule — Timed publishing

- `aeo content schedule --input-json '{"items":[{"content_id":"…","publish_at":"ISO",…}]}'` — Book timed publishing for articles (the Articles screen's schedule). Items as the screen sends them. _(write)_

## content unschedule — Cancel timed publishing

- `aeo content unschedule --input-json '{"items":[{"content_id":"…"}]}'` — Cancel booked timed publishing. _(write)_

## content job — Writing jobs: stop or retry

- `aeo content job cancel <jobId>` — Stop a writing job that is still running (use `content job delete` to remove finished jobs). _(write)_
- `aeo content job retry <jobId>` — Retry a failed writing job with its original inputs (credit-metered). _(execute)_

## content create — Create blank draft

- `aeo content create [--title …] [--article-type …] [--language …]` — Create a blank draft (the New article button). _(write)_

## content edition — Hand-written locale edition

- `aeo content edition manual create <id> --language <locale>` — Add an empty locale edition to write by hand (no credits; `content edition create` generates one). _(write)_

## content batch — Bulk article update, delete, or publish

- `aeo content batch update --input-json '{"ids":["…"],"updates":{"status":"…"}}'` — Change several articles at once, as the Articles screen's selection bar does. _(write)_
- `aeo content batch delete --input-json '{"ids":["…"]}'` — Delete several articles at once. Confirm the list first. _(write)_
- `aeo content batch publish --platform shopify|wordpress|cafe24 --input-json '{"channel_id":"…","content_ids":[…]}'` — Deploy several articles to one destination at once. _(external)_

## content begin-edit — Open review revision of approved article

- `aeo content begin-edit <id> --expected-updated-at ISO` — Open a review revision of an approved article without touching the live version. _(write)_

## content thumbnail — Cover-only push to live post

- `aeo content thumbnail publish <contentId> --platform shopify|wordpress` — Push only the cover image to the live post (body and title untouched). _(external)_

## content wordpress — Pull live WordPress post back into draft

- `aeo content wordpress pull <id>` — Copy the live WordPress post back into the article (the fix when a redeploy refuses with REMOTE_MODIFIED). _(write)_

## content family — Article language family

- `aeo content family get <id>` — An article's language family: the original and every edition with status (the edition switcher).

## content schema — Article structured data

- `aeo content schema get <id>` — The structured data (JSON-LD) the article ships with.

## content image — Images linked to an article

- `aeo content image list <id> [--limit 40]` — Images linked to an article (the thumbnail picker).

## content legal — Regulatory/legal review state

- `aeo content legal get <id>` — An article's regulatory/legal review state: submissions, findings and who approved.

## content og-asset — Cover/sharing-card template assets

- `aeo content og-asset list` — The cover frame and sharing-card template assets (logo, background, frame).

## content og-preview — Cover/sharing-card preview

- `aeo content og-preview create --input-json '{"sampleTitle":"…",…}'` — Render the sharing-card/cover template preview for a sample title.

## content journal — Publication review journal, queue and general approval

- `aeo content journal list [--queue]` — Publication review journal: what was reviewed, changed and approved, or (--queue) what waits for review.
- `aeo content journal approve <contentId> --fingerprint <f>` — The review journal's general publication approval for an article (not the professional legal approval). Fingerprint from `content legal get`. _(write)_

## content setting — Writing inputs, web research scope, per-site review language and regulatory review, planning overview, models

- `aeo content setting review-language get --channel-id <id>` — The language reviewers read one blog destination's drafts in (the brand default unless that site overrides it).
- `aeo content setting review-language update --channel-id <id> --language <locale>` — Override the review language for one blog destination (the brand default is `brand setting update --input-json '{"writing_review_language":"..."}'`). _(write)_
- `aeo content setting planning-overview get [--channel-id <id>]` — The planning overview the agent panel shows: what the next articles are built from, for the brand or one site.
- `aeo content setting regulatory get --channel-id <id>` — One site's regulatory review setting (the brand default unless that site overrides it).
- `aeo content setting regulatory update --channel-id <id> --input-json '{"vertical":"medical|cosmetics|legal","review":"off|annotate|annotate_fix","targetMarket":"KR","notes":"…"}'` — Override the regulatory review for one site. _(write)_
- `aeo content setting input get` — Which inputs writing uses (brand notes, strategy, sources, web search…) and their state.
- `aeo content setting input update <node> --input-json '{...}'` — Turn one writing input on/off or change it, as the screen's switchboard. _(write)_
- `aeo content setting web-search get` — Web research scope for writing (allowed/blocked sources).
- `aeo content setting web-search update --input-json '{...}'` — Save the web research scope. Read `content setting web-search get` first. _(write)_
- `aeo content setting model list` — Which AI vendor writes each writing stage.

## content source — Source library: channels, documents, suggestions, Drive

- `aeo content source list` — The source library: registered channels (owned/other, on/off) the writer may draw from.
- `aeo content source create --input <url-or-handle> [--owned true|false] [--scope <s>]` — Register a source channel (site, YouTube, Instagram…). _(write)_
- `aeo content source update <sourceId> --owned true|false` — Mark a source as the brand's own channel or someone else's. _(write)_
- `aeo content source usage update <sourceId> --enabled true|false` — Switch a source on or off for writing. _(write)_
- `aeo content source delete <sourceId>` — Remove a source channel from the library. _(write)_
- `aeo content source suggestion list` — Suggested source candidates and which are reserved.
- `aeo content source document list [--channel-id <id>]` — Ingested source documents (articles, videos, Drive docs).
- `aeo content source document get <documentId>` — One ingested source document.
- `aeo content source article create --url <url> [--channel-id <sourceId>]` — Ingest one web article as a source document. _(execute)_
- `aeo content source video create --video-id <id> [--channel-id <sourceId>]` — Ingest one video (transcript) as a source document. _(execute)_
- `aeo content source video list <sourceId> [--continuation <token>]` — A source channel's videos with ingest state (the video picker).
- `aeo content source collect <sourceId>` — Collect an Instagram source channel now. _(execute)_
- `aeo content source convert <documentId> --input-json '{...}'` — Turn a source document into an article draft, as the screen's convert. _(execute)_
- `aeo content source brief create <documentId> [--input-json '{"targetPromptId":"…","topicId":"…"}']` — Pull a writing brief out of a source document. _(execute)_
- `aeo content source reserve <candidateId>` — Reserve a suggested source for the next article. _(write)_
- `aeo content source unreserve <candidateId>` — Release a reserved source. _(write)_
- `aeo content source reserve-item --input-json '{"channelRowId":"…","externalId":"…","url":"…","title":"…"}'` — Reserve a source item that has no candidate row yet. _(write)_
- `aeo content source drive-folder create --folder-id <id>` — Register a Google Drive folder as a source channel. _(write)_
- `aeo content source drive-document create --file-id <id> [--channel-id <sourceId>]` — Import one Google Drive document as a source document. _(execute)_

## content reference — Reference analysis jobs and destination tone analysis

- `aeo content reference job list --media <type>` — Reference analysis jobs for one media type (visual_asset, instagram_reels, …), as the reference panels list them.
- `aeo content reference tone run --input-json '{"provider":"…","channelId":"…",…}'` — Run a destination's tone analysis, as its Tone tab. _(execute)_
- `aeo content reference tone list [--provider <p>]` — Tone analysis jobs for this brand.
- `aeo content reference tone get <jobId>` — One tone analysis job and its result.
- `aeo content reference tone delete <jobId>` — Delete a tone analysis. _(write)_

## brand setting — Regulatory profile, measured targets, store link UTM, OG template

- `aeo brand setting get` — Brand screen settings `brand update` does not show: regulatory_profile, prompt_targets (measured region × languages), store_link_params, og_template, writing_review_language (the language reviewers read drafts in) and the curated brand visual assets.
- `aeo brand setting update --input-json '{"regulatory_profile":{…}|"prompt_targets":[…]|"store_link_params":{…}|"og_template":{…}|"writing_review_language":"ko"}'` — Save one or more of those Brand screen settings. Only these keys are accepted; everything else stays with `brand update`. _(write)_

## brand visual-asset — Curated brand visual assets

- `aeo brand visual-asset update --input-json '[{"url":"…","kind":"…",…}]'` — Replace the curated brand visual assets (the crawled images the Brand screen lets you keep or drop). Read `brand setting get` first. _(write)_

## brand location — Brand locations and location check

- `aeo brand location list` — Brand locations (stores/clinics) on the Brand screen.
- `aeo brand location create --input-json '{"name":"…","locality":"…","streetAddress":"…","telephone":"…","siteUrl":"https://…","gbpUrl":"https://…"}'` — Add a brand location. _(write)_
- `aeo brand location update <locationId> --input-json '{...}'` — Edit a brand location. _(write)_
- `aeo brand location delete <locationId>` — Delete a brand location. _(write)_
- `aeo brand location check run` — Start the location visibility check (pilot brands, as on screen). _(execute)_
- `aeo brand location check poll <jobId>` — Poll a location check.

## brand family — Brand family discovery

- `aeo brand family discover` — Discover the brand family (parent, sibling, product brands) as brand setup does; save the result with `brand update --family-json`. _(execute)_

## brand competitor — Tracked competitors, merges, blocklist, discovery

- `aeo brand competitor discovery get` — Brand setup's competitor discovery status and the competitors it found.
- `aeo brand competitor discover` — Start or continue brand setup's competitor discovery; save the picks with `brand update --competitors-json`. _(execute)_
- `aeo brand competitor list` — Tracked competitors as the comparison picker lists them.
- `aeo brand competitor track --input-json '{"name":"…","domain":"example.com"}'` — Track a competitor for comparison (the comparison picker's add). _(write)_
- `aeo brand competitor merge list` — Competitor merge groups (names merged into one brand), revision and rebuild job.
- `aeo brand competitor merge create --input-json '{"checkId":"…","memberKeys":["a","b"],"representativeKey":"a","expectedRevision":N}'` — Merge competitor names into one brand, as the rankings card. _(write)_
- `aeo brand competitor merge delete <mergeId> --expected-revision N` — Undo a competitor merge. _(write)_
- `aeo brand competitor block list` — Excluded competitor names for this domain (brand_name_blocklist) and rebuild status.
- `aeo brand competitor block create --input-json '{"displayName":"Doctors"}'` — Exclude a non-brand or unwanted competitor name from visibility rankings and future extraction. _(write)_
- `aeo brand competitor block delete <nameKey>` — Restore an excluded competitor name back into rankings. _(write)_

## brand product — Product catalog: edit, delete, or bulk import

- `aeo brand product update <productId> --input-json '{"title":"…","og_image_url":"…","price":"…"}'` — Override a product's scraped title, image or price. _(write)_
- `aeo brand product delete <productId>` — Remove a product from the catalog. _(write)_
- `aeo brand product bulk create --pdp-urls a,b` — Add up to 50 products by PDP URL at once. _(external)_

## brand social-link — Brand social profile links

- `aeo brand social-link list` — The brand's social profile links (sameAs URLs in structured data).
- `aeo brand social-link update --links https://…,https://…` — Replace the brand's social profile links. _(write)_

## brand voice — Agent language and tone

- `aeo brand voice get` — How the agent speaks to this user: language and tone.
- `aeo brand voice update --lang ko|en [--tone "…"]` — Change the agent's language and tone for this user (also re-languages existing agent rooms). _(write)_

## brand entitlement — Brand entitlements and billing scope

- `aeo brand entitlement get` — What this brand may use: engines, features, who is billed.

## brand capacity — Account brand slot capacity

- `aeo brand capacity get` — How many brands this account may add (used, limit, remaining).

## site hosted — Create/remove managed site and set languages

- `aeo site hosted create` — Create the managed site for this brand (Sites screen). _(write)_
- `aeo site hosted delete` — Remove the managed site. Its pages stop being served; confirm first. _(write)_
- `aeo site hosted locale update --locales ko,en,ja` — Set the managed site's languages. _(write)_

## site host — Managed site custom host

- `aeo site host get` — The managed site's custom host binding and its DNS/verify state.
- `aeo site host preflight --host <host>` — Check whether a host can be bound (DNS, conflicts).
- `aeo site host guide [--host <host>]` — Start here to connect the customer's own domain or subdomain to the managed site. Finds where the domain's DNS is hosted (nameservers -> Gabia, Cafe24, Whois, Cloudflare, GoDaddy, Route 53 …), the exact record to add (CNAME, or A for a root) shaped for that provider's form, the provider's click path, the rules (add only, never edit existing records; done = public DNS), and the next commands (bind -> add the record in the Desktop browser with approval -> poll `site host get`). Without --host it proposes the bound host or pages.<domain>. Read-only.
- `aeo site host guard --host <host>` — Run right after adding the record at the DNS provider: compares the zone's mail and site records (MX, TXT, apex/www/mail addresses, _dmarc) with the snapshot `site host guide` took, and lists anything besides the new record that changed. unchanged=false means stop and restore with the customer.
- `aeo site host bind --host <host> [--mode path]` — Bind a custom host to the managed site. _(write)_
- `aeo site host verify --article-path <path>` — Verify a path-mode host serves our articles at the given path.
- `aeo site host unbind` — Remove the managed site's custom host. _(write)_

## site folder — Create/rename/delete/sync managed site folders

- `aeo site folder create --input-json '{"name":"…","path":"/guides"}'` — Create a managed site folder. _(write)_
- `aeo site folder update <folderId> --input-json '{"name":"…","path":"…"}'` — Rename or move a managed site folder. _(write)_
- `aeo site folder delete <folderId>` — Delete a managed site folder. _(write)_
- `aeo site folder sync` — Sync managed site folders with the destination. _(write)_

## site primary — Primary destination

- `aeo site primary update <channelId>` — Make a destination the primary one. _(write)_

## site setting — Destination writing rules and footer

- `aeo site setting update <channelId> --input-json '{"writing_rules":"…"|"footer":{…}}'` — Save a destination's writing rules or the footer under its articles (the detail tabs `site update` does not carry). _(write)_

## site html — Destination HTML capture

- `aeo site html get <channelId> [--status-only true] [--version-id <id>]` — A destination's captured HTML (or its capture status).
- `aeo site html capture <channelId>` — Capture a destination's HTML now. _(execute)_
- `aeo site html apply <channelId> --input-json '{...}'` — Apply a captured HTML version to the destination. _(write)_

## site preview — Destination previews and thumbnails

- `aeo site preview get <channelId>` — A destination's captured preview status.
- `aeo site preview capture <channelId> [--source-url <url>]` — Capture a destination preview now. _(execute)_
- `aeo site preview thumbnail list` — Preview thumbnails of every destination.

## site click-preview — Managed site click map

- `aeo site click-preview get --path </page> [--host <host>]` — Where visitors clicked on one managed-site page (the Sites visit view's click map).

## site article — Articles served by the managed site

- `aeo site article list [--query limit=…&cursor=…&q=…&counts=1]` — What the managed site actually serves, with folder counts.

## site template — Managed site rendered example and raw template write

- `aeo site template example get` — The managed site's rendered example page (inspect view).
- `aeo site template source update --input-json '{"html":"…","expected_revision":N,"note":"…"}'` — Write the whole managed-site template (`site template update` patches parts). _(write)_

## site request — Integration requests

- `aeo site request create --input-json '{"channel_types":["…"],"other_channel":"…"}'` — Ask the Aeolo team to add an integration (the Pro+ request button). _(external)_
- `aeo site request list` — Integration requests sent to the Aeolo team and their state.

## site custom-site — Custom site verification tag, provision, verify and check

- `aeo site custom-site tag get <channelId>` — The verification meta tag to paste into a custom site's <head>.
- `aeo site custom-site check <channelId>` — Check whether a custom site serves our newest article.
- `aeo site custom-site provision <channelId> --url <articleBaseUrl>` — Issue a custom site's feed URL and channel-bound key before Verify, so the meta tag and the server-only AEOLO_KEY ship in one deploy. Mint-once: a repeat call returns the prefix with no key. _(write)_
- `aeo site custom-site verify <channelId> --url <articleBaseUrl>` — Verify a custom site's meta tag and connect it (the Sites screen Verify button). The first verify returns the channel-bound feed key once; set it as a server-only AEOLO_KEY. _(write)_

## site feed-key — Custom site feed key read and rotate

- `aeo site feed-key get <channelId>` — A verified custom site's feed key state (prefix, created) and its feed URL.
- `aeo site feed-key rotate <channelId>` — Issue a new channel-bound feed key and revoke the old one. The site stops reading the feed until AEOLO_KEY is replaced. _(write)_

## site wordpress — WordPress site info and categories

- `aeo site wordpress site get <channelId>` — A WordPress site's languages, default edition and translation linking (live probe).
- `aeo site wordpress category list <channelId>` — The WordPress site's categories, to pick a publish target.
- `aeo site wordpress category update <channelId> --input-json '{"category_id":N|null,"category_name":"…"}'` — Set or clear the WordPress category. _(write)_

## site shopify — Shopify blogs, status, detection and app setup

- `aeo site shopify locale-blog get <channelId> --language <l>` — Whether a Shopify destination is ready to publish one language (blog, template).
- `aeo site shopify locale-blog create <channelId> --language <l> --title "…"` — Create a Shopify blog for one language. _(external)_
- `aeo site shopify locale-blog update <channelId> --language <l> --blog-id <id>` — Use an existing Shopify blog for one language. _(write)_
- `aeo site shopify locale-blog template update <channelId> --language <l> --template-suffix <s>` — Set the Shopify template suffix for one language's blog. _(external)_
- `aeo site shopify blog list <channelId>` — The Shopify shop's blogs, to pick a publish target.
- `aeo site shopify status get <channelId>` — A Shopify destination's connection: connected, shop and target blog.
- `aeo site shopify detect --url <url>` — The myshopify host behind a store URL.
- `aeo site shopify access get <channelId> --shop-domain <shop>.myshopify.com` — State of a Shopify app-setup request and, once ready, the install link.
- `aeo site shopify access request <channelId> --shop-domain <shop>.myshopify.com` — Ask the Aeolo team to set up the store-specific Shopify app (the connect modal's request step). _(external)_

## site cafe24 — Cafe24 boards, language routes and store SEO

- `aeo site cafe24 shop list <channelId>` — The Cafe24 mall's shops (languages) for routing and SEO.
- `aeo site cafe24 board list <channelId> [--shop-no 1]` — The Cafe24 shop's boards, to pick a publish target.
- `aeo site cafe24 board update <channelId> --input-json '{"board_no":N,"board_name":"…"}'` — Set the Cafe24 board, updating the default shop's language routes too. _(write)_
- `aeo site cafe24 route update <channelId> --input-json '{"routes":[{"locale":"ko","language_code":"ko","shop_no":1,"board_no":N,"domain":"…"}],"link_sitemap":true}'` — Route each language to a Cafe24 shop board. _(external)_
- `aeo site cafe24 seo get <channelId>` — The Cafe24 store's SEO settings (title, meta, robots, llms.txt, sitemap).
- `aeo site cafe24 seo update <channelId> --input-json '{"shop_no":1,"settings":{…}}'` — Save the Cafe24 store's SEO settings (live store). _(external)_
- `aeo site cafe24 seo restore <channelId> --shop-no N` — Restore the Cafe24 store's original SEO settings from the saved backup. _(external)_
- `aeo site cafe24 seo sitemap link <channelId>` — Add our sitemap line to each Cafe24 shop's robots.txt. _(external)_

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

## seo trend — Macro indexing trend and de-indexing health

- `aeo seo trend get [--channel-id <id>] [--days <days>]` — Macro indexing trend (daily channel snapshots) and de-indexing health evaluation.

## seo status — Search Console connection and sitemap scope status

- `aeo seo status get [--query channelId=…&statuses=0]` — The Indexing screen's scope status: connection, sitemap linked in robots, on-read sitemap reconcile.

## seo audit — Past site-audit runs list

- `aeo seo audit list [--limit 10] [--channel-id <id>]` — Past site-audit runs, optionally for one site (the audit tab's history).

## page revision — Page revisions and restore

- `aeo page revision list <pageId> [--channel-id <id>]` — A page's stored revisions.
- `aeo page revision restore <pageId> <revision> [--channel-id <id>] --input-json '{"expectedRevision":N}'` — Restore a page to a stored revision. _(write)_

## page unpublish — Unpublish a page from its destination

- `aeo page unpublish <pageId> --channel-id <id>` — Take a published page off its destination and reset it to approved (managed sites only; the live URL starts returning the origin's response). _(external)_

## page published — Non-article published pages list

- `aeo page published list` — Non-article pages Aeolo published (traffic attribution list).

## page customer-review — Customer confirmation of pages Aeolo approved and published on their behalf

- `aeo page customer-review set <pageId> [--channel-id <id>] --reviewed true|false` — Mark or unmark the customer's confirmation on a published page Aeolo approved on their behalf. _(write)_

## agent share — Shared conversation links

- `aeo agent share list [--thread-id <id>]` — List public share links created for agent conversations in this domain (with share URLs and PDF download links).
- `aeo agent share create <threadId> [--title <text>] [--locale ko|en] [--expires-days 7|30|90] [--include-discover true|false]` — Publish a conversation (and attached Discover research evidence) as a frozen public HTML link with on-demand PDF download. Confirm before sharing. _(external)_
- `aeo agent share delete <shareId>` — Revoke a shared conversation link immediately so future visits return 404. _(write)_

## agent card — Agent context card

- `aeo agent card get` — The agent context card: this week's published and awaiting-approval counts, connected sources and their health, and the inbox.

## prompt deleted — Deleted and untracked prompts

- `aeo prompt deleted list [--q text] [--offset N]` — Deleted and untracked prompts (the restore list).

## prompt restore — Restore a prompt

- `aeo prompt restore <promptId>` — Restore a deleted or untracked prompt. _(write)_

## prompt research — Prompt research context

- `aeo prompt research get <promptId>` — A prompt's topic and market context for its region and language.

## prompt coverage — Tracked-prompt quota

- `aeo prompt coverage get` — Tracked-prompt quota (used/limit) and which prompts count toward measurement.

## prompt experiment — Prompt experiments

- `aeo prompt experiment list [<jobId>] [--prompt-id <id>]` — Prompt experiment runs and their results (when experiments are on for this brand).

## prompt candidate — Candidate prompts and tracked quota management

- `aeo prompt candidate list` — Candidate prompts: not measured weekly, no tracked-prompt slot, runnable individually. Includes the tracked quota. Same data and rules as the dashboard screen.
- `aeo prompt candidate create --input-json <json>` — Add candidate prompts: {"prompts":[{"prompt":"...","language?":"ko","regions?":["KR"]}]}. Existing text comes back in `skipped`. Write each as a sentence a person would type, one concern per prompt. _(write)_
- `aeo prompt candidate promote --input-json <json>` — Move candidates into the weekly measured set: {"ids":["<promptId>"]}. Fails whole with TRACKED_PROMPT_LIMIT when the plan limit would be exceeded. Show the count and confirm first. _(write)_
- `aeo prompt candidate demote --input-json <json>` — Archive measured prompts back to candidates instead of deleting them: {"ids":["<promptId>"]}. They leave the weekly run and free their slot; past results stay; `prompt candidate promote` brings them back. _(write)_

## prompt batch — Delete several prompts at once

- `aeo prompt batch delete --ids a,b,c` — Delete several prompts at once. _(write)_

## visibility source — Cited sources with filters

- `aeo visibility source list [--check-id <id>] [--engines chatgpt,gemini] [--locales KR,US] [--langs ko,en]` — Cited sources with the Sources lens filters (engine, market, language) for any check.

## visibility competitor — Comparison picker brands

- `aeo visibility competitor list --check-id <id>` — The brands a check can be compared against (the comparison picker); their ids feed `visibility matrix get --competitor-ids`.

## visibility matrix — Head-to-head matrices

- `aeo visibility matrix get <checkId> --competitor-ids a,b [--compare-to <checkId>] [--engines …] [--locales …] [--langs …]` — Head-to-head engine/market/topic matrices for chosen competitors on any check, with run-over-run deltas against --compare-to.

## visibility quote — Credit quote before visibility check

- `aeo visibility quote get [--engines chatgpt,gemini]` — The free credit quote before a visibility check: prompts, engines, credits.

## visibility active-job — Running visibility check status

- `aeo visibility active-job get` — The running visibility check, if any: phase, progress, estimate.

## visibility export — Export raw AI answers CSV

- `aeo visibility export --check-ids a,b` — The raw AI answers of checks as the CSV the screen downloads.

## visibility change — Comparable change between two checks

- `aeo visibility change get <checkId> [--query compareTo=…&brands=a,b&engines=…&locales=…&langs=…]` — Comparable change between two checks with the screen's brand/engine/market/language filters. Any other screen parameter goes in --query 'a=1&b=2'.

## visibility dashboard — AI search dashboard payload

- `aeo visibility dashboard get [--query view=summary|prompts|report&month=YYYY-MM&timeZone=…]` — The AI search dashboard payload in any of its views and periods. Any other screen parameter goes in --query 'a=1&b=2'.

## visibility experiment — Prompt experiment or targeted visibility check

- `aeo visibility experiment run --input-json '{"promptIds":[…],"engines":[…],"mode":"experiment","requestId":"uuid","repeat":N}'` — Run a prompt experiment or targeted check with every option the screen sends. Credit-metered. _(execute)_

## traffic home — Home traffic card

- `aeo traffic home get [--growth true]` — The Home traffic card: AI-referral sessions and, with --growth, the growth comparison the card shows.

## traffic ai-impression — Collect or disconnect Google AI impressions

- `aeo traffic ai-impression check` — Ask for Google AI impressions to be collected now (the report is `traffic ai-overview get`). _(execute)_
- `aeo traffic ai-impression disconnect` — Stop collecting Google AI impressions. _(write)_

## traffic ga-event — GA4 event catalog and single-event report

- `aeo traffic ga-event list --query propertyId=…&startDate=…&endDate=…[&siteHost=…]` — The GA4 event catalog (every event name and count) the event picker shows.
- `aeo traffic ga-event get --query propertyId=…&startDate=…&endDate=…&eventName=…&scope=all|aeolo_campaign|article_context` — One GA4 event's report with the screen's scope.

## traffic conversion-event — GA4 conversion events setting

- `aeo traffic conversion-event list --query propertyId=…` — Which GA4 events count as conversions on the traffic flow. Empty = the property's own key events.
- `aeo traffic conversion-event update --input-json '{"propertyId":"123","eventNames":["consult_submit"]}'` — Replace the conversion events for one GA4 property (up to 10; [] = back to GA4 key events). Read `traffic ga-event list` for valid names first. _(write)_

## traffic follow-up-event — GA4 follow-up events setting

- `aeo traffic follow-up-event list --query propertyId=…` — Which GA4 events the traffic flow shows after each landing page. Empty = scroll and user_engagement.
- `aeo traffic follow-up-event update --input-json '{"propertyId":"123","eventNames":["form_submit","scroll"]}'` — Replace the follow-up column events for one GA4 property (up to 10; [] = scroll and user_engagement). _(write)_

## traffic ga-overview — Live GA4 overview

- `aeo traffic ga-overview get --query propertyId=…&startDate=…&endDate=…` — Live GA4 overview: totals, sources, top landing pages, over time.

## traffic report — Full traffic report (GA4 + GSC)

- `aeo traffic report get --query startDate=YYYY-MM-DD&endDate=YYYY-MM-DD[&view=ai-growth]` — The full traffic report the Traffic screen builds (GA4 + Search Console).

## traffic page-ga — GA4 stats for one page URL

- `aeo traffic page-ga get --query propertyId=…&pageUrl=…&startDate=…&endDate=…` — GA4 stats for any page URL and dates.

## traffic page-gsc — GSC stats for one page URL

- `aeo traffic page-gsc get --query siteUrl=…&pageUrl=…&startDate=…&endDate=…` — Search Console stats for any page URL and dates.

## traffic history — Managed site traffic history

- `aeo traffic history list [--query days=30&sourceId=…]` — Managed-site traffic history for a source.

## image link — Link a gallery image to an article

- `aeo image link --input-json '{"outputId":"…","targetType":"blog_article","targetId":"…","role":"selected_thumbnail"}'` — Link a gallery image to an article in a role (thumbnail candidate, selected, related). _(write)_

## Not reachable on purpose

- Settings › Developer API tokens (list/create/revoke): Credential minting stays with the person: an agent that can mint tokens can hand out standing access.
- Settings › Account delete, Settings › Domains delete: Irreversible account/brand deletion stays a person's click.
- Settings › Billing checkout, customer portal, store billing sync: Purchases and payment-method changes are never made by the agent.
- Settings › Account dashboard language: Client-only preference of the viewer's browser.
- Article professional legal approval (legal-publication-review approvals): Approval by a qualified reviewer must be that person's own act; `content approve` states it does not grant it.
- Onboarding › 30-question review and confirm (topics/onboarding-questions draft, revise, confirm): A person reviews the 30 questions on screen, and confirming spends the brand's one free first visibility check, which cannot be retried. The CLI runs the `content topic` / `prompt` path instead (docs/decisions/onboarding-questions-stay-on-web.md).
- Gallery file upload: Needs the file bytes from the viewer's device; the agent pins an image by URL with `image thumbnail update` instead.
- Leads (/leads): Agency sales-lead prospecting workspace is a separate agency workflow and intentionally excluded from the standard aeo CLI surface.
