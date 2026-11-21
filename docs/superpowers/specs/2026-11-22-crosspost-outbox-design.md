# Cross-post redesign, phase 2: the Outbox and bulk actions (design)

- Date: 2026-11-22. Status: approved by the user's instruction to build from the canvas ("dive in with the canvas as spec"); main use is **catching up a backlog** when a destination is added.
- Source: Design canvas `XC_list`, `XC_review`, `XC_review50`, `XC_queue`, `XC_rate`, `XC_stopped`, `XC_empty`, `XC_settings` (catch up). Builds on ADR 0060.

## Intent

Send many entries' cross-posts safely from one place: pick entries, see exactly what will go, send at a steady pace, stop, retry, and never post twice.

## Goals

- One **Outbox** per site: every send (bulk, retry) is a job in a durable queue.
- Bulk **Cross-post…** from the entry list: review (counts, exact posts), 50 or more posts need a tick, then send. Already posted and skipped entries are left out.
- **Catch up** in a destination's settings: the published entries that were never sent there, reviewed like any bulk send.
- Pace **one post per 30 seconds per destination**; a rate limit pauses only that destination; **Stop** finishes the post in flight; **Resume**; **Retry all failed**; **Sign in and retry**; **Clear finished**.
- Entry list: a status column (a word and mark per destination), filters (All, Not posted, Failed, Signed out, Skipped), selection (Space, Shift+arrows) and a bulk bar.
- Failed and Signed out are remembered.

## Non-goals

Sending while the app is closed (there is no server; the queue resumes on launch). Editing text per post in bulk (a post uses its collection's text). Hashnode and other new destinations. Mobile.

## Anti-goals

A post sent twice. A post sent that the review did not show. A publish blocked or slowed by the Outbox.

## My calls (proposals the user can correct)

1. **Storage:** `outbox/<siteID>.json` under the app data dir (like the publish-request file), written atomically after every transition.
2. **Crash safety:** a job found `sending` on launch is not retried; it becomes `failed` with "It is not known whether this was sent. Check the post, then retry." (Fediverse, Micropub and dev.to already keep a pending record, so a retry there is safe; Bluesky is not.)
3. **Pace:** `Options.OutboxPace` (default 30s) per destination; tests set milliseconds. One scheduler goroutine per Service.
4. **Rate limit:** a 429-style failure pauses that destination for the server's wait (default 5 minutes) and puts the job back to waiting.
5. **Jobs only for published entries** (the existing rule: an entry with a draft is refused). Text is the collection's template at send time.
6. **Statuses on the list:** one batch call per collection reads the link keys, skips and the latest job per entry and destination; no network.
7. **Bulk Skip/Un-skip** writes the `crosspost` key as one draft per entry (existing path); it is the last task.
8. The entry header's **Outbox** pill keeps showing that entry's cross-posts; the new list-page **Outbox** pill is the site's queue.

## Approaches considered

1. **In-memory queue.** Simple, loses the backlog on quit. Rejected: a 30-minute run will be interrupted.
2. **Durable queue plus one scheduler (chosen).** Survives quits; pacing and Stop are plain state.
3. **A job per destination goroutine.** More parallel, harder to stop and test. Rejected.

## Left to the builder

Exact list column layout, the Outbox modal sections, copy for rarer states, keyboard details; check against the matching `XC_*` boards.
