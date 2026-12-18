# 0078: Reader repository sync

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0075 (library sync, whose rules this applies unchanged), ADR 0076 (the Reader repository set-up), ADR 0077
  (Reader subscriptions in the repository, whose file this syncs), ADR 0002 (git is the sync layer; no merge engine), ADR 0007
  (pushes with a retry), ADR 0066 (device state stays on the device).

## Context

The Reader's subscriptions are a file in the Reader repository (ADR 0077). Until now a subscription change is a local commit
that other devices never see. The Reader repository needs the same sync as the library, so the account has one list of feeds.

ADR 0075 already decides the rules: per-file comparison at three tips, a clash pushes nothing and is resolved as a whole-file
choice, and writes are held for the whole sync. The Reader needs the same rules. Copying the engine would leave two copies of
the rules to keep in step, so the engine is shared.

## Decision

1. **One sync engine, shared.** The engine moves from `core/library/sync.go` to `core/filesync`, unchanged in its rules. It is
   parameterised by a `Target`: the branch, the write lock to hold for the whole sync, and the commit message. The library passes
   its branch and its write lock, and its behaviour does not change.
2. **The Reader repository syncs with the same rules.** It uses the subscriptions' branch (`main`) and the subscriptions' write
   lock, so no subscription change lands between the check and the push (ADR 0075, rule 7). Its commit message is "Sync the Reader".
3. **`subscriptions.opml` is resolved as a whole file.** The file is the only one in the repository that holds the subscriptions,
   so a clash on it is a choice between this device's whole list and the remote's. Nothing merges the two lists.
4. **The base ref is per repository.** Each repository has its own synced ref under the account slot (ADR 0075, rule 1), so the
   Reader's base does not touch the library's.
5. **The bridge exposes status, sync and resolve** for the Reader repository under the data directory, as the library's are. Their
   replies reuse the library's sync wire shapes (`LibrarySyncState`, `LibraryConflict`), and their errors reuse the library's
   reply codes (`stale`, `invalid`, `notFound`), because the shapes and codes are the same. A neutral wire name is a later rename,
   not part of this slice.

## Consequences

- A subscription added on one device reaches the others on sync, and a removal does too. A clash on the list is shown as two
  whole lists, and the person picks one.
- Device state (items, read marks, fetch times) is not synced, as before (ADR 0066).
- The library's sync code moves but keeps its behaviour and its tests. Its error values are aliases of the shared ones, so
  `errors.Is` and the bridge's reply mapping are unchanged.

## Not in this slice

- **Importing a folder's OPML into the repository.** A separate decision (ADR 0077).
- **When to sync.** The shell chooses; the core has no timer.
- **Interface.** Showing the conflict view is the shell's work; UI is last.
- **Neutral wire names** for the sync shapes, and a Reader-specific copy of them.

## Verification

- `go test ./library -run "Sync|Conflict|Deleted|Remote"`: the library's sync tests pass unchanged after the move.
- `go test ./subscriptions -run Sync`: a subscription added on one device reaches the other; a removal does too; a clash on
  `subscriptions.opml` pushes nothing and shows both lists; a stale revision, an invalid side and a path not in conflict are
  refused; resolving to the local side reaches the other device; a device with no remote cannot sync.
- `go test ./bridge -run ReaderSync`: the status, sync and resolve operations through the bridge, with the reply codes.
