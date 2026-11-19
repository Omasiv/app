# 0032: Offline queue

- Status: proposed (2026-11-19)

## Context

Build list item 2 (`docs/plan.md` section 11). Today every write needs the network. `SaveDraft`, `Publish`, `DeleteEntry` and the rest go through `pushLoop`, which fetches first and then pushes (hard rule 4), so with no connection the call fails with a transport error and the editor's work has nowhere to go. Reads already work offline (the clone). The design shows a queue of pending saves, publishes and deletes, a count in the shell, a "failed once" reason per item, and a retry.

Facts that shape it:

- A write is a git operation, not a request body. Nothing can be "half-sent": the push is atomic, so a failed call changed nothing on the remote.
- A save returns a `DraftRef` (draft tip) that later calls need (`Publish(d.Rev)`). A queued save has no tip yet, so a queued publish cannot name one.
- There is no classification of errors today: a dead network, a refused sign-in and a conflict all arrive as different wrapped errors (`gitsync.ErrAuth`, `ConflictError`, transport errors).
- The app syncs in the background; a successful sync is the best signal that the network is back (core cannot see the OS's connectivity).

## Decision

- **The queue holds intent, not commits.** An item is the API call the user made, with its payload, to be replayed later against whatever the repository looks like then. Kinds: `save` (an `EntryEdit`, or a `FileEdit` for single files), `publish` (a draft), `delete` (an entry). Rename, duplicate, restore, media upload and the settings writes are not queued; offline they fail as they do now, with a clear message.
- **Device-local and durable.** One file per site, `<dataDir>/queue/<siteID>.json`, written atomically before the enqueue call returns (the item is never lost to a crash). Not synced through git; no credentials in it. At most 500 items per site; a full queue refuses with a message.
- **Item shape.** `{id, kind, createdAt, ref, payload, state, reason, attempts, updatedAt}`. States: `queued`, `running`, `blocked` (needs the user: a conflict, or the draft check found things to fix), `needs-sign-in`, `failed` (a non-network error; the reason is shown, "failed once").
- **Error classes decide the state.** A new `ErrOffline` is returned by every write when the failure is the network (dial, DNS, timeout, connection refused, no route). Only a write that failed with `ErrOffline` is queued. `ErrAuth` queues the item as `needs-sign-in` and it resumes after the account signs in again. A `ConflictError` is `blocked` and goes through the existing conflict dialogs. Anything else is `failed`. Only `ErrOffline` leaves an item `queued` for an automatic retry; the others wait for the user.
- **Order and coalescing.** Items for one site run in order, one at a time (one drain per site). Consecutive `save` items for the same entry merge into one (fields merge, the later body wins, `base` stays the earliest, so the conflict check still compares against what the user first saw). A `publish` or `delete` is a barrier: saves after it are separate items. When a `save` completes, the `DraftRef` it returns is handed to the next queued item for that entry, so a queued publish needs no tip of its own.
- **Draining.** `DrainQueue(ctx, siteID)` runs after every successful sync, after a sign-in succeeds, and on `RetryQueued`. It stops at the first `ErrOffline` (the rest stay queued) and skips past items that need the user, so one conflict does not hold the others back unless they are for the same entry (an entry's later items wait behind its blocked one).
- **A queued publish runs the draft check first** (decision 2026-11-19, item 4). If `CheckDraft` finds anything, the item becomes `blocked` with the reason ("2 things to fix") and nothing is pushed. Retrying runs it again.
- **The user sees their queued work.** While an entry has queued items, `GetEntry` applies its queued `save` over the base it was edited from and marks the entry `queued` (list rows carry the same flag), so an offline edit is visible and editable and the editor's next save merges into the queued item instead of failing. `Entry.Base` keeps meaning "what I started from".
- **Service surface** (polled, like the external link check; no event stream): `QueueSave`, `QueuePublish`, `QueueDelete` (explicit: the screen calls one after a write fails with `ErrOffline`, and shows "Saved on this device. It will sync when you're back online"), `ListQueue(siteID)`, `QueueCount(siteID)`, `RetryQueued(siteID, id)`, `DiscardQueued(siteID, id)`, `DrainQueue`. Existing write methods keep their behaviour and gain only the `ErrOffline` classification.
- **Removing a site** deletes its queue; the screen warns first using `QueueCount`.
- **Components** (`ui/app`): `QueueList`, `QueueRow` (kind, entry, state, reason, Retry and Discard) and `QueueCount` (a badge). Wiring them into the shell is the later integration phase.

## Left out

Queueing media uploads (an image pasted offline is refused), renames, duplicates, restores and settings writes; a queue shared between devices; merging a queued edit with a remote change automatically (a conflict goes to the dialogs); reading the OS's connectivity state.

## Open questions

1. **Explicit or automatic queueing.** The proposal above is explicit: the caller queues after `ErrOffline`, so the screen decides what to tell the user. The alternative is for `SaveDraft` and friends to queue by themselves and return a "queued" result, which is simpler for callers but hides what happened and changes the meaning of every existing return value.
2. **Showing queued edits in `GetEntry`.** The proposal overlays them. The alternative is for the editor to keep the unsaved text itself and the queue to be write-only, which is smaller but loses the edit if the app restarts before the editor reopens it.
3. **Polling or events** for the count and list. The proposal is polling, to match the rest of the app.

## Consequences

- Every write method learns to say `ErrOffline`; this is a small, mechanical change across `core/api`.
- `GetEntry` and `ListEntries` read the queue, so they gain a little work and a new field (`queued`).
- A queued edit that conflicts later is the user's problem to resolve, as any conflict is; the queue never overwrites remote work.
