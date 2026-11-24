# 0063: Local checkout mode

- Status: accepted (2026-11-24); built.
- Amends ADR 0062 (its "local checkout mode considered and dropped": it is back for a different need), ADR 0003 (one desktop-only step uses system git).
- Spec: `docs/superpowers/specs/2026-11-24-local-checkout-design.md`. Plan: `docs/superpowers/plans/2026-11-24-local-checkout.md`.

## Context

Someone building a site's look already has it cloned. Writing its content in the app meant a second clone and pushing and pulling between the two. Some people also don't want to connect a git account at all. Both want the app to work on the folder they already have.

## Decision

- **A local site** (`SiteSummary.Kind = "local"`) is a folder on this computer: `Folder` (what was picked), `RepoDir` (its repository), `Root` (the folder inside it), `Branch`. There is no clone, no host and no account; commits use the site's git identity if one is set, else the repository's `user.name` and `user.email` as probed.
- **Hybrid git.** Core still reads and builds commits with go-git on the folder's object database (`gitsync.OpenCheckout`). The only step that touches the working folder, moving the branch, goes through `api.LocalGit.Advance`, which the desktop shell implements with system git (`desktop/platform/localgit.go`).
- **Refs.** The app's own refs live under `refs/pressroom/<siteID>/` (drafts, saves, marks), so several sites in one repository don't collide and `git branch` stays clean. The publish branch is the user's `refs/heads/<branch>`. Removing the site deletes only its namespace.
- **Advance contract.** `Advance(RepoDir, Branch, From, To, Sign)` returns the commit the branch now points at.
  - Branch checked out in this folder: refuse during a rebase, merge or cherry-pick (`ErrLocalBusy`); refuse if HEAD isn't `From` (`ErrLocalBranchMoved`); else `git reset --keep To`. Git refuses when a file the commit changes has uncommitted changes or an untracked file is in the way (`LocalDirtyError` with the paths); every other uncommitted change is kept.
  - Checked out in another worktree: `LocalBranchElsewhereError`.
  - Not checked out: `git update-ref refs/heads/<branch> To From` (compare-and-swap).
  - No hooks run (`core.hooksPath` is the null device) and git never prompts.
  - `ErrLocalBranchMoved` becomes `gitsync.ErrBranchMoved`, and publish rebuilds on the new tip and tries again.
- **Signing** is a per-site setting, "Sign commits" (on by default when the repository has `commit.gpgsign`). The shell re-creates the commit with `git commit-tree -S` (same tree, parents, author, committer and message) so GPG and SSH signing work as the user set them up.
- **No sync, no held writes.** Sync is a no-op and Push changes does nothing: publishing and settings writes go straight onto the branch, and the user pushes with their own git.
- **Cross-posting only when asked.** The app can't see when the user pushes, so an "Always" rule reads as "Ask me" (`CrossDest.LiveOnPush`, "Not live until you push. Post when it is."). Standard.site documents are written only when asked for on Publish.
- **Refusals** at add time: bare repository, detached HEAD, shallow clone, a rebase or merge in progress, and unsupported `extensions.*` (e.g. SHA-256 object format). Linked worktrees are refused too: go-git v6 beta can't follow a worktree's `commondir`.
- **Folder moved or deleted:** the site is marked `Unavailable` at start-up; Settings > General offers "Choose the folder" (`RelocateLocalSite`). A deleted branch shows "Pick a branch" (`SetLocalSiteBranch`).

## Consequences

- Writing in the app and building in an editor share one folder; nothing to pull.
- Desktop only: mobile has no system git and keeps cloned sites.
- `git` must be installed for local sites; without it the option fails with a plain message.
- The check that HEAD is still `From` and the `reset --keep` are two commands: a commit made in that instant could be reset away from (it stays in the reflog).
- A changed `user.name` is picked up when the site is relocated or added again.
- Publishing writes the app's own refs first, moves the branch, then deletes the draft ref (tried twice). A failure before the move changes nothing; a failure after it leaves only a stale draft ref.
- Removing a local site deletes `refs/pressroom/<siteID>/` through system git (`LocalGit.DropRefs`, one `update-ref --stdin` transaction), so git's ref locks guard `packed-refs`. Everyday ref writes still go through go-git; they are loose refs, and only a delete of a ref the user's `git gc` already packed rewrites `packed-refs` without git's lock.
- A folder moved or deleted while the app is open is marked unavailable on the next call, the same as at start-up. Relocating checks the new folder has the same branch and subfolder and doesn't overlap another local site.
