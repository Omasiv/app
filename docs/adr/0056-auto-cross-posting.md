# 0056: Cross-posting is automatic per collection, with one manual place and a lasting skip

- Status: accepted (2026-11-21); built.
- Design: `docs/superpowers/specs/2026-11-21-auto-cross-post-design.md`. Builds on ADR 0054 (fediverse) and ADR 0055 (Bluesky, Open web tab). Supersedes the "Also post to the fediverse" checkbox of ADR 0054.

## Context

The Publish dialog had a checkbox for the fediverse, and one for Bluesky was next. Every new destination would add another checkbox, and a person who always posts would tick the same boxes on every publish. Posting later, or again after a failure, was a menu item per destination. And there was no way to keep one entry out of an automatic post.

## Decision

**Three modes per collection and destination.** `post: off | explicit | auto` in `.pressroom/bluesky.yml` and `.pressroom/fediverse.yml`. `explicit` is the old behaviour (posted by hand, labelled "Ask on each publish" in Settings > Open web); `auto` posts on publish. A collection that posts needs its address pattern, as before.

**After the push, outside the site lock.** `Publish` (and a queued publish replayed by a sync) calls `publishAndCross`: `publishNow`, then for each destination set to `auto` that the entry has not skipped and is not already posted to, the existing preview and post calls with the collection's template, link card and visibility. Each result is a `CrossOutcome` (`posted | failed | signedout`) on `PublishResult.Crosspost`. **A failed or refused post never fails the publish**; the entry stays "ready" and Cross-post… retries it. Because the post goes through the same calls as a manual one, the link in the entry (and the pending file for the fediverse) still stops a second post.

**A lasting skip.** `crosspost: {bluesky: false}` in the entry's frontmatter, under a fixed key (`schema.CrosspostKey`; not configurable, and no service key may equal it). It is part of the entry, saved with the draft and published with it, so a later publish still honours it; turning the switch back on removes the key. The form never shows it.

**`GetEntryCrosspost(siteID, ref)`** lists the destinations that apply to an entry: mode, state (`off | ready | posted | signedout`), whether it is skipped, whether the next publish posts it, and the post's address. No network call. A fediverse account whose token was refused reads `signedout` (the identity's flag).

**UI.** Publish review: one line, "Also goes to Bluesky and the fediverse" for the automatic destinations that are not skipped (or "Not cross-posting this entry"), with a Change button that opens a switch per destination; switching one writes or clears the skip by saving the draft and re-pointing the review at the new revision. After the publish the review shows each outcome. Entry menu: **Cross-post…** (when something is ready or signed out) lists every destination with its state and a "Post to …" button that opens that destination's own text dialog; it replaces "Post to Bluesky…" and the checkbox. Settings > Open web: the mode select gains "Auto (posts on publish)".

## Decided while building

- **The Change list is an inline group in the review, not a popover**: a portal inside a dialog adds focus and layering problems for nothing a short list needs.
- **The skip is read from the published entry on the core side**: the review shows the draft's skip, the publish pushes it, and the core reads the entry after the push, so the skip and the post decision always come from the same file.
- **`signedout` is also an outcome** for an automatic destination whose account is not on this device, so the review can say where to sign in.
- A skip set from the review makes the entry a draft if it was not one; it is published with the entry.
- **Publishing a deletion posts nothing** (the entry is no longer a file on the publish branch), and **a duplicate drops the original's Bluesky and fediverse links** as it already dropped the atproto one, so a copy is its own entry that posts on its own. A moved entry keeps its links, so it is not posted again.
- **`SaveDirect` does not cross-post.** It edits an already published entry without a draft; posting from there is Cross-post…, as for any published entry.

## Consequences

- API: `GetEntryCrosspost`, `PublishResult.Crosspost`; `post: auto` accepted; bindings, bridge, adapter and fake bridge updated.
- A Bluesky post's record key is saved on this device (in `fediverse-pending.json`, under a `bluesky` prefix) before the post is made and dropped once the entry has the link. If the commit that saves the link fails, a retry reuses the key and `putRecord` replaces the post, so it is not posted twice (as the fediverse's idempotency key already did). An entry whose Standard.site document is published by the same account keeps using the document's key.
- Posting is still not undoable from the app (ADR 0054): "Auto" asks for a deliberate choice per collection and is always shown in the review.
- Not done: a Standard.site document line in the review, other atproto apps, scheduling.
