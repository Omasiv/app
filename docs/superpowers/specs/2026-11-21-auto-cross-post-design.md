# Auto cross-post and manual cross-post

Status: approved by the user in conversation (2026-11-21). Builds on ADR 0054 (fediverse), ADR 0055 (Bluesky, Open web tab).

## Intent

A checkbox per destination in the Publish dialog grows with every new cross-post target, and "nothing is posted unasked" means a user who always posts must tick the same boxes forever. Instead a collection can post **automatically** to a destination, the Publish review shows where an entry will go, posting later or again lives in one place on the entry, and a single entry can be **skipped persistently**.

## Goals

- Per collection and destination: **Off**, **Ask** (today's `explicit`) or **Auto**.
- Publish review shows one line, "Also goes to Bluesky and the fediverse · Change", for Auto destinations only. Change opens a popover with a switch per destination; the list can grow without growing the dialog.
- The entry menu has one **Cross-post…** item: every destination with its state (not posted, posted, failed, signed out) and a Post / Retry button each. This is the only place for Ask destinations.
- **Persistent skip**: `crosspost: {bluesky: false}` in the entry's frontmatter, under a fixed app-owned key. An entry with a skip is never auto-posted to that destination, now or on any later publish. Setting it back removes the entry from the map.

## Non-goals

- No "post everything with no way out": Auto is per collection, opt-in, and always shown in the review.
- No scheduling, no retry queue, no editing a posted post.
- No change to the settings files' per-collection shape beyond the `auto` value.

## Anti-goals

- A skip that quietly expires; a second publish that posts again (the link in the entry stops it); an auto-post failure that fails or blocks the publish.

## Approaches considered

1. **Checkbox per destination in the Publish dialog** (the current design). Simple, but grows with targets and repeats the same choice every publish.
2. **Auto mode + review line + one manual dialog (chosen).** Scales with targets; skip is the only per-entry choice.
3. **Skip only for this publish.** Nothing is stored, but the next edit and republish would post the entry. Rejected: a skip must last.

## Design

**Core.** `post` accepts `off | explicit | auto` in `.pressroom/bluesky.yml` and `fediverse.yml`. The skip key is the constant `crosspost` (not configurable), and no service key may equal it. `GetEntryCrosspost(siteID, ref)` returns the destinations that apply to the entry: id, name, mode, state (`off | ready | posted | signedout`), whether it is skipped, whether it will auto-post on the next publish, and the post's link. After a successful publish the core posts to every Auto destination that is not skipped and not already posted, using the collection's template and settings (Bluesky link card, fediverse visibility), and returns the outcomes (`posted | failed | signedout`) on the publish result. An auto-post failure never fails the publish; the entry shows "Not posted yet" and Cross-post… retries it. Posting uses the existing per-destination calls, so the idempotency and link-write-back rules of ADR 0054 and 0055 are unchanged.

**UI.** Open web: the collection list's mode select gains Auto. Publish review: the "Also goes to" line and popover replace the fediverse checkbox. Entry menu: Cross-post… replaces "Post to Bluesky…". The skip is edited as the hidden `crosspost` field of the entry (saved with the draft and published with it), never shown in the form.

## Left to the builder

Exact copy; how the dialog reuses `BlueskyDialog` and the fediverse dialog for editing a post's text before sending; bulk publish (`PublishMany`) simply uses the same core path.
