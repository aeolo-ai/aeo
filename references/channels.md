# Channel Management

Connect, update, and disconnect the destinations Aeolo publishes to (or pulls a
feed from). All channel commands are scoped to the active domain.

## /aeo channel list (or /aeo domain channels)

Show all channels connected to the current domain. Returns a markdown table with
label, platform, URL, and channel ID. The primary channel is marked with a star.

```bash
aeo channel list
aeo domain channels   # alias
```

## /aeo channel add

Add a new channel to the current domain. Type is auto-detected from the URL if
`--type` is omitted.

```bash
aeo channel add --url https://blog.mybrand.com --type wordpress --label "Brand Blog"
```

Publish destinations: `wordpress`, `shopify`, `cafe24`, `pangolingo`, `custom`. `website` adds the brand's site as a crawlable reference (not a publish destination). `managed` sites are created by Aeolo, not here. Social types (`threads`, `linkedin`, `reddit`, `instagram`, `x`) receive nothing; the article lane to them is retired.

**`--type custom` — connect the customer's own site as a Content Feed pull-channel.**
Use this when they publish on a site we don't push to (their own blog, a static or
hand-built site). It provisions the feed in one step:

```bash
aeo channel add --type custom --url https://yourdomain.com/blog
```

- mints a read-scoped API key (returned once) to pull the feed,
- returns the authed feed URL with `?base=` so canonical points at their domain,
- returns an ownership verify `<meta>` tag to paste into their site `<head>`.

Then wire the feed **server-side** per the guide it links (render `content_html`, inline
`_geo.schema_jsonld`, set the page canonical to `_geo.canonical`). A client-only
widget defeats GEO. See also `aeo content feed` for the raw feed URLs + JSON Feed contract.

## /aeo channel update

Update an existing channel's URL, type, or label, and `--publish-target <id>`
(shopify blog / wordpress category / cafe24 board, picked by the channel's
platform). `--auto-publish` is retired and errors: whether runs publish without
review is set per schedule (`aeo automation schedule set --track content
--autonomy auto|draft`).

```bash
aeo channel update <channel-id> --label "New Label"
```

## /aeo channel indexing

Toggle IndexNow auto-indexing for a channel. Add `--backfill` to submit existing
published articles.

```bash
aeo channel indexing <channel-id> --enabled true --backfill
```

## /aeo channel delete

Delete (archive) a channel. Auto-publish, indexing, schedules and pending jobs
stop; articles and their URLs stay. The last live channel of a kind cannot be
deleted (`LAST_CHANNEL`), and a channel with publishing still running is refused
until it finishes (`CHANNEL_WORK_IN_PROGRESS`). Deleting the primary channel
promotes another one.

```bash
aeo channel delete <channel-id>
```

**Deleting the managed-site channel (`type: managed`, `*.aeolo.site` or the
customer's CNAME host) also takes the site down**: the address stops loading
and any bound customer host is released. Tell the user this and get explicit
confirmation before running it. The site goes down first, then the channel is
archived; if running work blocks the archive, the site stays down and the
channel remains, so run the delete again once the work finishes. To stop
serving the site but keep the channel, use `aeo site remove` instead.

## /aeo channel connect

Legacy: social OAuth only (threads, linkedin, reddit). Social channels receive
no articles, so this is not part of setting up a publish destination. Generates
an OAuth URL and opens the browser.

```bash
aeo channel connect <channel-id>
```

The browser opens the platform's OAuth page. On success, it redirects to the dashboard.

## /aeo channel disconnect

Remove the OAuth integration from a channel without deleting the channel row.

```bash
aeo channel disconnect <channel-id>
```

## /aeo channel voice

Read the selected channel-voice / reference-style evidence for the channel
(`--provider`, `--url`) — the same data as `reference style`. See
[tov-extract.md](tov-extract.md).

## /aeo site template — the managed site's page

The managed site (`{sub}.aeolo.site`, or the customer's bound host) renders every
article inside a **captured copy of the customer's own store page**: header, nav,
footer, fonts, with the page's content region emptied to `<!--aeolo:content-->`
and its page-describing head tags replaced by `<!--aeolo:head-->`. The capture
makes exactly one judgement — which box is the content — and can get it wrong:
longweekendhaus.com's footer grid was picked, so every article rendered on the
footer's dark gradient. These commands let you see where the slot sits, move it,
and step back. The dashboard's **Code** view (Sites, `/channels`)
is the same page with the same history.

```bash
aeo site template show                              # slot + head mark positions, live revision, chrome warning
aeo site template read --around content             # numbered lines around the article slot
aeo site template read --find "lwkd-b2c-footer__grid" --before 5 --after 5
aeo site template read --from 1200 --after 40
aeo site template revisions                         # history: capture / editor / agent / rollback
aeo site template rollback 1                        # an earlier page back, as a NEW revision
aeo site template recapture                         # capture the store again (~20s); old revisions stay
```

**Edit = exact-match patches, never a full page.** Each `find` must be quoted
verbatim from `site template read` and match exactly once; a zero match is an
anchor you did not read, a double match is an edit landing somewhere you did not
look, and both are refused. From the shell, `--patch` repeats and uses the same
`FIND>>>REPLACE` form as `content update`:

```bash
aeo site template edit \
  --patch '<div class="grid"><!--aeolo:content--></div>>>><div class="grid"></div>' \
  --patch '<main id="content">>>><main id="content"><!--aeolo:content-->' \
  --note "move the article slot out of the footer"
```

In dashboard chat and MCP the command string cannot carry HTML (its quotes are
stripped by the tokenizer) — pass the patches in the structured `templateUpdate`
field: `{ patches: [{ find, replace }], note }` with `command: "site template edit"`.

**Ops = an element by its offsets, never quoted.** When the user picks an element
in the dashboard's site preview, the turn carries its `revision` and `start`/`end`
offsets into the page. Send those numbers back as `templateUpdate.ops`:
`{ ops: [{ type: "remove" | "replace", revision, start, end, html? }] }` — a `replace`
carries the element's new outer markup in `html`. This is how a 50 KB run of
sections is deleted without reproducing a byte of it in a `find`. Ops run before
patches, on the revision they name; a different live revision is refused with the
reason (ask the user to pick again — do not guess offsets), and so is a range that
is not exactly one element or one that holds an `aeolo:` mark.

**It is a live-site write.** `edit`, `rollback` and `recapture` republish the page
the public and the crawlers are reading, so show the user the exact patch (or the
revision you will restore) and wait for approval before `confirmed: true`. Every
write leaves a revision; `rollback <n>` puts revision n back as a new revision, so
undoing an undo is another row and nothing is ever lost. A save over a revision you
did not read is refused (`REVISION_CONFLICT`) — read again, then patch again.

Long lines: a captured page often has a 100KB stylesheet on one line. `read` cuts
such lines with `…(+N chars)`; use `--find "<text>"` to get the exact characters
around a spot on one, and quote your anchor from that excerpt.

Both marks must survive an edit exactly once each, and the page must carry no
script, frame, inline handler, `<base>` or `http-equiv` — the same gate the edge
runs before storing. A page that fails it is refused with the reason.


> **CUD Rule applies** to `channel add`, `channel update`, `channel delete`,
> `channel connect`, `channel disconnect`, and `channel indexing`. Show what you are about to change and ask "Proceed?" before calling.


## /aeo site folders list — writing destinations

`aeo site folders list` lists the managed proxy site's folder names, paths, IDs and default. Create or rename folders in site management. Use `--folder /ingredients` or `--folder-id <id>` on `content generate` and `content import`, alongside `--target-channel <managed-channel-id>`. Omission uses the default folder. Folder selection is unavailable for WordPress, Shopify, and other CMS. Invalid/deleted selections fail with available paths; never retry by silently dropping the user's folder choice.
