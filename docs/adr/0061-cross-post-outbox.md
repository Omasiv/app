# 0061: Cross-post Outbox, bulk send and catch-up

- Status: accepted (2026-11-22); built (phase 2 of ADR 0060).
- Builds on ADR 0060.
- Spec: `docs/superpowers/specs/2026-11-22-crosspost-outbox-design.md`.

## Context

Posting to a service by hand works for one entry. A backlog (a site with a hundred old posts and a new Mastodon account) needs a queue that goes slowly, survives a quit, and never posts the same entry twice.

## Decision

**A durable queue.** `core/api/outbox.go`: jobs live in `<dataDir>/outbox/<siteID>.json`, written atomically after every change. A job is one entry, one destination, with a state: waiting, sending, posted, failed, signedout, ratelimited, stopped, leftout. One scheduler goroutine per site sends the next due job.

**Pace.** One post per destination every `Options.OutboxPace` (30 seconds by default). Destinations run in parallel; a slow one does not hold another up.

**Never twice.** Before each send the scheduler reads the entry again. If it is posted, skipped, has unpublished changes, or is gone, the job becomes `leftout` and nothing is sent. A job found `sending` at launch becomes `failed` with "not known whether this was sent"; it is never retried by itself. Only a published entry can be queued; sending works only while the app is open and resumes on launch.

**Rate limits and offline.** A failure that reads like a rate limit (`429`, "rate limit", "too many requests"; the clients have no typed error) pauses only that destination for `OutboxRateWait` (5 minutes) and the job waits again. A network failure puts the job back to waiting. Stop finishes the post in flight, marks the rest `stopped`; Resume continues.

**Review before sending.** `PlanCrosspost` and `PlanCatchUp` list the posts a send would make (text, count, warnings) and what they leave out (posted, skipped, drafts, signed out). Nothing is queued until the user confirms; 50 or more need a tick. `ListCrosspostStatus` gives every entry's destinations in a collection for the list (no network); a destination carries the Outbox's word (`queued`).

**Interface.** The list page has an Outbox pill (shown while the queue has jobs) and dialog, a status chip per destination on each row, a filter (Not posted, Failed, Signed out, Skipped), and Cross-post… and Skip cross-post… on a selection. Each destination's settings has Catch up…. Bulk skip writes one draft per entry through the normal save.

## Also

- One sender per post: `claimPost` stops the Outbox, a publish and the hand-made Post dialogs from posting the same entry to the same place at once (`ErrPostBusy`).
- A job is only handed out once its `sending` state is saved; waiting jobs resume on the first look after launch.
- The list shows a skip as soon as it is saved in a draft. ⌘K has "Cross-post selected…" and "Skip cross-post on selected…".

## Known gaps

- Rate-limit detection is a string check; a service that words it differently shows a plain failure (Retry works).
- The queue sends only while the app is open (there is no background process); it resumes on launch.
