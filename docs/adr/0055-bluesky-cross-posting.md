# 0055: Bluesky cross-posting is its own setting, independent of Standard.site

- Status: accepted (2026-11-21); core, bridge, entry screen and the Open web tab done (design: `OW_*` boards in the design canvas). The "Also post to Bluesky" checkbox in the Publish dialog is not built yet.
- Builds on ADR 0016 (atproto) and ADR 0054 (fediverse). Settings layout: ADR 0053.

## Context

ADR 0016 let a user post an entry to Bluesky, but only through the Standard.site configuration: the account, address and collections came from `.pressroom/atproto.yml`, the post could only be made once the entry had a Standard.site document, and its link was stored inside the atproto key. So Bluesky had no setting of its own, could not be used without Standard.site, and sat in the same section as publishing documents. Publishing an entry as a document and announcing it on a social network are different things; the fediverse (ADR 0054) already treats the second as its own.

## Decision

**`.pressroom/bluesky.yml`**, committed like `fediverse.yml`: `did`, `url` (the deployed site, https), `key` (frontmatter key, default `bluesky`), and per collection `post: explicit | off` (default `off`), `url` (path pattern), `template` (`{title} {url} {summary} {tags}`, default `{title} {url}`) and `linkCard`. Nothing is posted unasked; there is no "post everything".

**Posting needs only these settings.** `PostToBluesky` no longer reads Standard.site and no longer requires a document. The entry's link is `{uri, cid}` under the Bluesky key, never nested in the atproto key. `GetEntryBluesky` reports `off | ready | posted | signedout` with no network call (`signedout` = this device has no account for the DID).

**When the same account also publishes the entry as a Standard.site document**, the post reuses the document's record key (a retry replaces instead of posting twice) and the post is added to the document record as `bskyPostRef`. A different account, or no document, gets a fresh TID and the record is left alone.

**Text.** A short entry is still suggested whole (ADR 0016). Otherwise the collection's template builds it, counted by characters with a link counted at its real length: Bluesky counts links in full, unlike Mastodon, and characters are never fewer than graphemes, so a text that fits here fits there. The template does not have to contain `{url}`.

**Account and keys.** The account is an atproto account from Settings > Services. Bluesky's key may not equal atproto's or the fediverse's, and neither may take it. A site that cross-posts as an account keeps it on the device (`SiteSummary.blueskyDid`, `ErrAtprotoInUse`).

No migration: there is no user data yet, so the old nested `bluesky` link and `EntryAtproto.bluesky` are gone.

## Consequences

- API: `GetBlueskySettings`, `SaveBlueskySettings`, `DisableBluesky`, `GetEntryBluesky`; `EntryAtproto.Bluesky` removed; bindings, bridge, adapter and fake bridge updated.
- The entry screen reads Bluesky state from `getEntryBluesky` and hides its key.
- Known gap: without a document there is no shared record key, so if the commit that saves the link fails after the post is made, the error names the post and a retry would post again. Fediverse posting solves this with a pending file; Bluesky can adopt the same later.
- **The Open web tab** replaces Settings > Publishing. Two sections of folding rows: Publish (Standard.site documents, the link to the publication) and Cross-post (Bluesky, the fediverse, and a disabled "Add a destination" for other atproto apps later). The design shows one post text, one visibility and one link-card setting per destination, while the settings files keep them per collection, so the tab applies the destination's value to every collection on save. The post preview uses the site's latest entry, counted as the service counts it (Bluesky by graphemes with links in full, Mastodon with links as 23). "Sign in again" on a signed-out row opens Settings > Services. Closing or switching an open row with unsaved edits asks first.
- Still to do: the "Also post to Bluesky" checkbox in the Publish dialog.
