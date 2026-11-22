# Held changes on the publish branch: one push, one build

Date: 2026-11-22. Milestone: M6. Becomes ADR 0062 when built.

## Why

Most sites have CI/CD on the publish branch (GitHub Actions, Cloudflare Pages, Netlify). Every direct write to that branch is pushed at once today (`CommitToMain` → `pushLoop`), and every push starts a build. Fixing typos in three published posts and changing one SEO setting means four pushes, four builds, and only the last one matters. CI runs once per **push**, not per commit, so the fix is to send those writes in fewer pushes, chosen by the user.

A "local checkout mode" (system git on a folder the user already has) was considered and dropped: the only real need behind it was avoiding the builds, and it would add a second, desktop-only git path.

## Goals

- Direct writes to a site's publish branch commit **locally** and wait ("held").
- They go to the host only when the user says so: **Push changes** from a pill, or as part of a **Publish** (one push carries the draft's squash commit and everything held, so one build).
- Held writes work offline, closing the gap where `SaveDirect` and settings saves fail with no connection.
- The user can see what's waiting and throw it away.

## Non-goals

- Background Sync does not push the publish branch. It keeps pushing draft branches only (ADR 0032).
- No per-site "push at once" setting (option C). Add only if asked.
- No squashing: held commits are pushed as they are, one push.
- Library and Reader repositories are unchanged (no CI; they keep immediate writes).
- No local checkout mode.

## Anti-goals

- A held change silently lost (app quit, site removed, another device pushed meanwhile).
- A held change overwriting something another device pushed.
- A build started by anything other than Push changes or Publish.

## Approaches considered

- **A. Held writes go out with background Sync.** Fewer builds but not under the user's control; a long session still starts several. Rejected.
- **B. Held until the user pushes or publishes (chosen).** One build per decision; matches "Publish is the one deliberate write to the host."
- **C. B plus a per-site push-immediately toggle.** Two modes to test and explain for no current user. Deferred.

## Design

### Which writes are held

Every `CommitToMain` on a **site** repository: `SaveDirect`, collections, feed, SEO, media config, media upload/replace/edit commits, deploy marker on/off, destination config files (`.pressroom/*.yml`: atproto, bluesky, fediverse, micropub, devto), and the URI/record writes after a cross-post or Standard.site document (`bluesky_post`, `fediverse_post`, `micropub_post`, `devto_post`, `atproto_documents`). The network side effects of those calls (posting to Bluesky, uploading to object storage) still happen at once; only the git commit waits.

Library and Reader repos keep today's behaviour. Decided by an option on the repo (below), not per call.

### gitsync

- `Options.HoldMain bool`. Set for site repos, off for Library/Reader.
- **Local tip for the publish branch**, same scheme as draft tips (ADR 0032, `gitsync_local.go`): `refs/pressroom/local/<branch>` plus the remote tip it was built on in `refs/pressroom/synced/<branch>`. The local tip is always a descendant of that synced tip.
- `CommitToMain` with `HoldMain`: no network. Commits on the effective tip (local if present, else tracking), checking `Change.Base` against it with `checkUnchanged` as now. Without `HoldMain`: unchanged.
- `MainRev` returns the **effective** tip, so every reader (entries, schema, settings screens, `GetPublished`) sees held changes. Add `RemoteMainRev` for the few places that need what's on the host (deploy status, history).
- New drafts start from the effective tip. A draft whose base is a held commit is fine: publishing it pushes the held chain too.
- `HeldMain() ([]HeldCommit, error)`: commits between synced and local tip, oldest first (hash, message, paths, author, time).
- `PushMain(ctx)`: one fetch, then:
  - host tip still equals the synced tip → fast-forward push of the local tip with a lease on that tip.
  - host moved → **replay** each held commit's changed paths onto the new host tip, in order, refusing if a path changed on the host too (same rule as `CommitToMain` today). No path overlap → push the replayed chain. Overlap → `ConflictError` naming the paths; nothing is pushed, held commits are kept.
  - after success: local and synced refs dropped (the tracking ref is now the tip).
- `Publish*`: builds the squash commit on the **effective** main tip, so the push carries held commits plus the publish commit, leased as above (with the same replay when the host moved). After success, the held refs are dropped along with the draft's local tip.
- `DiscardHeld(all bool, hash string)`: drop all held commits (reset local to synced), or drop one by replaying the others without it; refuse to drop one when a later held commit touches the same paths.
- `DetachRemote`/remove site: held commits count as unsynced work in the existing warning (`QueueCount`).

### Deploy marker (ADR 0050)

The marker token must change once per push, not per commit. `SaveDirect` stops writing it. `PushMain` adds a fresh token to the **last** held commit before pushing (amending it; it was never pushed, so that's safe). Publish already writes one in its squash commit. Deploy status then tracks the push, which is the build.

### API (`core/api`)

- `ListHeld(siteID) []HeldChange` — `{rev, message, paths, at}` plus a friendly label per path where we know it (entry title, "SEO settings").
- `PushHeld(siteID) PushHeldResult` — calls `PushMain`; returns new rev and deploy-status hook as Publish does. Offline → `ErrOffline`, nothing changes. Conflict → tagged conflict as today.
- `DiscardHeld(siteID, rev | "all")`.
- `SiteSummary.held int` for the pill.
- `PublishResult` gains `pushedHeld int` so the screen can say "and 3 other changes".
- `ListQueue`/`QueueCount` include one row "N changes waiting to push" so the existing remove-site and quit warnings cover it.
- Offline Publish requests (ADR 0032) carry held commits when they run, the same way.
- Run `pnpm bindings`; update `ui/bridge`, `desktop/frontend/src/bridge/wails.ts` and the fake bridge in the same change (hard rule 8).

### Interface (`ui/app`, functional, not final UI)

- A **"Push changes (N)"** pill in the site toolbar when N > 0. Opens a dialog: list of held changes (message, what they touch, when), Discard per row and Discard all (asks first), and **Push** ("Starts one build"). Offline: Push disabled with the usual offline note.
- After a direct save or settings save: a toast "Saved. Not on your site yet — Push changes when you're ready."
- The Publish review lists held changes that will go with it ("Also pushes 3 waiting changes").
- On quit (and when removing the site) with held changes: a nudge, "3 changes haven't been pushed to your site", with Push / Keep for later.
- Wording avoids "commit"; uses "waiting", "push", "on your site".
- Command palette: "Push changes" via `useCommands`.

### Tests

- gitsync with `testgit`: held commit is local only; MainRev sees it; PushMain fast-forward is one push; host moved without overlap → replay and push; with overlap → conflict, nothing pushed; Publish carries held commits in one push; DiscardHeld one/all; HoldMain off keeps old behaviour.
- Count pushes in `testgit` to assert "one push" directly.
- api: settings save offline succeeds and is held; deploy marker written once per push.
- ui: pill, dialog, toast, publish review line, against the fake bridge.

### Quiet held writes (cross-post links)

The URI/record writes after a cross-post or Standard.site document (`bluesky_post`, `fediverse_post`, `micropub_post`, `devto_post`, `atproto_documents`) are held **quietly**: `Change.Quiet` marks the commit, `HeldMain` reports it, but `SiteSummary.held` (the pill count), the quit nudge and the remove-site warning ignore quiet-only held work. Quiet commits go out with the next Push changes or Publish. Consequence: the link shows on the live site one publish late; no extra build ever. `ListHeld` shows them in the dialog under "Also waiting (links to your posts)". The remove-site warning does count them (data loss), the pill does not.

### Resolving a clash

When `PushMain` or Publish finds a held commit whose paths also changed on the host, the held commit is `blocked: changed elsewhere` (`HeldChange.blocked`, conflicting paths listed). Nothing is pushed. The dialog offers, per blocked change, the draft pattern (ADR 0032):

- **Keep mine**: `ResolveHeld(siteID, rev, "mine")` re-applies the held commit's files on top of the host tip (overwriting the host's version of those paths) as a new held commit; next push sends it.
- **Use theirs**: `ResolveHeld(siteID, rev, "theirs")` drops that held commit.

Publish with a blocked held change fails with the same tagged conflict and the review points to the Push changes dialog.

### Rewritten held commits and drafts

Replay, the deploy-marker amend and discarding one held commit all give held commits new hashes. gitsync keeps a map of old → new hashes (`refs/pressroom/heldmap` note, or a small file in the repo dir; builder's choice) until those commits reach the host, and `draftMeta` resolves a draft's base through it. A draft whose base held commit was discarded resolves to the commit before it; its own files are unchanged, so it still publishes.

### Offline publish requests

A publish request recorded offline stores the held tip at request time. When it runs, it carries held commits up to that tip only; anything held later keeps waiting. (If later held commits sit on top, the request pushes the prefix chain; held work after it is replayed onto the new tip locally.)

### Namespaces

The publish branch's local and synced refs live under `refs/pressroom/main/` (not `refs/pressroom/local/`), so `localDrafts`/`PushDrafts` and background Sync can never pick them up. Every `MainRev` call site (~50) is audited: ones that need the host tip (deploy status, history, `CheckFeedLive`) switch to `RemoteMainRev`.

## Decided by the user

- Batch writes instead of a local checkout mode.
- Option B: held until Push changes or Publish; Sync doesn't push them.
- Cross-post link writes are held quietly (no pill, no extra build).
- Clashes resolve with Keep mine / Use theirs per held change.

## My calls (correct any)

- All site `CommitToMain` writes are held, including post-cross-post URI writes; Library/Reader excluded.
- No squashing; replay onto a moved host tip with path-overlap conflicts.
- Deploy marker moves from per-save to per-push.
- Quit nudge, not a forced push.
- Publish fails on a blocked held change rather than publishing partially.
- Old → new hash map so drafts survive rewritten held commits.
- Offline publish requests carry only what was held when they were made.
- Separate `refs/pressroom/main/` namespace; audit `MainRev` callers.

## Left to the builder

File layout within `gitsync`, the replay helper's shape, exact labels per path, dialog layout, test names.
