# 0076: The Reader repository set-up

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0071 (the library repository, whose set-up this repeats), ADR 0075 (library sync, not yet applied to the
  Reader), ADR 0066 and 0067 (subscriptions in an OPML file, read from a folder). In pressroom: `core/api/reader_repo.go`
  (the Reader repository, with the same slot operations as the library) and `core/reader/opml.go`.

## Context

The Reader's subscriptions are an OPML file, `subscriptions.opml`, so any feed reader can import them (ADR 0042). They are
meant to reach the account's other devices through a git repository, as the library's content does. Until now the Reader
had no repository: its subscriptions lived in a folder the shell passed in.

The set-up is the same as the library's: a device-only repository that starts with a commit, and a remote attached, set,
unlinked or removed later. The library's slot code already does all of that for any name, so the Reader reuses it.

## Decision

1. **The Reader repository is a slot named `reader`** (ADR 0071): a bare clone at `<dataDir>/reader/` and a setting at
   `<dataDir>/reader.json`. The setting records the remote, the branch and the account, and never a token.
2. **Create starts the repository with an empty subscriptions file** (`subscriptions.opml`, a valid OPML document with no
   feeds) and a README, in one commit on `main`. A new device has an empty Reader that can already be synced later.
3. **Attach, set, unlink and remove behave as the library's do.** Attach refuses a remote that already has the branch; set
   refuses a missing branch and leaves nothing on disk; unlink keeps the local copy; remove refuses a device-only repository.
4. **Reply codes are the library's:** `alreadyExists`, `notFound` and `invalid`.

## Consequences

- The Reader's repository exists, can be attached to a remote, and can be set up on a second device, so the subscriptions
  have somewhere to go.
- The Reader's existing operations (list, add, remove, options, refresh) still read and write `subscriptions.opml` in a folder
  the shell gives them. They do not yet read or write the repository. A repository that is set up therefore does not change
  what those operations show.

## Not in this slice

- **Connecting subscriptions to the repository.** Reading subscriptions from the repository's branch, and committing each
  change to it, is the next slice. It follows the notes and saved-item pattern: reads from the tip, writes as local commits
  under the write lock.
- **Syncing the Reader repository.** It uses the library's sync (ADR 0075) once subscriptions are in the repository, and only
  then, so a conflict in the OPML file can be resolved as a file choice.
- **Reader explore, reactions, the media player and cleanup**, which are separate slices.

## Verification

- `go test ./bridge -run ReaderRepo`: a new device has no Reader repository; create seeds an empty, valid subscriptions file
  on `main`; a second create is `alreadyExists`; remove of a device-only repository is `invalid`; attach pushes the file to the
  remote; set on a second device reads the same branch, and a missing branch is `notFound`; unlink keeps the copy; remove
  deletes a linked repository.
