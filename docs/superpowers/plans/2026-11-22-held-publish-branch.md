# Held Publish-Branch Changes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Direct writes to a site's publish branch commit locally and go to the host only on Push changes or Publish, one push (one CI build) each.

**Architecture:** `core/gitsync` gains a local tip for the publish branch (like draft tips, ADR 0032) under `refs/pressroom/main/`, enabled by `Options.HoldMain`. `CommitToMain` becomes local when held; `PushMain` and `Publish*` send the held chain in one leased push, replaying onto a moved host tip with path-overlap conflicts. `core/api` exposes `ListHeld`/`PushHeld`/`DiscardHeld`/`ResolveHeld`; `ui/app` adds a pill + dialog.

**Tech Stack:** Go 1.26, go-git v6, `core/internal/testgit`; React/TS, vitest, fake bridge.

**Spec:** `docs/superpowers/specs/2026-11-22-held-publish-branch-design.md`

## Global Constraints

- `core/` stays cgo-free and OS-free; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` must pass.
- No network in unit tests: `testgit` only.
- Always fetch and compare before pushing (hard rule 4); every push leases each ref.
- API change: `pnpm bindings`, `ui/bridge`, `desktop/frontend/src/bridge/wails.ts`, fake bridge in the same change.
- Library and Reader repos: `HoldMain` false, behaviour unchanged.
- Sync (`PushDrafts`) never pushes the publish branch.
- User-facing copy avoids "commit"; uses "waiting", "push", "on your site". Codename not added to strings.
- No migrations/fallbacks (no user data yet).
- Commits reference M6; `pnpm format` before each commit; branch `m6/held-main`.

## Review Focus

1. Quit/remove site with held work → warning counts held commits (including quiet ones for remove-site); nothing silently dropped. Test in Task 5.
2. App restart with held commits → still listed and pushable (refs persist on disk). Test in Task 1 (`Open` again).
3. Publish while host moved and held commits don't overlap → one push containing replayed held + publish commit. Test in Task 3.
4. Held edit then a new draft from that entry, then a push replays the held commit → draft still publishes (hash map). Test in Task 3.
5. Offline `SaveDirect`/settings save → succeeds, held; offline `PushHeld` → `ErrOffline`, held unchanged. Test in Task 4.

---

### Task 1: Held commits on the publish branch (gitsync core)

**Files:**
- Create: `core/gitsync/gitsync_main.go`, `core/gitsync/gitsync_main_test.go`
- Modify: `core/gitsync/gitsync.go` (`Options.HoldMain`, `Change.Quiet`, `CommitToMain`, `MainRev`), `core/internal/testgit/testgit.go` (push counter)

**Interfaces:**
- Produces:
  - `Options.HoldMain bool`; `Change.Quiet bool` (recorded as a `Pressroom-Quiet: 1` trailer in the commit message).
  - `func (r *Repo) MainRev() (string, error)` — effective tip (local if held work exists).
  - `func (r *Repo) RemoteMainRev() (string, error)` — tracking tip (old `MainRev`).
  - `type HeldCommit struct { Rev, Message string; Paths []string; Author Author; At time.Time; Quiet bool; Blocked []string }`
  - `func (r *Repo) HeldMain() ([]HeldCommit, error)` — oldest first.
  - refs: `refs/pressroom/main/local`, `refs/pressroom/main/synced`.
  - `func (s *Server) Pushes() int` in testgit (count of receive-pack POSTs).

- [ ] **Step 1: Write failing tests** in `gitsync_main_test.go` (use `seed`/`device` helpers; open the device with `HoldMain: true`):
  - `TestHeldCommitIsLocalOnly`: `CommitToMain` makes 0 requests (`s.Requests()` unchanged); server branch tip unchanged; `MainRev()` != `RemoteMainRev()`; `ReadFile(MainRev, path)` returns new content.
  - `TestHeldCommitsSurviveReopen`: two held commits, `gitsync.Open` the same dir again → `HeldMain()` has 2 entries, oldest first, messages match.
  - `TestHeldCommitChecksBase`: second `CommitToMain` with stale `Base` touching the same path → `ErrConflict`.
  - `TestQuietIsReported`: `Change{Quiet: true}` → `HeldMain()[0].Quiet == true`.
  - `TestHoldMainOffPushesAtOnce`: `HoldMain: false` → one push, `HeldMain()` empty.
  - `TestPushDraftsIgnoresHeldMain`: held commit + pending draft → `PushDrafts` pushes the draft only; server publish branch unchanged.
- [ ] **Step 2:** `go test ./core/gitsync -run 'Held|HoldMain|IgnoresHeld' -v` → FAIL (undefined).
- [ ] **Step 3: Implement.** Reuse `setRef`/`removeRef` from `gitsync_local.go`; local and synced refs set together on the first held commit (synced = tracking tip at that moment). `CommitToMain` with `HoldMain`: build on effective tip with `checkUnchanged(Base, effective, paths)`, no `pushLoop`. `HeldMain` walks parents from local to synced, paths via tree diff.
- [ ] **Step 4:** Same command → PASS; `go test ./core/gitsync` → PASS.
- [ ] **Step 5:** Commit `Hold publish-branch commits locally in gitsync`.

### Task 2: PushMain, replay, discard, resolve

**Files:**
- Modify: `core/gitsync/gitsync_main.go`, `core/gitsync/gitsync_main_test.go`

**Interfaces:**
- Consumes: Task 1.
- Produces:
  - `func (r *Repo) PushMain(ctx context.Context, extra func(last plumbing.Hash) map[string][]byte) (string, error)` — `extra` returns files to add to the last held commit before pushing (the deploy marker); nil allowed. Returns new host tip. No held work → `"", nil` with no network.
  - `func (r *Repo) DiscardHeld(rev string) error` — `rev == ""` drops all.
  - `func (r *Repo) ResolveHeld(rev, choice string) error` — `"mine"`/`"theirs"`.
  - `func (r *Repo) replayHeld(onto plumbing.Hash, upto plumbing.Hash) (newTip plumbing.Hash, conflicts map[plumbing.Hash][]string, err error)` (internal, used by Task 3).
  - Old→new hash map file `<repo dir>/pressroom-heldmap.json` (`map[string]string`), cleared when held work reaches the host; `func (r *Repo) resolveHeld(h plumbing.Hash) plumbing.Hash`.
  - Blocked held commits recorded in `<repo dir>/pressroom-heldblocked.json` and surfaced in `HeldCommit.Blocked`.

- [ ] **Step 1: Failing tests:**
  - `TestPushMainIsOnePush`: three held commits → `s.Pushes()` +1; server tip == local tip; `HeldMain()` empty; server log has all three messages.
  - `TestPushMainNothingHeld`: 0 requests.
  - `TestPushMainReplaysOntoMovedHost`: device B pushes a change to another path; A's `PushMain` → success, server has B's file and A's file, A's commits' messages present.
  - `TestPushMainOverlapBlocks`: B changed the same path → `errors.Is(err, ErrConflict)`, server unchanged, `HeldMain()[0].Blocked == []string{path}`.
  - `TestResolveHeldMine`: after the block, `ResolveHeld(rev,"mine")` then `PushMain` → server has A's content.
  - `TestResolveHeldTheirs`: → held empty, server keeps B's content.
  - `TestDiscardHeldOne` / `TestDiscardHeldAll`; `TestDiscardHeldRefusesWhenLaterTouchesSamePath` → error.
  - `TestPushMainExtraAmendsLast`: `extra` returns `{"marker": "tok"}` → file present in pushed tip, commit count unchanged.
  - `TestPushMainOffline`: `s.Stop()` → `errors.Is(err, ErrOffline)`, held unchanged.
- [ ] **Step 2:** `go test ./core/gitsync -run 'PushMain|ResolveHeld|DiscardHeld' -v` → FAIL.
- [ ] **Step 3: Implement.** In `pushLoopRaw`'s build: if tracking == synced, push local (with `extra` amend) leased on synced; else `replayHeld(tracking, local)` — for each held commit oldest first, `checkUnchanged(synced, tracking, paths)`; overlap → record blocked, return `ConflictError`; otherwise `commitOn` with the same blobs/message/author, writing old→new into the heldmap. After push success: drop both refs, blocked file, heldmap. `ResolveHeld("mine")`: rebuild that commit's files on the current tracking tip as a new held commit replacing it (rest replayed after it); `"theirs"`: `DiscardHeld(rev)`.
- [ ] **Step 4:** Same command → PASS; `go test ./core/gitsync` → PASS.
- [ ] **Step 5:** Commit `Push held publish-branch commits in one push`.

### Task 3: Publish carries held commits; drafts on held bases

**Files:**
- Modify: `core/gitsync/gitsync_draft.go` (`PublishWithExtra`, `draftMeta`, new-draft base), `core/gitsync/gitsync_publish_test.go`

**Interfaces:**
- Consumes: Task 2 `replayHeld`, `resolveHeld`.
- Produces: `func (r *Repo) PublishWithExtra(ctx, name, rev, message string, author Author, override, add map[string][]byte, heldUpto string) (string, PublishInfo, error)`; `type PublishInfo struct { PushedHeld int }`. `heldUpto == ""` means all held; otherwise only held commits up to that rev. `Publish`/`PublishWith` pass `""` and return `PublishInfo` too. Update all callers.

- [ ] **Step 1: Failing tests:**
  - `TestPublishCarriesHeld`: 2 held + draft → `s.Pushes()` +1, `PushedHeld == 2`, server tip parent chain contains both held messages, `HeldMain()` empty.
  - `TestPublishReplaysHeldOntoMovedHost` (Review Focus 3).
  - `TestPublishBlockedByHeldConflict`: overlap → `ErrConflict`, nothing pushed, draft kept.
  - `TestDraftOnReplayedHeldBasePublishes` (Review Focus 4): held edit to X, draft started from `MainRev()` editing Y, host moves (Z), `PushMain`, then `Publish` draft → success.
  - `TestDraftOnDiscardedHeldBasePublishes`: discard the base held commit → publish succeeds.
  - `TestPublishHeldUpto`: 2 held, `heldUpto` = first → server has first only, second still held.
- [ ] **Step 2:** `go test ./core/gitsync -run 'Publish' -v` → FAIL.
- [ ] **Step 3: Implement.** Build the squash commit on `replayHeld(tracking, upto)` (or local tip when tracking == synced), lease on tracking; remaining held commits after `upto` are replayed onto the new tip locally after success. `draftMeta` passes the base through `resolveHeld`; a base no longer reachable resolves to its parent chain's nearest kept commit (store parent in heldmap on discard).
- [ ] **Step 4:** `go test ./core/gitsync` → PASS.
- [ ] **Step 5:** Commit `Publish carries held publish-branch commits`.

### Task 4: API surface

**Files:**
- Create: `core/api/held.go`, `core/api/held_test.go`
- Modify: `core/api/api_helper.go:34` (`HoldMain: true` for sites; `library.go:78` stays false), `core/api/api_types.go` (`SiteSummary.Held int`), `core/api/content_publish.go` (`PublishResult.PushedHeld int`, `SaveDirect` no marker, pending request stores `HeldUpto`), `core/api/queue.go` (row kind `"held"`), `core/api/deploy_marker.go`, the five cross-post writers (`bluesky_post.go:369`, `fediverse_post.go:341`, `micropub_post.go:278`, `devto_post.go:266`, `atproto_documents.go:408`: `Quiet: true`), every `MainRev()` caller audited (deploy status, history, `CheckFeedLive` → `RemoteMainRev`)
- Then: `pnpm bindings`; `ui/bridge` types; `desktop/frontend/src/bridge/wails.ts`; `ui/app/test/support/fakeBridge.ts`

**Interfaces:**
- Consumes: Tasks 1–3.
- Produces:
  - `type HeldChange struct { Rev string \`json:"rev"\`; Message string \`json:"message"\`; Paths []string \`json:"paths"\`; Labels []string \`json:"labels"\`; At time.Time \`json:"at"\`; Quiet bool \`json:"quiet"\`; Blocked []string \`json:"blocked,omitempty"\` }`
  - `func (s *Service) ListHeld(siteID string) ([]HeldChange, error)` (never null)
  - `type PushHeldResult struct { Rev string \`json:"rev"\`; Pushed int \`json:"pushed"\` }`; `func (s *Service) PushHeld(ctx context.Context, siteID string) (PushHeldResult, error)` — conflicts via `conflictErr`, offline `ErrOffline`.
  - `func (s *Service) DiscardHeld(siteID, rev string) error` (`"all"` → all)
  - `func (s *Service) ResolveHeld(siteID, rev, choice string) error`
  - `SiteSummary.Held` = non-quiet held count. `QueueItem{Kind: "held", ID: "held", Title: "N changes waiting to push"}` counts all held (quiet included).
  - Labels: entry path → entry title; `pressroom.yml` → "Collections"; SEO/feed/media/marker files → "SEO settings", "Feed settings", "Media settings", "Deploy check"; `.pressroom/<x>.yml` → "<X> settings"; else the path.
  - Bridge methods: `listHeld`, `pushHeld`, `discardHeld`, `resolveHeld`.

- [ ] **Step 1: Failing tests** in `held_test.go`:
  - `TestSaveDirectIsHeld`: no push; `ListHeld` 1 row with entry title label; `SiteSummary.Held == 1`.
  - `TestSettingsSaveOfflineIsHeld` (Review Focus 5): server stopped, `SaveSeo` succeeds; `PushHeld` → `ErrOffline`; `ListHeld` unchanged.
  - `TestPushHeldOnePushWithMarker`: marker on, 2 direct saves → one push, marker token in tip differs from before, written once.
  - `TestCrosspostLinkIsQuiet`: Bluesky post via fakepds → `ListHeld` row `Quiet`, `SiteSummary.Held == 0`, `QueueCount` 1.
  - `TestPublishReportsPushedHeld`: `PushedHeld == 2`.
  - `TestOfflinePublishCarriesOnlyEarlierHeld`: held A, offline publish, held B, back online, `Sync` → server has A and publish, B still held.
  - `TestLibraryWritesStillImmediate`.
- [ ] **Step 2:** `go test ./core/api -run 'Held|Quiet|PushedHeld|Library' -v` → FAIL.
- [ ] **Step 3: Implement**, then `pnpm bindings` and bridge/fake updates (fake mirrors held list, counts, quiet, block/resolve; add `editMainElsewhere` interaction to produce a block).
- [ ] **Step 4:** `go test ./core/... ./desktop/...` → PASS; `go vet ./core/... ./desktop/...` clean; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` OK; `pnpm exec tsc --noEmit` in `desktop/frontend` OK.
- [ ] **Step 5:** Commit `Hold site publish-branch writes; ListHeld, PushHeld, DiscardHeld, ResolveHeld`.

### Task 5: Interface

**Files:**
- Create: `ui/app/src/held/` (`HeldPill.tsx`, `HeldDialog.tsx`, `useHeld.ts`, `index.ts`), `ui/app/test/held/held.test.tsx`
- Modify: site toolbar (where `QueueCount` lives), Publish review (append line), direct-save and settings-save toasts, quit/remove-site warnings (`QueueCount` already counts the held row), `useCommands` registration, `ui/app/src/styles/` new `held.css` added to the `app.css` index

**Interfaces:**
- Consumes: bridge `listHeld`, `pushHeld`, `discardHeld`, `resolveHeld`; `SiteSummary.held`; `PublishResult.pushedHeld`.

Copy (exact):
- Pill: `Push changes (N)`; hidden when N == 0.
- Dialog title `Waiting to push`; button `Push` with hint `Starts one build`; quiet section heading `Also waiting (links to your posts)`; row actions `Discard`, `Discard all` (confirm `Throw away N changes? They haven't reached your site.`); blocked row `Changed elsewhere` with `Keep mine` / `Use theirs`.
- Toast after direct or settings save: `Saved. Not on your site yet — push changes when you're ready.`
- Publish review line: `Also pushes N waiting changes` (N = non-quiet + quiet).
- Quit nudge: `N changes haven't been pushed to your site` with `Push` / `Keep for later`.
- Palette command: `Push changes`.
- Offline: Push disabled with `OfflineNote`.

- [ ] **Step 1: Failing tests** (fake bridge): pill shows count after a direct save and hides after Push; quiet-only held → no pill; dialog Discard all asks then clears; blocked row Keep mine → resolved and pushable; Publish review shows the line; offline disables Push; palette command opens the dialog; remove-site warning mentions held changes (Review Focus 1).
- [ ] **Step 2:** `pnpm test:ui` → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4:** `pnpm test` → PASS; `pnpm format:check` OK.
- [ ] **Step 5:** Commit `Push changes pill and dialog for held changes`.

### Task 6: ADR and docs

**Files:**
- Create: `docs/adr/0062-held-publish-branch.md` (from the spec: context, decision, consequences; "Changes to earlier decisions": ADR 0013 `SaveDirect` is local, ADR 0032 "settings writes stay immediate" reversed, ADR 0050 marker per push)
- Modify: `AGENTS.md` §5 rule 2 (direct writes are held until Push changes or Publish) and §7 one sentence; `docs/plan.md` M6 line.

- [ ] **Step 1:** Write the ADR and edits.
- [ ] **Step 2:** `pnpm format:check` OK.
- [ ] **Step 3:** Commit `ADR 0062: hold publish-branch writes until push`.
