# 0075: Library sync

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0002 (git is the sync layer; no merge engine; a clash is the caller's to resolve), ADR 0013 (drafts sync
  with replays and clash sides, the model for this), ADR 0007 (pushes with a retry), ADR 0071 (the library repository),
  ADR 0072 to 0074 (notes, the scratchpad and saved items, which all sync as files). In pressroom: `core/api/library_sync.go`
  (the state and the resolve), and its git layer's held-main and conflict-file operations.

## Context

Notes, the scratchpad and saved items are files in the library repository. Until now they were committed on the device
only. Sync carries them to the remote and brings in the other devices' changes, so the account has one library.

Git has no merge that understands the library's files, and ADR 0002 says there is no merge engine. A file changed on two
devices is therefore a conflict the person resolves, not something the app merges.

## Decision

1. **Each device records its last synced tip.** A local ref, `refs/omasiv/synced/main`, is written by attach, set and every
   sync. It is never pushed. The base is what decides what this device changed.
2. **Each file is compared at three tips:** the base, this device's branch and the remote's. Files are compared by blob hash,
   so no content is loaded to decide whether a file changed.
3. **A file changed on both sides with different results is a conflict.** Nothing is pushed while any conflict is open. The
   result carries both whole-file versions, a deleted side is marked as deleted, and a revision names the pair of tips it was
   computed from.
4. **Otherwise this device's changes are written on top of the remote's tip** as one commit, and pushed. If the remote has not
   moved, this device's branch is pushed as it is, with its history. If there is nothing left to send, the device takes the
   remote's branch.
5. **Resolve takes a side for every conflicting file.** `local` keeps this device's whole file, `remote` keeps the remote's.
   Every conflict needs a side, a side may name only a file in conflict, and the revision must be the one the conflicts were
   shown at. A different revision is `stale`: the remote or this device moved, so the conflicts are shown again.
6. **The push retries on a moved remote** (ADR 0007): each attempt fetches, rebuilds on the new tip and checks the revision again.
7. **Writes are held for the whole sync.** No local write can land between the check and the push, so a sync never pushes a
   change the person did not see.
8. **A device with no remote cannot sync** (`invalid`). A branch the remote has lost, which this device had synced, is refused
   (`notFound`), rather than replayed onto an empty history.
9. **The status read makes no network call.** It counts the files changed here since the last sync.

## Consequences

- A person sees the exact two versions of a file that clashed and picks one; nothing is merged silently.
- Notes, the scratchpad and saved items sync by the same rules, so a saved item's note and a note's edit are both kept or both
  surfaced as conflicts.
- Every sync reads the three trees' file lists. That grows with the number of files in the library. It is fine for a personal
  library; a large library may need an index later.

## Not in this slice

- **Hold main.** Pressroom keeps local changes off the default branch until the person sends them. This slice sends them on
  sync, as asked; a hold is a later decision.
- **When to sync.** The shell chooses; the core has no timer.
- **Interface.** Showing the conflict view and choosing sides is the shell's work; UI is last.

## Verification

- `go test ./library -run "Sync|Merge|Conflict|Deleted|Remote"`: a note made on one device reaches the other, and an edit goes
  back the same way; changes that do not overlap merge; a clash pushes nothing and shows both versions; a stale revision,
  an invalid side and a path not in conflict are refused; resolving to the local side reaches the other device; a file
  deleted here and edited there is a conflict the person can resolve to the remote; a device with no remote cannot sync.
- `go test ./bridge -run LibrarySync`: the status, sync and resolve operations through the bridge, with the conflict round trip
  and the reply codes (`stale`, `invalid`).
