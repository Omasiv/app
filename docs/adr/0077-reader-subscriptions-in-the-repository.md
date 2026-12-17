# 0077: Reader subscriptions in the Reader repository

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0076 (the Reader repository set-up, whose gap this closes), ADR 0066 (the first slice; items and read marks on
  the device), ADR 0067 (adding sources), ADR 0068 (options and scheduling), ADR 0071 and 0072 (the library's repository and
  its local commits), ADR 0075 (library sync, which the Reader's repository will use later). In pressroom: `core/reader/opml.go`,
  `core/api/reader_feeds.go` and `core/api/reader_repo.go`.

## Context

The Reader's subscriptions are `subscriptions.opml` in the Reader repository (ADR 0076). Until now the Reader's operations read
and wrote that file in a folder the shell passed in, so the repository had no effect on what the Reader showed. The subscriptions
should come from the repository, and a change to them should be a change to the repository.

## Decision

1. **Subscriptions are read from the repository's branch tip.** The Reader's list, refresh and schedule operations open the
   Reader repository under the data directory and read `subscriptions.opml` at `main`. "notFound" when there is no Reader
   repository.
2. **Each change to the subscriptions is one local commit.** Subscribing, unsubscribing and setting a subscription's options
   read the file at the tip, apply the change to the list, and commit the new file to `main`. Nothing is pushed here; the
   Reader's sync is a later slice (ADR 0075's rules, once applied).
3. **A change that leaves the file as it is makes no commit.** A duplicate subscription, an unknown id and a negative interval
   are refused before anything is written, so a refused change never commits.
4. **Changes are serialised.** A change reads and commits under one lock on this process, as the library's writes do (ADR 0073).
5. **Device state stays on the device.** Items, read marks, fetch times, failures and moved addresses are in the device's Reader
   data, not in the repository (ADR 0066). Removing a subscription commits the change to the repository and then forgets its
   device state.
6. **Refresh does not commit.** Refreshing fetches and records what it learns on the device; it changes no subscription.
7. **The folder-based functions remain** in the reader package as thin wrappers over the same logic. The bridge no longer
   uses them, so the Reader's operations never read a folder the shell did not pick.

## Consequences

- The Reader's list is the repository's file. On a device with a Reader repository and no change since, the list is the same on
  every device that has synced it.
- The Reader's operations take the data directory, not a folder. Calls from a shell must pass the data directory; the old
  signatures are gone.
- A subscription change is visible to other devices only after sync, which is the next slice's work. Until then, it is a local
  commit that the Reader's repository holds.

## Not in this slice

- **Syncing the Reader repository.** It uses the library's sync (ADR 0075) with the same conflict rules, and the Reader's
  `subscriptions.opml` conflicts are resolved as whole-file choices.
- **Importing a folder's OPML into the repository.** A user with an existing `subscriptions.opml` needs a way to bring it in;
  that is a separate decision.
- **Interface.** UI is last.

## Verification

- `go test ./subscriptions`: a change is one commit and the tip holds the subscription; a change that leaves the file the same
  makes no commit; a duplicate and an unknown id are refused and leave the tip unchanged; the Reader repository must exist.
- `go test ./reader`: the pure subscription functions and the folder wrappers agree with the earlier behaviour (duplicates,
  addresses, options, removal).
- `go test ./bridge -run Reader`: the add, refresh, read, remove, discovery, options and schedule operations, all through the
  Reader repository under the data directory.
