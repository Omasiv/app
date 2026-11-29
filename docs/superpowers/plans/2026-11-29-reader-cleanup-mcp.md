# Reader cleanup MCP tools Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A read-only `omasiv-mcp` server lets the user's own assistant analyse Reader subscriptions and write a cleanup plan the app reviews and applies.

**Architecture:** The app's refresh starts recording failure history and permanent redirects. A pure `core/housekeeping` package turns subscriptions plus fetch state into findings and validated plans, and reads them from a read-only snapshot of the Reader clone and store. `tools/omasiv-mcp` exposes three tools over stdio. `core/api` lists, validates and applies plans from the inbox folder; a review dialog in the Reader UI drives it.

**Tech Stack:** Go 1.26, `github.com/modelcontextprotocol/go-sdk` (pinned), React + `ui/components`, Wails bindings.

**Spec:** `docs/superpowers/specs/2026-11-29-reader-cleanup-mcp-design.md`

## Global Constraints

- `core/` stays cgo-free and OS-free; the data directory default lives in the binary only.
- The MCP process never calls `api.New`, never opens git for writing, never runs `RecoverTransitions`, never fetches over the network, and has exactly one write target: `<dataDir>/cleanup-plans/`.
- Defaults: failing = failing for at least 14 days; stale = no post for 12 months; both are parameters.
- Stale-only entries are never pre-checked; failing, moved and duplicate entries are.
- `replace_address` = subscribe to the new address with the old title, folder and options, then remove the old source; the UI says read marks do not carry over.
- New names use `omasiv` (binary `omasiv-mcp`); keep the product name in one constant in the binary. (The wider `pressroom` identifiers were renamed to `omasiv` afterwards, on 2026-11-29.)
- No backward-compat or migration code: absent new state fields mean "unknown".
- API changes: edit `core/api`, run `pnpm bindings`, update `ui/bridge`, `desktop/frontend/src/bridge/wails.ts` and the fake bridge in the same task.
- Dependency pinned and AGPL-compatible (check the SDK's licence when adding it). Tests make no network calls. UI uses `ui/components` only; tests live in `test/`.
- Work on branch `m7/reader-cleanup-mcp`. Commits are small, imperative, and reference M7.

## Review Focus

- A source never fetched (no state, no items) is not reported failing or stale. Test: `TestAnalyze_neverFetchedIsQuiet`.
- A plan naming a source ID that is not subscribed is rejected whole; nothing is written. Test: `TestNewPlan_unknownSource`.
- A duplicate group where every member fails never yields a plan that removes all of them; one keeper stays. Test: `TestNewPlan_duplicateGroupKeepsOne`.
- A plan applied after the feed recovered or was already removed skips that entry with a reason instead of failing the batch. Test: `TestApplyCleanupPlan_skipsStale`.
- A corrupt or hand-edited file in the inbox is skipped by the list and cannot remove anything the current subscriptions don't support. Tests: `TestListPlans_skipsCorrupt`, `TestApplyCleanupPlan_revalidates`.

---

### Task 1: Record failure history and permanent redirects

**Files:**
- Modify: `core/reader/store.go` (`SourceState`), `core/reader/fetch.go` (`Result`, `feed`), `core/reader/refresh.go` (`refreshOne`)
- Test: `core/reader/refresh_test.go`, `core/reader/fetch_test.go`

**Interfaces:**
- Produces: `SourceState.FailingSince time.Time`, `SourceState.Failures int`, `SourceState.MovedTo string` (all `omitempty` JSON); `Result.MovedTo string`.

- [ ] **Step 1: Write failing tests** in `refresh_test.go`: `TestRefresh_recordsFailingSince` (two failing refreshes at t1, t2 leave `FailingSince == t1`, `Failures == 2`; a success clears both and `LastError`), and in `fetch_test.go`: `TestFetch_permanentRedirectSetsMovedTo` (301 then 308 chain to the feed: `MovedTo` is the final URL), `TestFetch_temporaryRedirectLeavesMovedToEmpty` (302 hop), `TestFetch_mixedChainIsNotMoved` (301 then 302).
- [ ] **Step 2: Run** `go test ./core/reader -run 'Refresh_recordsFailingSince|Fetch_.*Redirect|Fetch_mixed'`; expect FAIL (fields undefined).
- [ ] **Step 3: Implement.** In `feed`, walk `resp.Request.Response` back through the redirect chain; `MovedTo = resp.Request.URL.String()` only when the chain is non-empty, every hop's status is 301 or 308, and the final URL differs from `s.URL`. In `refreshOne`, on failure set `FailingSince` if zero (to `now`) and increment `Failures`; on success clear `FailingSince`, `Failures`, and set `MovedTo` from the result (cleared when empty).
- [ ] **Step 4: Run** `go test ./core/reader`; expect PASS.
- [ ] **Step 5: Commit** `Record failure history and permanent redirects (M7)`.

### Task 2: The four checks

**Files:**
- Create: `core/housekeeping/checks.go`, `core/housekeeping/normalize.go`
- Test: `core/housekeeping/checks_test.go`, `core/housekeeping/normalize_test.go`

**Interfaces:**
- Produces:
  - `type Kind string` with `KindFailing`, `KindMoved`, `KindDuplicate`, `KindStale`.
  - `type Feed struct { Source reader.Source; State reader.SourceState; Unread int; Newest time.Time }`
  - `type Params struct { FailingAfter, StaleAfter time.Duration }` and `func DefaultParams() Params` (14 days, 12 months as 365 days).
  - `type Evidence struct { FailingSince *time.Time; Failures int; Status int; Error string; MovedTo string; NewestPost *time.Time; DuplicateOf []string; Paused bool }` (camelCase JSON, `omitempty`).
  - `type Finding struct { Kind Kind; SourceID, Title, URL string; Evidence Evidence }`
  - `type Report struct { GeneratedAt, OldestFetch time.Time; Findings []Finding }`
  - `func Analyze(feeds []Feed, p Params, now time.Time) Report`
  - `func NormalizeAddress(raw string) string`

- [ ] **Step 1: Write failing tests.** `TestNormalizeAddress` (table: scheme, `www.`, trailing slash, `utm_*`/`fbclid` params, case of host all collapse; a different path does not). `TestAnalyze_failing` (failing 20 days → finding with since, count, status; 5 days → none), `TestAnalyze_moved`, `TestAnalyze_duplicateByAddress`, `TestAnalyze_duplicateBySiteAndTitle`, `TestAnalyze_stale` (400 days old → finding; failing feeds are not also stale), `TestAnalyze_neverFetchedIsQuiet`, `TestAnalyze_pausedFlagged` (paused feeds are reported with `Paused: true`), `TestAnalyze_oldestFetch`.
- [ ] **Step 2: Run** `go test ./core/housekeeping`; expect FAIL (package missing).
- [ ] **Step 3: Implement** per the spec's checks table. Findings are ordered by kind then title for stable output; a duplicate group yields one finding per member with `DuplicateOf` listing the others.
- [ ] **Step 4: Run** `go test ./core/housekeeping`; expect PASS. Also `CGO_ENABLED=0 go build ./core/...`.
- [ ] **Step 5: Commit** `Add Reader housekeeping checks (M7)`.

### Task 3: Plans and the inbox

**Files:**
- Create: `core/housekeeping/plan.go`, `core/housekeeping/inbox.go`
- Test: `core/housekeeping/plan_test.go`, `core/housekeeping/inbox_test.go`

**Interfaces:**
- Consumes: `Feed`, `Report`, `Finding` (Task 2).
- Produces:
  - `type Action string` with `ActionRemove`, `ActionReplaceAddress`.
  - `type Request struct { SourceID string; Action Action; Reason, NewAddress, Keep string }` (`Keep` = source ID to keep for a duplicate removal).
  - `type Entry struct { Request; Title, URL string; Findings []Finding; Review bool }` (`Review` = backed only by a stale finding, so unchecked by default).
  - `type Plan struct { Version int; ID string; CreatedAt time.Time; Entries []Entry }`
  - `func NewPlan(id string, now time.Time, reqs []Request, feeds []Feed, rep Report) (Plan, error)`
  - `func (p Plan) Revalidate(feeds []Feed, rep Report) []Problem` with `type Problem struct { SourceID, Reason string }`
  - Inbox, all taking the inbox directory: `WritePlan(dir string, p Plan) error`, `ReadPlan(dir, id string) (Plan, error)`, `ListPlans(dir string) ([]Plan, error)`, `DeletePlan(dir, id string) error`; `const InboxDir = "cleanup-plans"`.

- [ ] **Step 1: Write failing tests.** `TestNewPlan_unknownSource` (error, nothing returned), `TestNewPlan_attachesEvidence`, `TestNewPlan_staleOnlyIsReview`, `TestNewPlan_replaceAddressNeedsMovedFindingAndAddress`, `TestNewPlan_duplicateGroupKeepsOne` (every member removed with no `Keep` outside the group, or all members removed → error), `TestRevalidate_recoveredFeedIsProblem`, `TestWriteReadPlan_roundTrip` (temp dir; file written by temp file and rename; version field present), `TestListPlans_skipsCorrupt`, `TestReadPlan_rejectsPathLikeIDs` (an ID containing a separator or `..` is refused).
- [ ] **Step 2: Run** `go test ./core/housekeeping`; expect FAIL.
- [ ] **Step 3: Implement.** IDs are validated against `^[a-z0-9-]{1,64}$`. `Revalidate` flags an entry whose source is gone, or whose backing finding no longer holds (recovered, no longer a duplicate); stale-only entries are not re-checked beyond the source existing.
- [ ] **Step 4: Run** `go test ./core/housekeeping`; expect PASS.
- [ ] **Step 5: Commit** `Add cleanup plans and inbox (M7)`.

### Task 4: Read-only snapshot of the Reader

**Files:**
- Create: `core/housekeeping/snapshot.go`
- Test: `core/housekeeping/snapshot_test.go`

**Interfaces:**
- Consumes: `reader.NewStore`, `reader.ReadOPML`, `gitsync.Open` (read methods `MainRev`, `ReadFile` only), constants from `core/api` are not imported (`core/api` would cycle); the path `subscriptions.opml` and directory layout `<dataDir>/reader/repo` and `<dataDir>/reader` are restated in one commented constant block with a pointer to `core/api/reader_repo.go`.
- Produces: `func LoadFeeds(dataDir string) ([]Feed, error)` (no Reader repo set up → empty slice, nil error).

- [ ] **Step 1: Write failing tests.** `TestLoadFeeds_readsSubscriptionsAndState` (fixture clone with an OPML, store with states and items; `Unread` and `Newest` computed), `TestLoadFeeds_noRepo`, `TestLoadFeeds_writesNothing` (record file modification times and entries under `dataDir` before and after; identical), `TestLoadFeeds_missingStateIsUnknown`.
- [ ] **Step 2: Run** `go test ./core/housekeeping -run LoadFeeds`; expect FAIL.
- [ ] **Step 3: Implement.** Open the clone with `gitsync.Open` and read only; confirm by reading `Open` that it neither fetches nor repairs, and if it does either, read objects through a lower-level read path instead. Per source: `Store.State`, `Store.Items` (newest date), `Store.Unread`.
- [ ] **Step 4: Run** `go test ./core/housekeeping`; expect PASS.
- [ ] **Step 5: Commit** `Read the Reader without writing (M7)`.

### Task 5: The `omasiv-mcp` server

**Files:**
- Create: `tools/omasiv-mcp/go.mod`, `tools/omasiv-mcp/main.go`, `tools/omasiv-mcp/tools.go`, `tools/omasiv-mcp/datadir.go`
- Modify: `go.work` (add `./tools/omasiv-mcp`); the Go test script in root `package.json` (`test:go`) to include `./tools/omasiv-mcp/...`
- Test: `tools/omasiv-mcp/tools_test.go`

**Interfaces:**
- Consumes: `housekeeping.LoadFeeds`, `Analyze`, `DefaultParams`, `NewPlan`, `WritePlan`, `InboxDir`.
- Produces: three MCP tools: `reader_health_report` (optional `failingDays`, `staleDays`; returns `Report`), `list_reader_feeds` (subscriptions with folder, last fetch, error, newest post, unread), `create_cleanup_plan` (input `entries: [{sourceID, action, reason, newAddress?, keep?}]`; returns plan ID and a one-line summary). `func newServer(dataDir string, now func() time.Time) *mcp.Server`. `const appName = "omasiv"` is the only place the product name appears. `func defaultDataDir() string` per OS in `datadir.go`; `--data-dir` overrides it.

- [ ] **Step 1: Add the dependency.** `go get github.com/modelcontextprotocol/go-sdk@<latest tagged version>` in the new module; check its licence is AGPL-compatible and record the pinned version; stop and ask if it is not.
- [ ] **Step 2: Write failing tests** with the SDK's in-memory transport and a fixture data dir: `TestHealthReport_returnsFindings`, `TestListFeeds`, `TestCreatePlan_writesInboxFile`, `TestCreatePlan_unknownSourceIsToolError` (no file written), `TestServer_writesOnlyInbox` (directory listing outside `cleanup-plans/` unchanged after every tool call).
- [ ] **Step 3: Run** `go test ./tools/omasiv-mcp/...`; expect FAIL.
- [ ] **Step 4: Implement** the server over stdio in `main.go`; tool descriptions state that nothing is changed except writing a plan, and that stale evidence alone is not a reason to remove a feed.
- [ ] **Step 5: Run** `go test ./tools/omasiv-mcp/... && go vet ./tools/omasiv-mcp/...`; expect PASS. Then run the built binary against a fixture data dir with the SDK's client or a piped `initialize` request and confirm it lists three tools.
- [ ] **Step 6: Commit** `Add omasiv-mcp server (M7)`.

### Task 6: Plans in `core/api` and the bridge

**Files:**
- Create: `core/api/reader_cleanup.go`
- Modify: `ui/bridge/src/bridge.ts`, `ui/bridge/src/types/` (new `cleanup.ts`, exported), `desktop/frontend/src/bridge/wails.ts`, `ui/app/test/support/fakeBridge.ts`; regenerate `desktop/frontend/bindings/` with `pnpm bindings`
- Test: `core/api/reader_cleanup_test.go`

**Interfaces:**
- Consumes: `housekeeping.*`, `Service.Unsubscribe`, `Service.Subscribe` (read `SubscribeInput` for the fields), `Service.subscriptions`, `Service.feedStore`.
- Produces on `*Service`:
  - `ListCleanupPlans() ([]CleanupPlanSummary, error)` where `CleanupPlanSummary { ID string; CreatedAt time.Time; Entries int }`
  - `GetCleanupPlan(id string) (CleanupPlanView, error)`; `CleanupPlanView { ID string; CreatedAt time.Time; Entries []CleanupEntry }`; `CleanupEntry { SourceID, Title, URL, Action, Reason, NewAddress, Keep string; Evidence []CleanupEvidence; Review bool; Problem string }` (`Problem` non-empty when revalidation fails; the entry is shown but cannot be applied)
  - `ApplyCleanupPlan(ctx context.Context, id string, sourceIDs []string) (CleanupResult, error)`; `CleanupResult { Removed, Replaced int; Skipped []CleanupSkip }`, `CleanupSkip { SourceID, Title, Reason string }`
  - `DiscardCleanupPlan(id string) error`
  - Bridge: `listCleanupPlans`, `getCleanupPlan`, `applyCleanupPlan`, `discardCleanupPlan`, same shapes in TypeScript.
- The inbox directory is `filepath.Join(s.dataDir, housekeeping.InboxDir)`.

- [ ] **Step 1: Write failing tests** (`TestListPlans_skipsCorrupt`, `TestApplyCleanupPlan_revalidates` with a hand-edited plan naming a healthy feed as failing, `TestApplyCleanupPlan_skipsStale` with a feed that recovered, `TestApplyCleanupPlan_removesAndForgets`, `TestApplyCleanupPlan_replaceAddress` (new source exists with the old title, folder and options; old one gone), `TestApplyCleanupPlan_onlyCheckedIDs`, `TestApplyCleanupPlan_consumesPlanWhenAllHandled`, `TestDiscardCleanupPlan`). Use the existing fake feed server helpers in `reader_feeds_test.go`.
- [ ] **Step 2: Run** `go test ./core/api -run Cleanup`; expect FAIL.
- [ ] **Step 3: Implement** the four methods; revalidate against live feeds on every `Get` and `Apply`; apply entries in order, collecting skips; delete the plan once every entry is applied or skipped.
- [ ] **Step 4: Bridge.** Run `pnpm bindings`; add the TypeScript types and four `Bridge` methods; implement them in `wails.ts` over the generated `Service` calls and in `fakeBridge.ts` with in-memory plans (seedable in `sampleSeed`).
- [ ] **Step 5: Run** `go test ./core/... && pnpm typecheck`; expect PASS.
- [ ] **Step 6: Commit** `Review and apply cleanup plans in the API (M7)`.

### Task 7: Review dialog in the Reader

**Files:**
- Create: `ui/app/src/reader/cleanup/CleanupPlanDialog.tsx`, `ui/app/src/reader/cleanup/words.ts` (copy and evidence phrasing), `ui/app/src/reader/cleanup/index.ts`
- Modify: `ui/app/src/reader/ManageFeeds.tsx` (notice and open button), `ui/app/src/styles/` (a new `reader-cleanup.css` added to `app.css`'s imports if the dialog needs rules beyond library components)
- Test: `ui/app/test/reader/CleanupPlanDialog.test.tsx`, extend `ui/app/test/reader/ManageFeeds.test.tsx`

**Interfaces:**
- Consumes: the four bridge methods (Task 6), `Dialog`, `Checkbox`, `Notice`, `Button`, `Section`, `Badge` from `@omasiv/components`.
- Produces: `CleanupPlanDialog({ bridge, planId, onClose, onApplied })`; Manage feeds shows a `Notice` "Cleanup plan ready" with a "Review" button whenever `listCleanupPlans` is non-empty (checked on mount and when the window regains focus).

- [ ] **Step 1: Write failing tests** against the fake bridge: `shows evidence for each entry` (failing since, moved address, duplicate group with keeper, stale date), `pre-checks failing, moved and duplicate but not stale entries`, `applies only the checked entries and reports skips`, `entries with a problem are shown but cannot be checked`, `replace address entries warn that read marks do not carry over`, `discard removes the plan and the notice`, and in `ManageFeeds.test.tsx`: `shows a notice when a plan is waiting`.
- [ ] **Step 2: Run** `pnpm exec vitest run ui/app/test/reader/CleanupPlanDialog.test.tsx`; expect FAIL.
- [ ] **Step 3: Implement** the dialog from existing components: entries grouped by kind under `Section`s, a `Checkbox` per entry, evidence as plain text lines, the Apply button naming how many are checked, a skipped-entries `Notice` after applying. No new library component unless one is genuinely missing (add it to `ui/components` with a test and gallery entry if so).
- [ ] **Step 4: Run** `pnpm exec vitest run ui/app && pnpm typecheck`; expect PASS.
- [ ] **Step 5: Commit** `Review cleanup plans in Manage feeds (M7)`.

### Task 8: Record it

**Files:**
- Create: `docs/adr/0070-reader-cleanup-mcp.md`, `docs/omasiv-mcp.md` (what it is, how to register it with Claude Desktop and Claude Code, the three tools, the read-only guarantee)
- Modify: `docs/m7.md` (§3 status), `docs/README.md` index, `AGENTS.md` layout table (rows for `core/housekeeping/` and `tools/omasiv-mcp/`)

- [ ] **Step 1: Write the ADR** in the format of ADR 0069: decision (plan-only, inbox folder, read-only second process), the two rejected approaches, the recorded fetch history, and the `omasiv` naming note.
- [ ] **Step 2: Write `docs/omasiv-mcp.md`** with a copy-paste MCP config for each client using the built binary path and `--data-dir`.
- [ ] **Step 3: Run the full check:** `pnpm test`, `go vet ./core/... ./desktop/... ./tools/omasiv-mcp/...`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`, `pnpm format:check`; expect all green.
- [ ] **Step 4: Commit** `Document the Reader cleanup MCP tools (M7)`.
