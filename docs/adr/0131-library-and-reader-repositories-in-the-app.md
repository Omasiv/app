# 0131: The app keeps the Library and the Reader in its own folder, and the choice of repository follows the user

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Supersedes: decision 6 of [0071](0071-library-repository.md) (a device-only repository cannot be removed)
- Related: 0071, 0075, 0076, 0078, 0095, 0099, 0130; design `docs/superpowers/specs/2026-12-20-library-reader-repositories-design.md`

## Context

The core keeps the Library and the Reader as account-level repositories. The app needs a settings page for them. Three things
were missing in the core: taking another repository, removing one that is only on this device, and the time of the last sync.
Pressroom keeps its own Library and Reader in the same data folder, as `library` and `reader`.

## Decision

1. **The app passes its `shell` folder as the data directory** for the Library and the Reader. It never reads or removes what
   Pressroom keeps beside it.
2. **The choice of repository is a synced record** (`SyncedRepository`): which of the two, the address, the branch and the
   account. It is written when a repository is attached, used or replaced. Another device offers it and downloads nothing
   until the user agrees. Unlinking and removing are about one device, so they leave the record.
3. **`Slot.Replace` takes another repository in place of a linked one.** It downloads first and deletes the old copy last, so a
   failure changes nothing. A device-only repository is refused.
4. **`Slot.Remove` takes `onlyCopy`.** Without it a device-only repository is still refused. The app sets it only after a
   warning that says the copy is the only one.
5. **The setting records the last sync**, written by attach, set, replace and a sync that matched the remote.
6. **A sync runs only when the user asks** (ADR 0003). Files changed on both sides are resolved one by one in a sheet.

## Consequences

- A user who started on the device can change their mind.
- Replacing loses changes that were not sent, so the app says how many there are first.
- An unlinked copy cannot be attached to the same repository again, because its branch exists there. The app says so.
- Pressroom's Library is not brought over. Its repository can be used here if it has one.
- Revisit when the Library and Reader screens exist, which will write while a sync runs, and when syncs become automatic.

## Alternatives considered

- **Each device is set up by itself**: two devices can end up on different repositories by mistake.
- **Downloading on the other devices by itself**: it uses data and storage nobody asked for there.
- **Unlink, then remove, then set, for another repository**: a failed download would leave nothing.

## Verification

- `go test ./account ./bridge`: replace takes the other repository, a failed one changes nothing, the only copy goes only when
  agreed, the last sync is dated.
- `RepositoryTests` in OmasivSync, OmasivKit and OmasivUI: the record merges in any order, the files are in the shell folder,
  and the app's rules above.
- Not verified: real hosts, iCloud between devices, and how the page looks.
