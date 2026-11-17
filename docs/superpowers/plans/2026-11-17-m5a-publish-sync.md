# M5a Publish and Sync Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A user can publish a draft, discard it, save a published entry straight to the publish branch, and resolve a publish conflict by choice; the app syncs in the background and tells the user when what they are looking at changed elsewhere.

**Architecture:** gitsync gains a leased discard, a publish pinned to the revision the user saw, and a "restart the draft on the current publish branch" operation; nothing merges (ADR 0002). `core/api` wraps them (`Publish`, `DiscardDraft`, `RestartDraft`, `SaveDirect`, `GetPublished`), with the same base-revision contract as `SaveDraft` (ADR 0011). The interface adds the actions to the header and the Drafts list, a conflict dialog that shows both versions, and a background sync loop in `App`.

**Tech Stack:** Go (go-git, existing gitsync/testgit), React + TypeScript, Vitest + fake bridge.

**Spec:** `docs/plan.md` M5 row ("Publish, discard, direct edits, background sync, conflict prompt"); ADR 0002 (drafts, squash publish, no merge engines), ADR 0005 (draft metadata, push leases), ADR 0011 (entries and drafts API), ADR 0012 (interface structure). Media (images into the repo, S3 adapter) is **M5b**, a separate plan.

## Global Constraints

- `core/` stays cgo-free and OS-free; worktree-less (ADR 0003); fetch and compare before every push (hard rule 4).
- Every push that removes or replaces a ref is leased on the revision the user last saw; a mismatch is `ErrConflict`, never an overwrite.
- No merge or rebase engine. Conflicts are resolved by an explicit user choice between whole versions of a file.
- API change ⇒ `pnpm bindings`, `ui/bridge/src/index.ts`, `desktop/frontend/src/bridge/wails.ts` and `ui/app/src/fakeBridge.ts` in the same commit (hard rule 8, ADR 0012).
- No network in unit tests: `core/internal/testgit` only.
- UI: functional and tested, not polished — a full UI sprint follows all features (user decision 2026-11-16).
- Commit bodies end with `M5`; branch `m5/publish-sync`.

## Review Focus

1. **Publishing what the user did not see.** Device B saves the draft after device A opened it; A presses Publish → `ErrConflict`, main unchanged, B's draft intact. Test: `TestPublishStaleDraft`.
2. **Publish when main moved elsewhere.** Main changed a file the draft does not touch → publish succeeds with both changes; changed a file it does touch → `ErrConflict` with the path named, draft intact. Tests: `TestPublishMainMovedElsewhere`, `TestPublishMainTouchedSamePath`.
3. **Discard racing a save.** Discard with a stale `Rev` after another device saved → `ErrConflict`, draft intact. Test: `TestDiscardStale`.
4. **Network fails mid-publish.** The push is atomic (main update and draft deletion together); a failed push leaves both refs as they were and the next attempt works. Test: `TestPublishPushFails` (testgit fault injection).
5. **Background sync while editing.** A background sync never reloads or remounts a dirty entry; it shows "Changed on another device" if the open entry's draft or file moved, and the next save is a conflict as today. Test: `App › background sync keeps edits`.

---

### Task 1: gitsync — pinned publish, leased discard, restart

**Files:**
- Modify: `core/gitsync/gitsync_draft.go`
- Test: `core/gitsync/gitsync_publish_test.go` (create)

**Interfaces:**
- Produces: `func (r *Repo) Publish(ctx context.Context, name, rev, message string, author Author) (string, error)` — `rev` is the draft tip the caller saw; after fetching, a different tip is `ErrConflict` ("draft %s changed since it was opened"). (Signature change: update `TestPublishSquashesOntoMovedMain`, `TestPublishConflictsWhenMainChangedADraftedPath`, `TestPublishFromDeviceThatNeverSawTheDraftBase`, `TestPublishFetchesTheDraftBaseWithCredentials`.)
- Produces: `func (r *Repo) DiscardDraft(ctx context.Context, name, rev string) error` — deletes the draft branch, leased on `rev`; a missing branch is `ErrNotFound`; a moved one `ErrConflict`.
- Produces: `func (r *Repo) RestartDraft(ctx context.Context, name, rev, message string, author Author) (string, error)` — "keep mine": one commit on the current publish branch holding the draft's touched files as they are at `rev`, with fresh `Draft-Base`/`Draft-Touched` trailers, pushed to the draft branch leased on `rev`. Returns the new tip.

- [ ] **Step 1: Write the failing tests:** `TestPublishStaleDraft` (second clone saves; publishing the old rev → `ErrConflict`; remote main and draft unchanged); `TestPublishMainMovedElsewhere`; `TestPublishMainTouchedSamePath` (error mentions the path); `TestPublishPushFails` (testgit fails the next receive-pack: error returned, both refs unchanged on the server, retry succeeds); `TestDiscardDraft` (branch gone on server; `ListDrafts` empty after fetch); `TestDiscardStale`; `TestDiscardMissing` (`ErrNotFound`); `TestRestartDraft` (after main changed the same path, restart → new draft whose base is current main and whose file bytes equal the old draft's; then `Publish` succeeds and main holds the draft's bytes); `TestRestartDraftStale`.
- [ ] **Step 2:** Run `go test ./core/gitsync/ -run 'Publish|Discard|Restart'` → FAIL.
- [ ] **Step 3:** Implement with `pushLoop` (leases come from `pushRef.old`). Add `Server.FailNextPush()` to `core/internal/testgit` (it has no fault injection today). Conflicts carry a kind: `ConflictError{Kind: "stale"|"path"|"draft-exists", Path}` wrapping `ErrConflict`.
- [ ] **Step 4:** `go test -race ./core/gitsync/` → PASS.
- [ ] **Step 5: Commit** "Pin publish to the seen draft and add discard and restart".

### Task 2: API — Publish, DiscardDraft, RestartDraft, SaveDirect, GetPublished

**Files:**
- Create: `core/api/content_publish.go`, `core/api/content_publish_test.go`
- Modify: `core/api/content_save.go` (share `applyEdit`/`commitAuthor`), bindings, `ui/bridge/src/index.ts`, `desktop/frontend/src/bridge/wails.ts`, `ui/app/src/fakeBridge.ts`

**Interfaces:**
- Consumes: Task 1.
- Produces:
  - `type PublishResult struct { MainRev string; Entry EntryRef }`
  - `func (s *Service) Publish(ctx, siteID string, d DraftRef) (PublishResult, error)` — message `"Publish <entry path>"`, author `commitAuthor`.
  - `func (s *Service) DiscardDraft(ctx, siteID string, d DraftRef) error`
  - `func (s *Service) RestartDraft(ctx, siteID string, d DraftRef) (DraftRef, error)`
  - `func (s *Service) SaveDirect(ctx, siteID string, e EntryEdit) (SaveResult, error)` — edits the publish branch via `CommitToMain` with `Base = e.Base`; refused with `ErrConflict` ("has a draft; publish or discard it first") if a draft touches the entry; new entries refused (`ErrUnsupported`-style message: create a draft instead); read-only rules as `SaveDraft`.
  - `func (s *Service) GetPublished(siteID string, ref EntryRef) (Entry, error)` — the entry from the publish branch only (for the conflict dialog); `ErrNotFound` if not published.
  - Bridge: `publish`, `discardDraft`, `restartDraft`, `saveDirect`, `getPublished`. Fake bridge implements them with the same conflict rules.
- Errors map: gitsync `ErrConflict` → `api.ErrConflict` (`%w: %w`), `ErrNotFound` → `api.ErrNotFound`.
- Conflict kind crosses the bridge without string matching: error messages start with a stable `conflict[<kind>]:` tag (`stale`, `path`, `has-draft`) plus `path=<p>` where relevant; `ui/bridge` exports `conflictOf(err): {kind, path?} | undefined` used by the UI, and the fake bridge throws the same tagged errors.
- `SaveDirect`'s draft check covers every draft whose `Touched` includes the entry's path, not just the draft named after it.

- [ ] **Step 1: Write the failing tests:** publish an edited entry → main has the draft bytes, `ListDrafts` empty, `GetEntry` source main; publish with a stale `Rev` → `ErrConflict`; discard → entry back to main version; `SaveDirect` one field on main → byte-exact file (golden string), no draft created; `SaveDirect` on an entry with a draft → `ErrConflict`; `SaveDirect` after main moved the same file (unsynced) → `ErrConflict`; `RestartDraft` then `Publish` after a same-path conflict → main holds the draft's text; `GetPublished` of a draft-only entry → `ErrNotFound`; all calls on an unknown site → `ErrNotFound`; fake-bridge tests mirror publish/discard/stale.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement; `pnpm bindings`; bridge + adapters + fake. **Step 4:** `go test -race ./core/api/` and `pnpm test` → PASS.
- [ ] **Step 5: Commit** "Publish, discard and direct edits in the API".

### Task 3: Interface — publish, discard, direct save, conflict dialog

**Files:**
- Modify: `ui/app/src/EntryScreen.tsx`, `ui/app/src/Drafts.tsx`, `ui/app/src/App.tsx`
- Create: `ui/app/src/ConflictDialog.tsx`, `ui/app/src/Publish.test.tsx`

**Interfaces:**
- Produces: `ConflictDialog({ bridge, siteId, draft: DraftRef, onResolved(kind: "restarted" | "discarded"), onCancel })` — shows the published version and the draft's version of the entry (fields as YAML-ish text and body, read-only, side by side) with "Keep my draft" (→ `restartDraft`, then the user can publish) and "Use the published version" (→ `discardDraft`).
- Entry header actions: on a draft — **Publish** (disabled while dirty: "Save first"), **Discard draft** (confirm); on a published entry — **Save draft** and **Save & publish** (`saveDirect`, confirm once per session). Drafts rows: Publish and Discard buttons.

- [ ] **Step 1: Write the failing tests:** Publish from the entry header → `publish` called with the entry's draft name and the `base` the screen holds; header shows "Published"; drafts count drops; Publish disabled while dirty; Discard asks, then the screen shows the published version (a draft-only new entry instead returns to the list); a publish `ErrConflict` naming a path opens the ConflictDialog showing both versions; "Keep my draft" calls `restartDraft` then the header offers Publish again; "Use the published version" calls `discardDraft`; a stale-draft conflict ("changed since it was opened") shows Reload instead of the dialog; Save & publish on a published entry calls `saveDirect` and never `saveDraft`; Drafts row Publish/Discard work and refresh the list.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement. **Step 4:** `pnpm test` → PASS.
- [ ] **Step 5: Commit** "Publish, discard and resolve conflicts in the interface".

### Task 4: Background sync

**Files:**
- Modify: `ui/app/src/App.tsx`, `ui/app/src/Header.tsx`, `ui/app/src/EntryScreen.tsx`
- Create: `ui/app/src/useBackgroundSync.ts`, `ui/app/src/useBackgroundSync.test.tsx`

**Interfaces:**
- Produces: `useBackgroundSync({ bridge, siteId, paused: boolean, everyMs = 300_000, now? }): { lastSync?: string; syncing: boolean; error?: string; syncNow(): Promise<void>; generation: number }` — syncs on mount, every `everyMs`, and on `window` `focus`/`online`; skips while `paused` (a save or publish in flight) and while `document.hidden`; never two at once; `generation` increments after each successful sync.
- App uses `generation` as the refresh key for `EntryList` and `Drafts` (replacing the manual counter); the header shows "Synced 3 min ago" (from `lastSync`, using `timeAgo`) or "Offline — will retry" on error, and Sync calls `syncNow`.
- EntryScreen gets `generation`: on change it calls `getEntry` without touching the form; if the returned `base` differs from the screen's, it shows a banner "This entry changed on another device" with **Reload** (clean screens reload silently instead).

- [ ] **Step 1: Write the failing tests (fake timers):** syncs on mount and after 5 minutes; not while paused or hidden; focus triggers a sync; overlapping triggers run one sync; an error sets `error` and the next tick retries; App: after a background sync the entry list re-fetches; **background sync keeps edits** — a dirty entry whose draft changed elsewhere keeps the typed text and shows the banner; a clean entry reloads silently.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement. **Step 4:** `pnpm test` → PASS.
- [ ] **Step 5: Commit** "Sync in the background and flag entries changed elsewhere".

### Task 5: Docs and real-host check

**Files:**
- Create: `docs/adr/0013-publish-discard-and-conflicts.md`
- Modify: `AGENTS.md` section 7, `docs/plan.md` (M5 row: M5a done, M5b media next), `core/api/realhost_test.go` (opt-in: save a draft, publish it, discard another, on the real repository)

- [ ] **Step 1:** ADR 0013: publish pinned to the seen tip; leased discard; restart-draft as the only conflict resolution ("keep mine" / "use published"), no merging; `SaveDirect` refused while a draft exists; restart rewrites the draft branch (non-fast-forward, leased), which fails if the host protects draft branches; background-sync rules (interval, focus, paused while saving, never reloads a dirty screen).
- [ ] **Step 2:** Extend the real-GitHub test; it stays opt-in (`PRESSROOM_REAL_GITHUB=1`). Do not run it; leave the command for the user.
- [ ] **Step 3:** `pnpm test`, `go vet ./core/... ./desktop/...`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` → all pass.
- [ ] **Step 4: Commit** "Record ADR 0013 and the real-host publish check".

---

## Out of scope (later plans)

- **M5b media:** images into the repo's media folder (resize, EXIF strip, `media:` config from Pages CMS/Decap), S3-compatible adapter (feasibility 3i).
- Deleting and renaming entries (a draft that deletes a file needs list/entry-screen states of its own).
- Quit-with-unsaved-changes warning (desktop window close hook).
