# Local Checkout Mode Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Open a site from a folder already on disk: drafts in hidden refs in its `.git`, every
publish-branch write a commit on the user's branch with the folder's files updated by system git.

**Architecture:** `core/gitsync` gains a checkout kind of `Repo` (`OpenCheckout`): it reads the
user's object DB with go-git as today, keeps its refs under a per-site namespace, treats
`refs/heads/<branch>` as the publish branch, and hands the one branch-and-folder move to an
`Advancer`. `core/api` adds local sites (`AddLocalSite`, `ProbeLocalFolder`) and a `LocalGit`
interface the desktop shell implements with system `git` (`reset --keep`, `update-ref`,
`commit-tree -S`). The UI adds "Open a folder" and local-site status.

**Tech Stack:** Go 1.26, go-git v6 (pinned), Wails v3.1.0, React + TS (`ui/*`), vitest.

**Spec:** `docs/superpowers/specs/2026-11-24-local-checkout-design.md`

## Global Constraints

- `core/` stays cgo-free and OS-free: no `os/exec` in core; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` must pass.
- Core never uses a worktree: reads from the object DB, writes commits by building trees.
- The app's refs in the user's `.git` live only under `refs/pressroom/<siteID>/`; never under `refs/heads/` except the publish branch move done by `Advance`.
- Never overwrite an uncommitted change in the user's folder; never leave the branch moved without the files (or the reverse).
- No git hooks run; the user's git config is never written.
- No network in unit tests; desktop tests needing `git` skip when `exec.LookPath("git")` fails.
- No migrations: `sites.json` may gain fields; old files need not be read differently.
- API change ⇒ `pnpm bindings`, `ui/bridge`, `desktop/frontend/src/bridge/wails.ts`, `ui/app/test/support/fakeBridge.ts` in the same task.
- Local sites: no push, fetch or sync; automatic cross-posting off ("Always" acts as "Ask me"); Standard.site documents only when asked.
- "Sign commits" per local site, default = the repository's `commit.gpgsign`; drafts never signed.
- Refuse at add: bare repo, detached HEAD, shallow or partial clone, reftable (`extensions.refStorage`), `extensions.objectFormat=sha256`, any other `extensions.*` key go-git doesn't support, `git` missing.
- Run `pnpm format` before each commit; commit body references `M6`.

## Review Focus

1. **A folder path with spaces, quotes or non-ASCII** (`~/Sites/my blog/`): `git` must get it as an argv element, never through a shell. → test in Task 5.
2. **The user commits between the app's read and its publish**: the branch moved; the app rebuilds on the new tip once and the user's commit stays. → test in Task 2.
3. **An untracked file at a path the publish adds** (the user created `content/posts/new.md` but never committed it): refused like a dirty file, file untouched. → test in Task 5.
4. **A site in a subfolder of a monorepo** (`Root = apps/blog`): publish changes only files under it; other folders and their uncommitted edits are untouched. → test in Task 5.
5. **The folder was moved or deleted while the app was closed**: the site lists as unavailable with a way to pick the folder again; nothing crashes. → test in Task 3.

---

### Task 1: Per-site ref namespace in gitsync

All refs a `Repo` owns go through name helpers so a checkout can relocate them. No behaviour change
for clones.

**Files:**
- Modify: `core/gitsync/gitsync.go` (`Options`, `Repo`, `tracking`), `gitsync_local.go`, `gitsync_main.go`, `gitsync_device.go`, `gitsync_push.go`, `gitsync_draft.go`, `gitsync_remote.go`
- Test: `core/gitsync/gitsync_refs_internal_test.go` (new)

**Interfaces:**
- Produces (all on `*Repo`, unexported): `trackingRef(branch string) plumbing.ReferenceName` (clone: `refs/remotes/origin/<branch>`), `ownRef(suffix string) plumbing.ReferenceName` (clone: `refs/pressroom/<suffix>`; checkout: `refs/pressroom/<siteID>/<suffix>`). Every use of `localRefs`, `syncedRefs`, `mainRefs…`, `localHold`, `plumbing.NewRemoteReferenceName(remoteName, …)` goes through them.
- Produces: `Options.Checkout *Checkout` with `type Checkout struct { Namespace string; Advance Advancer }` (`Advancer` defined in Task 2; declare the field here with the type there).

- [ ] **Step 1:** Write `TestRefNamesClone` (clone opts: `ownRef("local/x")` = `refs/pressroom/local/x`, `trackingRef("main")` = `refs/remotes/origin/main`) and `TestRefNamesCheckout` (Namespace `"s1"`: `ownRef("local/x")` = `refs/pressroom/s1/local/x`, `trackingRef("main")` = `refs/heads/main`, `trackingRef("pressroom/drafts/posts/a")` = `refs/pressroom/s1/drafts/pressroom/drafts/posts/a`).
- [ ] **Step 2:** Run `go test ./core/gitsync -run TestRefNames` → FAIL (undefined).
- [ ] **Step 3:** Add the helpers and route every ref constant/use through them.
- [ ] **Step 4:** Run `go test ./core/gitsync/...` → all PASS (existing suite proves no change).
- [ ] **Step 5:** Commit `gitsync: route every ref through per-repo name helpers`.

### Task 2: `OpenCheckout` and the Advancer

**Files:**
- Create: `core/gitsync/gitsync_checkout.go`
- Modify: `core/gitsync/gitsync_push.go` (route to `pushCheckout`), `gitsync_remote.go` (`Fetch` no-op for checkouts)
- Test: `core/gitsync/gitsync_checkout_test.go`; helper `core/internal/testgit` gains `NewCheckout(t) (dir string, commit func(files map[string]string, msg string) string)` that makes a non-bare repo with go-git (no `git` binary).

**Interfaces:**
- Consumes: Task 1 helpers.
- Produces:
  ```go
  // Advancer moves the user's publish branch from `from` to `to` and updates the working folder.
  // It returns the commit the branch now points at (a signed copy of `to` when the shell signs).
  type Advancer interface {
      Advance(ctx context.Context, branch, from, to string) (string, error)
  }
  var ErrBranchMoved = errors.New("gitsync: the branch moved since it was read")
  func OpenCheckout(dir string, opts Options) (*Repo, error) // opts.URL == "", opts.Checkout != nil
  ```
  `OpenCheckout` uses `git.PlainOpenWithOptions(dir, &git.PlainOpenOptions{DetectDotGit: true, EnableDotGitCommonDir: true})` and reads objects only. Draft refs: plain CAS writes under the namespace (like `pushLocal`). Publish-branch ref: `pushCheckout` calls `Advance(branch, old, new)` instead of setting the ref; `ErrBranchMoved` from it is treated as the branch having moved (`ErrConflict` path), so `CommitToMain`/`Publish` re-read the tip, rebuild once, and try again. `HoldMain` must be false for checkouts (validate rejects true).

- [ ] **Step 1:** Write tests with a fake Advancer that applies `update-ref`-style CAS on `refs/heads/main` via go-git and records calls:
  - `TestCheckoutReadsBranchTip`: `MainRev()` == the checkout's `refs/heads/main`.
  - `TestCheckoutDraftsStayInNamespace`: `SaveDraft` creates only `refs/pressroom/s1/…` refs; `refs/heads/` unchanged; Advance not called.
  - `TestCheckoutPublishAdvances`: `Publish` of a draft → Advance called once with `from` = old tip, `to` = new commit whose parent is old tip; `MainRev()` == returned rev.
  - `TestCheckoutRetriesWhenBranchMoved` (Review Focus 2): the fake returns `ErrBranchMoved` once after a "user commit" moved the branch; the second call's `from` is the user's commit and the published file is present while the user's file is kept.
  - `TestCheckoutUsesReturnedRev`: fake returns a different hash (signed copy written with go-git); `MainRev()` equals it.
  - `TestCheckoutFetchIsNoop`, `TestOpenCheckoutRejectsHoldMain`.
- [ ] **Step 2:** `go test ./core/gitsync -run Checkout` → FAIL.
- [ ] **Step 3:** Implement `gitsync_checkout.go` and the push/fetch routing.
- [ ] **Step 4:** `go test ./core/gitsync/... && CGO_ENABLED=0 go build ./core/...` → PASS.
- [ ] **Step 5:** Commit `gitsync: open a user's checkout; publish through an Advancer`.

### Task 3: Local sites in core/api

**Files:**
- Create: `core/api/local_sites.go`, `core/api/local_git.go` (interface + types)
- Modify: `core/api/api_types.go` (`SiteSummary`), `api_helper.go` (`gitOptions`, open path at `:222`), `api.go` (`Options.LocalGit`; `Sync` no-op), `held.go` (`PushHeld` refuses for local), `site_remove.go`
- Test: `core/api/local_sites_test.go` with a fake `LocalGit` over `testgit.NewCheckout`

**Interfaces:**
- Consumes: `gitsync.OpenCheckout`, `gitsync.Advancer`, `gitsync.ErrBranchMoved`.
- Produces (bound API, JSON):
  ```go
  type LocalGit interface {
      Probe(ctx context.Context, folder string) (LocalFolder, error)
      Advance(ctx context.Context, req AdvanceRequest) (string, error)
  }
  type LocalFolder struct {
      RepoDir, Root, Branch string; Branches []string
      Detached, Bare, Shallow, InProgress bool  // InProgress: rebase/merge/cherry-pick
      Unsupported []string                      // e.g. "extensions.objectFormat=sha256"
      Signing bool; Name, Email string          // commit.gpgsign, user.name, user.email
      Worktrees []LocalWorktree                 // {Dir, Branch}
  }
  type AdvanceRequest struct { RepoDir, Branch, From, To string; Sign bool }
  type LocalDirtyError struct { Paths []string }          // Error(): "uncommitted changes in: a, b"
  type LocalBranchElsewhereError struct { Branch, Worktree string }
  var ErrLocalBranchMoved, ErrLocalGitMissing, ErrLocalBusy, ErrLocalBranchGone error // Busy: rebase/merge in progress or detached HEAD at write time
  // SiteSummary gains:
  Kind string `json:"kind,omitempty"`        // "" (clone) | "local"
  Folder string `json:"folder,omitempty"`     // what the user picked
  RepoDir string `json:"repoDir,omitempty"`
  SignCommits bool `json:"signCommits,omitempty"`
  Unavailable string `json:"unavailable,omitempty"` // set on load when Folder is gone; not saved
  // Service:
  func (s *Service) ProbeLocalFolder(ctx context.Context, folder string) (LocalFolder, error)
  func (s *Service) AddLocalSite(ctx context.Context, folder, branch string, signCommits bool) (SiteSummary, error)
  func (s *Service) SetSiteSignCommits(siteID string, on bool) error
  func (s *Service) RelocateLocalSite(ctx context.Context, siteID, folder string) (SiteSummary, error)
  func (s *Service) SetLocalSiteBranch(siteID, branch string) error // the branch must exist
  ```
  The adapter passed as `gitsync.Advancer` maps `ErrLocalBranchMoved` → `gitsync.ErrBranchMoved`. `gitOptions` for local: `URL ""`, `HoldMain false`, `Checkout{Namespace: siteID, Advance: adapter}`. Identity: the site's git identity, else `LocalFolder.Name/Email`. `RemoveSite` on a local site deletes `refs/pressroom/<siteID>/` refs (via a new `gitsync.(*Repo).DropNamespace() error`) and the site record; never the folder.

- [ ] **Step 1:** Write tests:
  - `TestAddLocalSiteRefusals` (table): bare, detached, shallow, in-progress, `Unsupported` non-empty, `LocalGit` nil (`ErrLocalGitMissing`) → each an error naming the reason; nothing saved.
  - `TestAddLocalSiteSubfolder`: Probe returns `Root: "apps/blog"` → site `Root` = `apps/blog`, entries listed from it.
  - `TestAddLocalSiteSignDefault`: `signCommits` arg is saved; `ProbeLocalFolder` reports `Signing: true` for the UI default.
  - `TestLocalSitePublishAdvances`: publish → fake `Advance` got `Sign` = site's `SignCommits`, `RepoDir`, `Branch`.
  - `TestLocalSiteDirtyIsReported`: fake returns `&LocalDirtyError{Paths: ["content/posts/a.md"]}` → publish error `errors.As` it; draft still exists.
  - `TestLocalSiteSyncAndPushHeldAreNoops`.
  - `TestRemoveLocalSiteDropsOnlyItsRefs`: two local sites on one repo; removing one leaves the other's refs and `refs/heads/*`.
  - `TestLocalSiteBranchGone`: the publish branch deleted in the repo → reads return `ErrLocalBranchGone`; `SetLocalSiteBranch` to another branch recovers.
  - `TestLocalSiteFolderGone` (Review Focus 5): `Folder` deleted before `New` → `ListSites` shows it with `Unavailable` set; `RelocateLocalSite` to a new path clears it.
- [ ] **Step 2:** `go test ./core/api -run Local` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./core/api/... && go vet ./core/...` → PASS.
- [ ] **Step 5:** `pnpm bindings`; add the new calls and fields to `ui/bridge` (`types/sites.ts`, `bridge.ts`), `wails.ts`, `fakeBridge.ts` (fake keeps local sites in memory; `addLocalSite` accepts any folder starting with `/`); `pnpm typecheck` → clean. Commit `api: add local sites over a LocalGit the shell implements`.

### Task 4: No automatic cross-posting for local sites

**Files:**
- Modify: `core/api/crosspost.go` (`crossState` destinations), `core/api/atproto_documents.go` (Standard.site on publish), `core/api/outbox_plan.go` if it reads rules separately
- Test: `core/api/local_crosspost_test.go`

**Interfaces:**
- Consumes: `SiteSummary.Kind == "local"`.
- Produces: in `crossState`, a local site's `schema.FediversePostAuto` destinations report `Mode = schema.FediversePostExplicit` plus `LiveOnPush bool` (`json:"liveOnPush,omitempty"`) on the destination status so the UI can say why.

- [ ] **Step 1:** Tests: `TestLocalPublishDoesNotAutoPost` (collection rule auto for Bluesky fake → publish makes no post; Outbox empty); `TestLocalPublishPostsWhenAsked` (`CrosspostAsk: ["bluesky"]` → posted); `TestLocalPublishNoStandardSiteUnlessAsked`.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement. **Step 4:** `go test ./core/api -run 'Local|Crosspost|Outbox'` → PASS.
- [ ] **Step 5:** `pnpm bindings`, update bridge type for `liveOnPush`; commit `api: local sites cross-post only when asked`.

### Task 5: System-git `LocalGit` in the desktop shell

**Files:**
- Create: `desktop/platform/localgit.go`, `desktop/platform/localgit_test.go`
- Modify: `desktop/main.go` (pass `LocalGit: platform.NewLocalGit()` in `api.Options`)

**Interfaces:**
- Consumes: `api.LocalGit`, `api.LocalFolder`, `api.AdvanceRequest`, the error types from Task 3.
- Produces: `func NewLocalGit() api.LocalGit` (returns nil-equivalent erroring `ErrLocalGitMissing` when `git` isn't on PATH).
  - Every command: `exec.CommandContext(ctx, git, "-C", dir, args...)`, env adds `GIT_TERMINAL_PROMPT=0`, `-c core.hooksPath=/dev/null` (NUL on Windows) so no hooks run.
  - `Probe`: `rev-parse --show-toplevel --git-dir --is-bare-repository --is-shallow-repository --abbrev-ref HEAD --show-prefix`, `config --get-regexp '^extensions\.'`, `config --get commit.gpgsign|user.name|user.email`, `for-each-ref refs/heads`, `worktree list --porcelain`, in-progress = existence of `rebase-merge`, `rebase-apply`, `MERGE_HEAD`, `CHERRY_PICK_HEAD` in the git dir. Unsupported = every `extensions.*` key except `noop`, `preciousobjects` and `worktreeconfig`.
  - `Advance`: if `Sign`, `to = commit-tree -S <to^{tree}> -p <parents…>` with author/committer from `to` (`GIT_AUTHOR_*`/`GIT_COMMITTER_*` env from `log -1 --format`), message on stdin. Then by worktree: branch checked out in `RepoDir`'s worktree → refuse with `ErrLocalBusy` when a rebase/merge/cherry-pick is in progress; verify `rev-parse HEAD` == From and `symbolic-ref HEAD` == `refs/heads/<Branch>` (else `ErrLocalBranchMoved`), then `reset --keep <to>`; parse its refusal into `LocalDirtyError` with the paths git lists. Checked out in another worktree → `LocalBranchElsewhereError`. Not checked out → `update-ref refs/heads/<Branch> <to> <From>` (failure → `ErrLocalBranchMoved`).

- [ ] **Step 1:** Tests (temp repos with real `git`; `t.Skip` if missing), each folder under `t.TempDir()/"my blog é"` (Review Focus 1):
  - `TestAdvanceFastForwardsFilesAndIndex`: after Advance, file content in folder = commit's; `git status --porcelain` empty.
  - `TestAdvanceRefusesDirtyTouchedFile`: edit `a.md` uncommitted, commit changes `a.md` → `LocalDirtyError{Paths:["a.md"]}`; folder and HEAD unchanged.
  - `TestAdvanceRefusesUntrackedAtNewPath` (Review Focus 3).
  - `TestAdvanceKeepsDirtyUntouchedFile`: uncommitted edit to `b.md`, commit changes `a.md` → succeeds; `b.md` edit kept.
  - `TestAdvanceSubfolderOnly` (Review Focus 4): uncommitted edit in `apps/other/x.md`, commit under `apps/blog/` → succeeds, edit kept.
  - `TestAdvanceBranchMoved`, `TestAdvanceOtherBranchCheckedOut` (ref moved, folder untouched), `TestAdvanceBranchInOtherWorktree`.
  - `TestAdvanceSigns`: repo configured with `gpg.format=ssh`, `user.signingkey` = a key generated with `ssh-keygen -t ed25519 -N ''` in the temp dir (skip if `ssh-keygen` missing); result commit verifies with `git verify-commit` using an `allowedSignersFile`.
  - `TestAdvanceRefusesDuringMerge`: `MERGE_HEAD` present → `ErrLocalBusy`, nothing moved.
  - `TestAdvanceRunsNoHooks`: a `post-checkout` hook that writes a file → file absent.
  - `TestProbe` table: bare, detached, shallow (`clone --depth 1 file://…`), subfolder prefix, `extensions.objectFormat=sha256` (`init --object-format=sha256`; skip if unsupported), in-progress merge.
- [ ] **Step 2:** `cd desktop && go test ./platform -run 'Advance|Probe'` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** Run → PASS; `go vet ./desktop/...` clean.
- [ ] **Step 5:** Commit `desktop: system git for local sites (reset --keep, update-ref, signing)`.

### Task 6: UI — open a folder, local-site status, sign setting

**Files:**
- Modify: `ui/bridge/src/bridge.ts` (`pickFolder(): Promise<string | null>`), `desktop/frontend/src/bridge/wails.ts` (Wails v3 `Dialogs.OpenFile({ CanChooseDirectories: true, CanChooseFiles: false })`), `ui/app/src/onboarding/` (add-site chooser + new `LocalFolderStep.tsx`), `ui/app/src/settings/` General tab (folder, branch, Sign commits toggle via `Seg`/checkbox, Relocate), sync/held UI (hide Sync, Push changes, Outbox push for `kind === "local"`), `ui/app/src/crosspost/` publish rows (`liveOnPush` note), publish error display for `LocalDirtyError`
- Test: `ui/app/test/onboarding/LocalFolder.test.tsx`, `ui/app/test/settings/LocalSite.test.tsx`, additions in `ui/app/test/flows/`

**Interfaces:**
- Consumes: Task 3/4 bridge calls and fields.
- Produces copy (exact): add-site option **"Open a folder"** with sub "A site you already have on this computer. No account needed."; dirty error **"These files have changes you haven't committed: {paths}. Commit or stash them, then publish again."**; cross-post note **"Not live until you push. Post when it is."**; site status line **"Local folder · {folder} · {branch}"**; unavailable **"The folder {folder} isn't there any more."** with button **"Choose the folder"**; branch gone **"The branch {branch} isn't in this repository any more. Pick a branch."**; busy **"Finish the rebase or merge in your folder, then publish again."**; signing toggle label **"Sign commits"** with help **"Signs the app's commits with your git signing key (GPG or SSH)."**

- [ ] **Step 1:** Tests: choosing "Open a folder" → fake `pickFolder` returns `/Users/me/blog` → probe shown (branch select prefilled, Sign commits ticked when `signing`), Add → site appears with the status line; probe refusal reasons render as an alert; local site hides Sync/Push changes; publish dirty error shows the exact copy; unavailable site shows the button and relocates.
- [ ] **Step 2:** `pnpm test:ui -- LocalFolder LocalSite` → FAIL. **Step 3:** Implement. **Step 4:** `pnpm typecheck && pnpm test:ui` → PASS.
- [ ] **Step 5:** Commit `ui: open a site from a folder; local-site status and signing`.

### Task 7: Docs

**Files:** Create `docs/adr/0063-local-checkout-mode.md`; modify `docs/plan.md` §2 line 77, ADR 0062 (note superseded), `AGENTS.md` (§3 rows for `core/gitsync/gitsync_checkout.go`, `desktop/platform/localgit.go`; §7 one sentence).

- [ ] **Step 1:** Write the ADR (context, decision = hybrid, refs namespace, Advance contract, signing, cross-post rule, refusals, consequences).
- [ ] **Step 2:** Full check: `go vet ./core/... ./desktop/... && go test ./core/... ./desktop/... && CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/ && pnpm typecheck && pnpm test:ui && pnpm format:check` → all pass.
- [ ] **Step 3:** Commit `docs: ADR 0063 local checkout mode`.
