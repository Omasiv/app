# 0041: The library starts on the device; a repository is attached later

- Status: accepted (2026-11-20, after "can't we create a new repository locally and let the user attach an origin later?")

## Context

The library (ADR 0022) was set up by cloning a repository that already had a commit. First run therefore meant leaving the app to create a repository, installing the GitHub app on it and coming back. That is the wrong order for a place meant for quick saves (local-first, ADR 0032).

## Decision

- **A library can have no remote.** `CreateLibrary` runs `git init` (bare, no worktree) in `<dataDir>/library` with one commit (`README.md`) and writes `library.json` with an empty `repoURL`. An empty `repoURL` means "device-only".
- **`gitsync` keeps the device-only branch where a clone keeps the remote-tracking one** (`refs/remotes/origin/<branch>`). Every read (`MainRev`, `FS`, `ReadFile`) and write (`CommitToMain`) works unchanged; with `Options.URL == ""`, `Fetch` does nothing and a push only moves that ref after checking the lease. No second code path for readers.
- **`AttachLibrary` / `gitsync.Repo.AttachRemote` connects a repository later:**
  - an empty remote (or one without the branch) receives the history as it is, with a lease that the branch must not exist;
  - a remote that has the branch gets **one commit on its tip that adds this device's files**, built from trees (no merge or rebase engine, ADR 0002); if the remote already has one of those paths with other content nothing is sent and the error is `ErrRemoteNotEmpty`;
  - the branch is the repository's default branch unless the caller names one; the history moves to it;
  - on any failure the library stays device-only and its history is untouched.
- **After attaching, the library behaves as before** (`SetLibrary`'s clone path is still how a second device joins an existing library): saves fetch and push through `CommitToMain`. Making library saves local-first with batched sync, as drafts are in ADR 0032, is a separate change.

- **Unlinking** (`UnlinkLibrary`, `gitsync.Repo.DetachRemote`, 2026-11-20) is the way back: it downloads any file the partial clone left on the server, drops `origin`, and the library is device-only again with every item and its history intact. Nothing on the host changes. It fails, changing nothing, if a download fails (offline). "Remove from this device" (`RemoveLibrary`) is separate and deletes the local copy.
- **The Reader's repository uses the same mechanism** (ADR 0042); both are settings pages with Unlink and Remove.

## Consequences

- No account, repository or network is needed to start saving links.
- "Use a repository I already have" (`SetLibrary`) replaces the device library; attaching is for a device-only one. A device-only library cannot be merged into an existing library repository that already has the same items.
- The UI shows "Saved on this device only" until a repository is attached.
