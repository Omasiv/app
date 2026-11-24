# Local checkout mode

Date: 2026-11-24. Milestone: M6. Replaces the "local checkout mode … dropped" note in ADR 0062 and
the "open existing checkout mode later" line in `docs/plan.md` §2.

## Intent

A site can be opened from a folder the user already has on disk: a normal git checkout they work in
with their own editor, generator and dev server. The app becomes the writing tool for that same
folder.

Why (the user's words, paraphrased): while working on a site's design and code in their own
checkout, they want to hand content writing to the app **without constant pushes and pulls between
two clones**. And it gives people who **don't want to connect a git account** a way to use the app
at all.

Success: the user publishes a post in the app, and a commit appears on their checked-out branch with
the post's file updated in the folder, so their dev server picks it up at once. Their own
uncommitted work is never touched. They push with their own git when they choose.

## Goals

- Add a site by picking a folder (desktop only). No account, no host, no clone.
- The app reads and writes the folder's own `.git`; no second copy of the repository.
- Drafts stay inside the app (hidden refs in the folder's `.git`); nothing in the working folder
  changes while drafting.
- Publish (and every other write to the publish branch: direct saves, settings, media in the repo,
  cross-post links) makes a commit on the user's branch **and** updates the changed files in the
  working folder, in one step.
- If a file the commit touches has uncommitted changes in the folder, the write stops and says which
  files. Nothing is overwritten.
- Everything that works on a clone keeps working: schema, entry lists, editor, history, conflicts,
  media, feed/SEO settings, health. Cross-posting works by hand only (see Cross-posting).
- The app's commits can be signed with the user's own key, when they turn that on.

## Non-goals (v1)

- Pushing, fetching or syncing with a host from a local site. The user's own git does that. (A later
  version may let a local site use a connected account; not now.)
- Writing drafts into the working folder (option C in the brainstorm). Drafts are not visible to
  the user's dev server.
- Showing uncommitted changes from the folder in the app. The app reads committed state (the branch
  tip), so a file the user is editing but hasn't committed shows its committed version in the app.
- Watching the folder for live changes. The app re-reads the branch tip on every operation and when
  the window regains focus.
- Mobile. Local mode is desktop only; core stays mobile-safe.
- Live preview from the user's folder (ADR 0031's preview workspace keeps working as it does).

## Anti-goals (a failure even if it "works")

- The app overwrites or loses an uncommitted change in the user's folder.
- The app leaves the user's index or `git status` in a broken or confusing state (for example the
  branch moved but the files didn't, so `git status` shows the commit "reversed").
- The app moves the user's branch out from under a commit they just made (a race with their own
  `git commit`).
- `git branch` fills with the app's draft branches.
- The app runs the user's git hooks or rewrites their git config.

## Constraints

- Hard rules from `AGENTS.md`: `core/` stays cgo-free and OS-free (rule 1); core reads from the
  object DB and writes commits by building trees (rule 3); frontmatter edits keep unchanged lines
  byte-identical (rule 5); no network in unit tests (rule 7); API changes regenerate bindings and
  update both bridges (rule 8).
- No migrations or fallbacks (memory: no backward compat); `sites.json` may change shape.
- The user's repository is a full, normal clone with a worktree: not shallow, not partial, maybe
  with git LFS, hooks, `core.fsmonitor`, split or v4 index, or a linked worktree (`.git` is a
  file).
- `git` is installed on any machine that has a local checkout; the desktop shell may rely on it.

## Approaches

The hard part is one step: moving the user's branch to the new commit and updating the files in
their folder, without breaking their index or overwriting their work.

1. **go-git for everything.** Open the folder's `.git` with go-git, commit as today, then write the
   files and update the index with go-git. One git path, mobile-capable. Rejected: go-git does not
   handle every index format and extension, git LFS smudging, or hooks the way git does; a mistake
   corrupts the user's own working repository (the main anti-goal).
2. **System git for everything (desktop).** Every local-mode git operation shells out to `git`.
   Respects all of the user's config. Rejected: a second, desktop-only git path to keep in step
   with core's, rewriting drafts, history, conflicts and publish that already work.
3. **Hybrid (chosen).** go-git reads the folder's object DB and builds commits exactly as it does
   today, so drafts, history, conflict checks and publish logic are unchanged. The one step that
   touches the branch and the working folder goes through system git, behind an interface the
   desktop shell implements. git itself does the "refuse if a touched file has uncommitted changes"
   check. Chosen by the user.

## Design

### Site kinds

A site record gains a kind: `clone` (today) or `local`. A local site stores the absolute path of
the folder the user picked, the repository root it belongs to, `Root` (the site's folder inside the
repository, for monorepos; ADR 0017), and the publish branch. It has no URL, no account, and no
clone in the data folder. Removing a local site from the device deletes only the app's own state
(its `refs/pressroom/*` refs and data-folder files), never the user's folder or branches.

### Adding a local site

Onboarding and "Add site" get a second path beside the host flow: **Open a folder**. The desktop
shell shows a folder picker. Core then:

- finds the repository that contains the folder (the folder or a parent holds `.git`, a directory
  or a linked-worktree file);
- sets `Root` to the folder's path relative to the repository root (empty when the user picked the
  root);
- sets the publish branch to the branch checked out at that moment, which the user can change in
  the add flow and later in Settings > General;
- refuses a bare repository, a detached HEAD at add time (asks the user to check out a branch), and
  a folder that is not in a repository;
- refuses repositories go-git can't use safely, with a message naming the reason: the reftable ref
  backend, `extensions.objectFormat=sha256`, and any `extensions.*` setting go-git doesn't
  support; also a shallow or partial checkout *(builder-check call)*;
- runs the same schema detection and site checks as a cloned site.

**Several sites in one repository** (two folders of a monorepo) are allowed. Every ref the app
keeps in the user's `.git` lives under a per-site namespace, `refs/pressroom/<siteID>/…`, so draft
names can't collide and "Remove from device" deletes only that site's refs. A local site and an
app-made clone of the same repository don't share a `.git`, so they don't interact.
*(Builder-check call.)* go-git writes only loose objects and refs under that namespace; it never
packs, prunes or rewrites the user's refs, so a `git gc` the user runs at the same time is safe.

### Reading

core opens the folder's repository with go-git through its object DB only (no worktree use in
core). The publish branch is `refs/heads/<branch>` in the user's repository, where a clone uses the
remote-tracking ref. This is the same move ADR 0041's device-only repositories make, so reads,
history, lists and schema run unchanged. The branch tip is re-read at the start of every operation;
nothing caches it across calls.

### Drafts

Draft tips live under the site's `refs/pressroom/<siteID>/…` namespace in the user's repository
(the same local-tip model as ADR 0032), never under `refs/heads/`, so `git branch` and the user's tools don't show them. There
is no synced/remote tip; `Sync` is a no-op for a local site. Saving a draft never touches the
working folder or the user's branch.

### Writing to the publish branch

Every write to the publish branch (Publish, direct save, settings, media, cross-post links) works
in two steps:

1. **Build** the commit in core with go-git, exactly as today: parent = the branch tip just read,
   tree built from it. The branch ref is not moved by core.
2. **Advance** through a new core interface, implemented by the desktop shell with system git:

   `Advance(repoDir, branch, from, to) error`

   - If `<branch>` is checked out in the folder: move it from `from` to `to` and update the changed
     files and the index, refusing if any file that differs between `from` and `to` has uncommitted
     changes. `git reset --keep <to>` does exactly this; before it, the shell checks that HEAD is
     still `<branch>` at `from`.
   - If the branch is checked out in a **different linked worktree** of the same repository:
     refuse with the reason ("main is open in ~/x; check out another branch there, or publish from
     it"). Moving it would leave that worktree's files behind. *(Builder-check call.)*
   - If no worktree has the branch checked out: move only the ref, with a compare-and-swap
     (`git update-ref refs/heads/<branch> <to> <from>`). The folder is untouched.
   - If the branch moved since core read it (`from` is stale, e.g. the user committed meanwhile):
     fail with a "branch moved" error; core rebuilds on the new tip and tries once more, the same
     way it retries on a host that moved (hard rule 4 in spirit).
   - Uncommitted changes in the way: fail with the list of paths. The app shows them ("Commit or
     stash these files, then publish again") and keeps the draft as it was.
   - Hooks are not run and the user's config is not changed. Commands run with the repository's
     own environment (so LFS filters and the user's `core.*` settings apply to the file update).

Held writes (ADR 0062) don't apply: with nothing to push, each publish-branch write is advanced at
once. "Push changes" and the Outbox's push step are hidden for local sites.

### Commits

Author and committer come from the site's git identity (ADR 0015) as today. If the site has none,
use the repository's own `user.name` / `user.email`, read by the shell. Commit messages are the
same as for a clone.

**Signing (user's decision).** go-git can't sign, and a user who signs (GPG or SSH) or whose host
requires signed commits would get unsigned commits their push later rejects. A local site has a
**Sign commits** setting (Settings > General), off by default; the add flow turns it on when the
repository has `commit.gpgsign=true` and says so. When it's on, the shell signs: core builds the
commit as above, then the shell re-creates it with the same tree, parents, author, committer and
message through `git commit-tree -S` (which uses the user's `gpg.format`, `user.signingkey` and
agent), and that signed commit is what `Advance` moves the branch to. Signing failures (no agent,
locked key) stop the write with git's message; nothing moves. Drafts are never signed: they never
leave the app.

### Cross-posting (user's decision)

A local publish is a local commit; the page goes live only when the user pushes. So for local sites
automatic cross-posting is off: a collection's "Always" rule acts as "Ask me", and Publish's
cross-post rows start unticked with a line saying the page isn't live until pushed. Posting by
hand (the Cross-post… dialog, the Outbox, Catch up) works as for any site. Standard.site documents
follow the same rule: written only when asked. Holding posts until the page is live is a later
idea, not v1.

### Status in the UI

A local site shows where it lives (the folder path, the branch) instead of a host and sync status.
Sync and deploy-status views that need a host are hidden or say "Pushing is done with your own
git". A badge or line on the site says it is a local folder.

### Errors the user can see

- Folder gone or moved: the site opens in an "unavailable" state with a way to pick the folder
  again.
- Branch deleted or renamed: ask to pick a branch.
- Detached HEAD or a rebase/merge in progress: writes are refused with the reason. Reads still work.
- `git` not found: local mode can't be added; say so in the add flow.

## Left to the builder

- Where the kind lives in `gitsync.Options` vs `core/api` (a flag, a second constructor, or a
  `Repo` with a custom main ref); the exact refs reused or added.
- The exact git commands and checks inside `Advance`, as long as they meet the rules above (no
  overwrite of uncommitted changes, compare-and-swap on the branch, no broken index).
- How the shell reads the repository's identity and detects `git`.
- Test shape: core tests against `internal/testgit`-style local repositories with a fake `Advance`;
  desktop tests of `Advance` against a temp repository with real `git` (skipped when `git` is
  missing).
- Whether a local site's "Remove from device" also offers to delete its draft refs (default: yes,
  it deletes them).
- An ADR for the decision (next number) and the `docs/plan.md` / ADR 0062 note update.
