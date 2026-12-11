# Pages — product detail pages and DOM review

Pages are a separate HTML workspace, not article content. Use `aeo page` for PDPs, product comparisons, ingredients and routines. Do not import PDP HTML as an article or use `site template update` to modify a page: the latter changes captured site chrome.

Access follows the **domain owner's active Custom plan** and domain membership. Your personal plan is irrelevant. Members can read and comment. Owners/editors can create, edit, translate, change review state, publish a reviewed revision, ask the comment agent and accept its proposal. Viewers can reply and resolve/reopen/delete their own threads. Staff retain support access. Private edits do not publish or request indexing.

## Scope and data

Start with `aeo page access get --domain <domainId>` and `aeo page channel list --domain <domainId>`. Use returned channel UUID as `--channel-id`. Every page operation uses that domain/channel pair; every language edition has a separate page ID and revision.

CLI accepts `--input-file request.json` (recommended for HTML/quotes/newlines) or `--input-json '<JSON>'`. In chat/agent tool calls, send the structured `pageInput` parameter on `page create|update|preview|edit` and `page build analyze|generate` instead of raw `--input-json` (over MCP, use `aeo_page_list` to read or `aeo_agent_ask` for page mutations); never put a local filename in an MCP/chat request. Responses are JSON with a `data` envelope. Errors start with an explicit code. Stale revision/version is a conflict: re-read and reassess rather than overwriting.

## Read and edit

- `page list [--trash true]`, `page get <pageId>`
- `page element list <pageId>` returns exact DOM selections with domainId/channelId/pageId/locale/revision/start/startEnd/closeStart/end. Pick one returned element; never fabricate offsets.
- `page inspect <pageId> --revision N` returns the inert preview HTML.
- `page create --input-file page.json`: PageDraftInput plus an idempotency UUID `id`.
- `page update <pageId> --input-file page.json`: full PageDraftInput plus `expectedRevision` from get. Preserve the existing representation and locale.
- `page preview --input-file page.json`: renders PageDraftInput without saving.
- `page edit <pageId> --input-file edit.json`: `{ "selection": <one element list result>, "patches": [{"find":"exact old HTML/text","replace":"new HTML/text"}] }`. Only the selected DOM can change; header/footer/navigation remain protected. Read the stored HTML first. A successful edit consumes the selection and advances revision; reselect for further changes.

PageDraftInput fields: `channelId`, `title`, `slug` (no extension), `kind` (`product|comparison|routine|ingredient|collection`), `destination` (from sites), `locale`, `sourceUrls`, `bodyHtml`. A designed page uses `designPreview: {version:1,path:"/products/product-name",html:"<!doctype html>…"}` and empty bodyHtml. Preserve product identity across translations: language is not a different regional SKU. `productPage` is a separate structured representation; do not combine it with designPreview. See `page get` for the actual document.

## Languages and review

- `page edition create <sourcePageId>` with `{ "expectedRevision": N, "locale": "ko" }` creates an empty edition. English is the source language.
- `page build translate <targetPageId>` with `{ "expectedRevision": N }` starts its translation. Poll `page build edition get <targetPageId>` or `page build get <jobId>`. For a failed job, an explicit retry passes its `retryOf` ID.
- `page review <pageId>` with `{ "expectedRevision": N, "state": "draft|in_review|reviewed", "sourceFingerprint": "…" }`. Non-English review requires the current English fingerprint. Review does not publish.
- `page trash <pageId>` / `page restore <pageId>` with `{ "expectedRevision": N }` are recoverable; no permanent deletion command.

## Publication

WordPress, Shopify and managed proxy destinations use the same publication service as the dashboard. Read `page channel list` for the destination's connection and publishing capability. Creating, editing and reviewing a page remain private operations.

1. Read `page get <pageId>` and inspect the exact page revision. Finish review with `page review <pageId>` and `{ "expectedRevision": N, "state": "reviewed" }` (include the current English `sourceFingerprint` for non-English editions).
2. Read the page again after review, since review advances the revision. Check `page publication get <pageId>` for existing publication state, published revision, URL and failures.
3. When the user requests publication, run `page publish <pageId> --input-json '{"expectedRevision":N}' --domain <domainId> --channel-id <channelId>` using the current reviewed revision. CLI also accepts `--input-file publish.json` containing the same body. The server enforces editor access, channel readiness, review state and the revision check.
4. Re-read `page publication get <pageId>` and verify the returned public URL. A saved or reviewed page does not prove publication; publication does not prove indexing or AI citation.

On a revision conflict, read the current page and review the changes before another publish attempt. On a timeout, inspect publication state before retrying so an unknown transport result does not become a duplicate operation. A failure retains its error and may retain an earlier published version; report those states separately. Do not use `page trash` as an unpublish command.

## Share a preview

- `page share <pageId> --channel-id <channelId>` creates or returns a read-only `preview_url` for the current page revision; anyone with the link can view it without login. Editors only. Does not publish.
- `page unshare <pageId> --channel-id <channelId>` revokes the link. `page trash` also revokes it.

## DOM comments

All commands require `--page-id <pageId>` and `--channel-id <channelId>`.

- `page comment list`
- `page comment create` with `{ "selection": <one element list result>, "body": "Requested change" }`
- `page comment update --thread-id <id>` with `{ "version": N, "action": "reply", "body": "…" }`; also `resolve`, `reopen`, `delete` or `reanchor` (the latter takes a fresh `selection` and needs editor rights).
- Fixed a comment by editing the page (`page edit`/`update`)? Reply with `{ "version": N, "action": "reply", "body": "What changed", "fixed": {} }` (editors only). The reply records where the element was before and where it is in the current revision, and the dashboard shows a “Before and after” button that opens both revisions side by side at that element. When the edit rewrote the element's text, pass the element as it stands now: `"fixed": { "selection": <one current element list result> }`; without it the after side opens at the top. Re-read the page and thread first: the selection must be from the current revision.
- `page comment agent --thread-id <id>` with `{ "version": N }` generates a stored proposal. It may take up to two minutes. A transport error does not prove failure: list the thread and inspect `work.state` before retrying. Working/failed and proposalRevision are durable; expired work is retryable.
- `page comment apply --thread-id <id>` with `{ "version": N }` accepts the stored proposal, checks page and thread revision atomically and resolves the thread. Do this only after the user asks to apply the proposed change. Orphaned or stale proposals require a fresh selection/proposal.

## Generate from product evidence

- `page research list|get <jobId>|run --product-id <productId>`. Start input: `{ "id": "<UUID>", "locale": "en" }`.
- `page build list|get <jobId>`
- `page build analyze` input: `{ "id": "<UUID>", "sourceUrl": "https://…", "locale": "en", "targetQuestion": "…", "productId": "…", "researchJobId": "…" }` (last three optional).
- `page build generate <analysisJobId>` input: `{ "id": "<UUID>", "questionId": "<returned question ID>" }`.
- `page build apply <generationJobId>` saves the completed result as a private draft.

Generation/research/translation invoke server AI work: use only when requested. Do not repeat a pending job. Reuse the same creation UUID for transport retries, poll the existing job, and inspect its evidence/claims before requesting review. Neither completion nor reviewed status proves publication, indexing or AI citation.
