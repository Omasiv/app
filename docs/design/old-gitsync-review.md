# Review: the old git layer (`core/gitsync`)

Read-only review of `~/Projects/pressroom`, for designing the new `repo` package. Paths are relative to the repo root. No code here on purpose.

## What it is

One package, `core/gitsync`: about 4,200 lines of code plus 4,600 lines of tests, 18 source files, one exported `Repo` type with ~45 exported methods. go-git v6 beta, wrapped so nothing else imports go-git. ~70 files in `core/api` call it.

The core idea (ADR 0002, 0003) is good and unusual: **a bare, depth-1, partial clone with no worktree.** Files are read straight from the object database (`gitsync_fs.go` exposes any revision as an `fs.FS`), and commits are built by editing trees in memory (`gitsync_tree.go`: `writeBlobs`, `editTree`, `commitOn`). No checkout, no index, no merge engine.

## How it handled each area

**Clone / open / status.** `Clone` (`gitsync.go:163`) is bare, `Depth: 1`, `SingleBranch`, `NoTags`, with a blob filter (`BlobLimit`, 0 = omit all blobs). It then fetches the publish branch plus every draft branch with `Prune` and `Force`. `Open` (`gitsync_open.go`) reopens with no network and refuses if `origin` no longer matches `Options.URL`. There is no "status" in the git sense (no worktree, so nothing is dirty). Status is derived per draft instead: `ListDrafts` returns `Pending` (unsynced saves), `Blocked` (reason string) and `Remote` vs `Rev` (`gitsync_draft.go:521`).

**Commit and author identity.** `Author{Name, Email, When}` is passed in on every `Change`. gitsync never decides who you are. The app does (`core/api/content_save.go:467`, `hostAuthor`): GitHub/GitLab noreply addresses from the account's remote ID, otherwise `username@host`, with an optional per-identity override (ADR 0015). Local-checkout sites use the repo's `user.name`/`user.email` and can sign via system `git commit-tree -S` (ADR 0063).

**Fetch / pull / push, ahead / behind.** There is no "pull". `Fetch` updates tracking refs only. Every push goes through a hand-written receive-pack client (`gitsync_push.go:79`) that sends each ref with the old hash it was built on: a real `--force-with-lease`, including "must not exist yet", in one atomic push. ADR 0005 explains why: go-git beta's `Remote.Push` can't express that, and its fast-forward check is wrong in shallow clones. `pushLoop` retries fetch → rebuild → push up to 3 times when a lease fails. Ahead/behind is not counted in commits. "Ahead" is `Pending` (local tip ≠ remote tip). "Behind" is `DraftBehind` (`gitsync_draft.go:617`): did the publish branch change any path this draft touches since it started?

**Conflicts.** It **never merges**. Every write checks the specific paths it touches (`checkUnchanged`, `gitsync_push.go:189`); if any changed upstream it returns `*ConflictError` with a `Kind` (`stale`, `path`, `exists`, `held`) and the path. If upstream changed *other* paths, the write is silently replayed on the new tip. Resolution is "pick a whole version": `KeepMine`, `RestartDraft`, `ResetDraft`, `ResolveHeld(rev, "mine"|"theirs")` (ADR 0013, 0032, 0062).

**Draft branches.** Each draft is a branch `<prefix>/drafts/<name>`. Every draft commit carries trailers `Draft-Base:` and `Draft-Touched:` (ADR 0005), so publish works from a depth-1 clone without walking history. Saves are local only (ADR 0032): two tips per draft, a local ref under the app's own namespace plus the fetched tracking ref, and `PushDrafts` fast-forwards later. `Publish` squashes the touched files onto the latest publish branch and deletes the draft branch in the same atomic push.

**File history.** Not in gitsync. Clones are depth 1, so `core/api/history.go` asks the GitHub/GitLab REST API (`core/hosts/github_history.go`) and returns "not supported" for other hosts. Old file versions are fetched by hash at depth 1 (`FetchFile`, `ensureCommit`).

**Auth / credentials.** The best part. `Options.Credentials` is a `func(ctx) (Credential, error)` called once per network operation, never cached, so a refreshed token just works (`gitsync_auth.go`, ADR 0009). HTTP basic only, sent only to the URL's origin, so a redirect drops it and gets its own `ErrRedirected`. The token is scrubbed from every error message. 401/403 map to `ErrAuth`, 404 to `ErrRepoNotFound`. The host-specific username (`x-access-token`, `oauth2`, ...) lives in `core/hosts`, not here. No SSH.

**Shallow clones.** Always depth 1 plus partial. The cost shows up everywhere: hand-rolled push, fetching base commits by hash, history needing a host API, and local-checkout mode refusing shallow repos.

**Progress reporting.** Essentially none. go-git's `Progress` writer is never set. `core/api/clone_progress.go` reports lifecycle phases only ("no percentages").

**API shape.** One concrete struct, no interfaces. Construction modes are flags on one `Options` (`URL == ""` means device-only, `Checkout != nil` means user's folder, `HoldMain`, `SquashSaves`), and `push` branches on them (`gitsync_push.go:80`). Vocabulary is product terms, not git: `SaveDraft`, `Publish`, `DiscardDraft`, `KeepMine`, `HeldMain`, `PushMain`. Errors are sentinels plus one typed `ConflictError`.

## Worth keeping

1. **The credentials callback** and everything around it: per-operation, origin-only, scrubbed errors, distinct `ErrAuth` / `ErrRedirected` / `ErrRepoNotFound`. Small and correct.
2. **Leased atomic pushes.** "Every ref update states what it expects to replace" is the rule that makes multi-device sync safe without a server. Keep the rule; check whether a current go-git release can now express it before you hand-roll receive-pack again.
3. **Path-scoped conflict checks instead of merges.** For a writing app this is the right call and very little code.
4. **Draft metadata in commit trailers.** Lets the branch describe itself; survives app reinstalls and other devices.
5. **Local-first saves**: commit locally, sync later, the local clone *is* the queue (ADR 0032). The cleanest idea in the whole layer.
6. **Reading a revision as `fs.FS`.** One idiomatic interface instead of many read methods. (Note gomobile can't export `fs.FS`, so this stays Go-internal.)
7. **The in-process test git server** (`core/internal/testgit`): real `git http-backend` behind `httptest`, auth included. Copy this idea first; it's why the old layer could be trusted at all.

## Weak or overbuilt

1. **One god type with mode flags.** Clone, device-only, local checkout, held-main and squash-saves are all branches inside one `Repo`. Each mode doubles the paths in `push`, `fetch` and `MainRev`. Pick one mode for v1 (probably a normal clone) and let the others be separate types later, if ever.
2. **Held publish branch** (ADR 0062, `gitsync_main.go` ~700 lines + `gitsync_main_paths.go` + `gitsync_transition.go`). Local rebases on every fetch, a hash-rewrite map under `refs/omasiv/main/map/`, a crash-recovery journal. All to save CI builds. It's the single biggest chunk of complexity and the most likely to be wrong.
3. **Depth 1 everywhere.** It bought small clones but cost history (needs a host API), forced the hand-written push, and complicates base lookups. For a personal-site repo, a full or `blob:none` clone with full history is probably cheaper overall. Decide this first; it changes the rest.
4. **Business logic in git trailers and refs.** `Quiet` commits, `DraftHasMessage` scanning up to 100k commits for a marker, deploy markers. Product state leaking into the git layer.
5. **Several overlapping recovery paths** for the same "two devices disagree" situation: `KeepMine`, `RestartDraft`, `ResetDraft`, `ResolveHeld`, `ResolveMainFiles`, `DiscardHeld`. One rule ("choose mine or theirs per path") could cover them.
6. **Product vocabulary in the git layer.** `Publish` and `Draft` make the package impossible to reuse or reason about as git. A thin git-terms layer underneath a product layer would separate "is this correct git" from "is this the right UX".
7. **Errors cross the bridge as text tags** (`[conflict:<kind>:<path>]`, ADR 0013). With gomobile you can export typed errors or a code field; worth designing that in from the start.
8. **No progress at all.** go-git takes a `Progress io.Writer` (sideband) on clone/fetch/push; parsing it is crude but better than a spinner, especially on iOS.

## Questions to settle before writing `repo`

- Clone depth: full, `blob:none`, or depth 1? (Decides history and push.)
- Is there a draft concept at the git level, or only branches?
- Merge-free with path conflicts, as before, or try go-git's merge support in current releases?
- One type, or a small git-terms core plus a product layer on top?
- What must cross gomobile (only basic types, structs, and interfaces with simple methods)? That shapes the API more than anything above.
