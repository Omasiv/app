# 0032: Local-first saves; publishing is the one immediate git operation

- Status: accepted (2026-11-19, reworked after review: "making changes only commits locally, syncing happens in the background, so we keep git API calls to a minimum")

## Context

Build list item 2 (`docs/plan.md` section 11) asked for an offline queue. Today every save fetches and pushes at once (`pushLoop`), so with no connection a save fails, and with one it costs two git calls per keystroke-save. The first design added a queue of intents on top. The better answer is to remove the cause: a save should be a local act, and the network should be used for syncing and publishing only. The local clone then is the queue: unsynced work is just a draft that is ahead of its remote.

## Decision

### Saving is local

- **`SaveDraft` (and `SaveFile`) never touch the network.** They commit on the local clone and move a local draft ref. No fetch, no push, no offline failure. Conflict checks compare against what was last fetched, as `checkUnchanged` already does.
- **Two tips per draft.** The remote tip is the fetched tracking ref (`refs/remotes/origin/<prefix>/drafts/<name>`, pruned by fetch as now). The local tip lives in a namespace fetch never prunes (`refs/pressroom/drafts/<prefix>/<name>`) and is always a descendant of the remote tip it started from. Readers (`GetEntry`, `ListEntries`, `ListDrafts`, `GetDraftChanges`, `CheckDraft`) use the local tip when there is one, else the remote one. `DraftRef.Rev` is the tip the caller saw, local or remote.
- **Every save is its own commit, and sync fast-forwards.** Each save adds a commit on the local tip, exactly as a save adds one on the remote draft branch today, so a file's history keeps every save. A sync pushes the chain: the remote draft branch is fast-forwarded to the local tip, in one push however many saves there were. (Decided 2026-11-19: no squashing.)

### Sync is background and batched

- **`Sync` does one fetch, then one push for every draft that is ahead** (the push already carries several refs atomically). Each ref is pushed as a fast-forward with a lease on the remote tip the local work was built on. A site with nothing pending costs one fetch, as the background sync does now.
- **When it runs** is the shell's choice, through the existing background sync: after a quiet period following a save (proposed: 30 s idle, at most once a minute), on a timer, when the window loses focus or the app quits (a flush), on "Sync now", and when the network comes back (`useOnline`). Offline, a sync fails with `ErrOffline` and the work simply stays ahead; nothing is lost and nothing is queued separately.
- **Changes on another device are never overwritten.** If the remote draft moved while this device had local work, the draft is `blocked: changed on another device`. If it was published or discarded elsewhere (fetch pruned it), it is `blocked: published or discarded elsewhere`. The local work is kept either way. `ResolveDraft(name, "mine" | "theirs")` settles it: "mine" re-bases the local files onto the new remote tip (or recreates the draft) and pushes on the next sync; "theirs" drops the local commit.

### Publishing is the explicit remote action

- **`Publish` is the one write that goes to the network at the moment it is asked for**: one fetch, then one push that updates the publish branch and deletes the draft branch together. It builds from the local tip, so the draft never needs to be pushed first. The user gets the result (conflicts, deploy status) straight away.
- **Offline, a publish becomes a request.** If it fails with `ErrOffline` it is recorded in `<dataDir>/pending/<siteID>.json` (draft name, message, options, the tip the user saw) and the entry shows "Will publish when you're back online". The next sync carries it out after the fetch. This is the only separate record; saves and deletes need none (a delete is a draft with a delete action, ADR 0020, so it is a save).
- **A publish request runs the draft check first** (decision 2026-11-19, item 4). If `CheckDraft` finds anything, or the publish branch changed a path the draft touches, the request is `blocked` with the reason and nothing is pushed.

### What the user sees

`ListQueue(siteID)` is derived, not stored: one row per draft that is ahead ("Saved on this device, not synced yet"), per publish request ("Waiting to publish"), and per blocked item with its reason ("failed once" included), each with Retry and Discard (`RetryQueued`, `DiscardQueued`; discarding a draft's local work resets it to the remote tip). `QueueCount(siteID)` is its length. Both are polled like the external link check. Components: `QueueList`, `QueueRow`, `QueueCount`; wiring them into the shell is the later integration phase.

### Error classes

A new `ErrOffline` is returned when a network call fails for the network (dial, DNS, timeout, connection refused, no route). It is what makes a sync or publish wait for the next attempt. `ErrAuth` leaves work pending as "sign in again"; it resumes after the account signs in. A `ConflictError` blocks the item as above. Anything else is shown as the reason and waits for the user.

## Changes to earlier decisions

- ADR 0002 (git is the sync layer) and hard rule 2 stand: drafts are branches and publish is a squash. What changes is *when* a draft branch is pushed (at sync, not at save) and that a draft can be ahead of its remote.
- Hard rule 4 (always fetch and compare before pushing) stands for every push, which now happens at sync and publish.
- `AGENTS.md` section 3's "drafts live on branches" is unchanged; a note is added that saves are local until a sync.

## As built (2026-11-19)

- `core/gitsync/gitsync_local.go`: local tips (`refs/pressroom/local/…`) and the remote tip they were built on (`refs/pressroom/synced/…`); `SaveDraft` is local; `PushDrafts` is one fetch plus one atomic fast-forward push for every draft that is ahead (none when nothing is pending); `DraftInfo.Pending/Remote/Blocked`; `ResetDraft`, `KeepMine`. `Publish` builds from the local tip and deletes the host branch only if it has one; `DiscardDraft` of a never-pushed draft needs no network.
- `core/api`: `Sync` runs waiting publish requests, then `PushDrafts` (or a plain fetch); `SyncResult.Published/Pushed/Blocked`. `ErrOffline` (tag `[offline]`) from every host call. `Publish` offline returns `Queued` and stores a request in `<dataDir>/pending/<siteID>.json`; a request runs the draft check first and is `blocked` rather than pushed if it finds anything, or if the draft changed since it was asked for. `ListQueue`, `QueueCount`, `DiscardQueued`, `RetryQueued`, `ResolveDraft("mine"|"theirs")`. `DraftSummary.Pending/Blocked`.
- **Setting (decided 2026-11-19):** `SetSaveHistory(site, "each"|"squash")`, per site on this device, `SiteSummary.saveHistory`, default `each`. `each` keeps every save as a commit (the fast-forward above). `squash` makes unsynced saves replace each other, so a sync sends one commit per draft; saves already synced are never rewritten. The Settings screen for it (item 20, "Sync and offline") is the later integration phase.
- `ui/app/src/sync/`: `QueueList`, `QueueRow` (Retry; Keep mine / Use theirs for a save blocked by another device; Discard asks before throwing saves away), `QueueCount`.
- **Sync cadence (2026-11-19)** is the shell's choice, in `ui/app/src/sync/`: `cadence.ts` (presets), `useBackgroundSync` (`notifySaved`), Settings > Sync. Four presets, kept per device: **Frequent** (saves go 10 s after the last one; check every 2 min), **Balanced** (30 s; 5 min; the default), **Relaxed** (2 min; 15 min), **Manual only** (nothing on its own after the first sync when the app opens). A save starts or restarts the quiet period. Pending saves go out at once when the window loses focus, is hidden or closes (`blur`, `visibilitychange`, `pagehide`). The timer, focus and coming-online checks never run more often than 15 s apart, and wait while a save or publish is in flight or the page is hidden. A failed sync keeps the saves pending for the next trigger. Settings > Sync also chooses, per site, "Keep every save" or "One commit per sync".
- **What works offline and what needs a connection (2026-11-19).** Works, because it is a save to a draft: editing, Save draft, new entries, rename, duplicate, delete (each a draft), pasted images and image fields for a repository media target, single files, link fixes, the draft check, opening and listing. Waits: Publish (the review says "Publish when online" and shows "Waiting for a connection"; the drafts list, the publish-many dialog and single-file publish say the same), and the sync itself. Needs a connection, shown with the reason (a note, a disabled button, or "You're offline. X needs a connection." for a failure that slipped through): Save & publish straight to the site, discarding a draft that is on the host, history and restore, the deploy status (it keeps polling and recovers), choosing a version in a conflict, saving Settings (collections, feed, SEO, atproto), the external link check, Recheck of an external link and Wayback copies, Bluesky and atproto retries, saving a Library link, adding a site, and an image upload to object storage (`AddMedia` returns `ErrOffline` when the storage cannot be reached). The shared pieces are `explain()` and `OfflineNote` in `ui/app/src/sync/`. The Drafts list marks drafts that are "Not synced yet" or "Can't sync: <reason>".
- The entry screen no longer disables Save draft offline; its offline banner says saves are kept on this device.
- Not done: queueing media uploads, renames, duplicates and restores (they stay online); the sync cadence (quiet period, blur, quit, `useOnline`) in `useBackgroundSync`, which is screen wiring.

## Left out

Offline media uploads (an image pasted offline is refused with a clear message, as media goes to the host or storage straight away); renames, duplicates and restores (they need history from the host); settings writes (`SaveCollections`, `SaveFeed`, `SaveSeo`: they commit to the publish branch and stay immediate); a queue shared between devices; automatic merging of two devices' edits to one draft.

## Consequences

- Saves are instant and work offline, with no new queue to build or to lose; the draft is the durable record.
- Another device sees a draft only after this one syncs (up to a minute or so after a quiet period). Publishing is not delayed by this: it builds from the local tip.
- `SaveDraft`, `SaveFile`, `DeleteEntry`, `RenameEntry`, `DuplicateEntry` and `RestoreEntry` change to commit locally (the last three read history from the host, so they stay online-only for the reading part). Every gitsync caller that read a draft by its tracking ref now reads the effective tip.
- A draft's remote history keeps one commit per save, as today; only the number of pushes drops.
- Disk: local refs and a few commits per draft; nothing large.
- Deleting a site on this device discards unsynced work; the screen warns first using `QueueCount`.

## Open questions

1. **Cadence.** 30 s idle and at most once a minute is a proposal; the shell can tune it without changing core.
2. ~~Squashing unsynced saves~~: fast-forward is the default so per-file history is kept; squashing is a per-site setting.
3. **Resolving "changed on another device"** offers mine or theirs only. A side-by-side merge of two versions of one entry is a later slice.
