# Cross-post Outbox and bulk actions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans (inline). Checkbox steps.

**Goal:** A durable, paced Outbox for cross-posts with bulk send, catch up, and a status column and bulk bar on the entry list.

**Architecture:** `core/api/outbox*.go` holds a per-site job file and a scheduler that calls the existing `crossDest.post`. New API methods feed `ui/bridge`; `ui/app/src/outbox/` holds the Outbox modal, bulk review and list pieces.

**Tech Stack:** Go (core/api), React/TS, fake bridge, vitest.

**Spec:** `docs/superpowers/specs/2026-11-22-crosspost-outbox-design.md`. Visual source: canvas boards `XC_list`, `XC_review`, `XC_review50`, `XC_queue`, `XC_rate`, `XC_stopped`, `XC_empty`, `XC_settings`.

## Global Constraints

- Same as ADR 0060 / AGENTS.md: core cgo-free, no network in unit tests (fakes), never mangle user files, API changes need `pnpm bindings` + bridge + wails.ts + fake bridge in the same change, tests only under `test/`, ADR 0061, small commits naming M6, ask before pushing.
- Never post twice; never send what the review did not show; a publish never waits on the Outbox.
- Verify per task: `go vet`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`, `go test ./core/... ./desktop/...` (background), `pnpm exec vitest run ui`, `pnpm typecheck`, `pnpm exec prettier --check .`, `gofumpt -l core desktop tools`, vite build.

## Review Focus

- Quit mid-run then relaunch: `sending` becomes failed-unsure, nothing resends by itself, nothing duplicates.
- Stop during a send: the in-flight post completes and is recorded; nothing half-sent.
- A rate-limited destination does not delay another destination.
- Signed-out destination: jobs wait as signed out; Sign in and retry sends only those.
- An entry that gained a draft, was deleted, or got a link after the review: the job is skipped as left out, not posted.
- 50+ confirm cannot be bypassed; counts in the review equal the jobs queued.
- Offline: queue waits, resumes when online.

---

### Task 1: Outbox core (store, scheduler, Stop/Resume, retry)

**Files:** Create `core/api/outbox.go`, `core/api/outbox_test.go`; Modify `core/api/api.go` (Options.OutboxPace, scheduler start/close), `core/api/crosspost.go` (rate-limit detection helper).

**Interfaces — Produces:**
- `type OutboxJob struct { ID, Site, Collection, Path, Dest, Title, State, Reason, URL string; At time.Time }` with `State` in `waiting|sending|posted|failed|signedout|ratelimited|stopped|leftout`; `Until time.Time` for rate-limit wait.
- `type OutboxState struct { Jobs []OutboxJob; Running, Stopped, Offline bool; Done, Total int; NextAt map[string]time.Time }`
- `func (s *Service) EnqueueCrosspost(ctx, siteID string, items []OutboxItem) (OutboxState, error)` where `OutboxItem{Ref EntryRef; Dest string}`: adds waiting jobs (dedups a waiting/sending job for the same entry+dest), starts the scheduler.
- `func (s *Service) GetOutbox(siteID string) (OutboxState, error)`, `StopOutbox(siteID)`, `ResumeOutbox(siteID)`, `RetryOutbox(ctx, siteID string, ids []string)` (empty ids = every failed), `ClearOutbox(siteID)` (drops finished: posted, leftout), `DiscardOutboxJob(siteID, id)`.
- Scheduler: per destination, one job per `OutboxPace`; before sending re-reads `crossState`; a job whose entry has a post, is skipped, has a draft, or is gone becomes `leftout` with a reason; signed out → `signedout`; rate limited → `ratelimited` until `Until`; else `dest.post`, then `posted`/`failed`. Launch recovery: `sending` → `failed` (unsure).

- [ ] Step 1: Failing tests (use `crossSite`, `OutboxPace` = 5ms): pace order and count; a duplicate enqueue adds nothing; already-posted entry becomes leftout and nothing is posted; Stop leaves waiting jobs `stopped` and resume continues; failed then RetryOutbox posts; signed out then restored then retry; rate limit (fake returns 429) pauses only that destination; relaunch recovery marks `sending` failed-unsure and posts nothing; the whole run posts each once.
- [ ] Step 2: run, confirm fail. Step 3: implement. Step 4: pass + full suite. Step 5: commit `Outbox: durable paced queue for cross-posts. M6`.

### Task 2: Bulk and catch-up API, list statuses, bridge

**Files:** Create `core/api/outbox_plan.go`, `outbox_plan_test.go`; Modify bridge types/bridge.ts/wails.ts/fakeBridge, bindings.

**Interfaces — Produces:**
- `type BulkPlan struct { Send []BulkPost; Posted, Skipped, TooLong, Drafts int; Paced time.Duration }`, `BulkPost{Ref EntryRef; Title, Dest, Name, Text string; Count, Limit int}`.
- `PlanCrosspost(ctx, siteID string, refs []EntryRef, dests []string) (BulkPlan, error)` (dests empty = all that post): leaves out posted, skipped, drafts; counts too-long; uses the collection template.
- `PlanCatchUp(ctx, siteID, dest string) (BulkPlan, error)`: every published entry of the collections the destination posts for, never sent there.
- `ListCrosspostStatus(siteID, collection string) (map[string][]CrossDest, error)` (path to destinations, latest job state merged: failed/signedout), no network.
- `SendCrosspostPlan` = `EnqueueCrosspost` with the plan's `Send` items (UI confirms 50+ before calling).

- [ ] Failing tests per method (counts equal queued jobs; catch-up skips posted/skipped; statuses include failed from the outbox); implement; bindings; bridge + fake; commit `Cross-post: bulk plan, catch up, list statuses. M6`.

### Task 3: Outbox modal and the list-page pill

**Files:** Create `ui/app/src/outbox/OutboxDialog.tsx`, `index.ts`, `ui/app/src/styles/outbox.css`, `ui/app/test/outbox/OutboxDialog.test.tsx`; Modify the entry list screen (pill).

- [ ] Tests: progress "Sending 14 of 64" with a live region; rows with state words and marks; Retry on failed, Sign in on signed out; rate-limited banner naming the resume time; Stop and Resume; Retry all failed (n), Sign in and retry (n), Clear finished; offline banner; poll `getOutbox` while open; pill shows count and opens it.
- [ ] Implement, commit `Cross-post: the Outbox. M6`.

### Task 4: List selection, status column, filters, bulk bar, review

**Files:** Modify `ui/app/src/content/EntryList.tsx` and `list/`; Create `ui/app/src/outbox/BulkReview.tsx`, tests.

- [ ] Tests: Space selects, Shift+arrows extend, bulk bar with count, Esc clears; status word and mark per destination; filters; empty-filter message; Cross-post… opens the review with counts (will send, already posted, skipped, too long, pace and time); 50+ keeps Send off until the check is ticked; Send enqueues exactly the plan and opens the Outbox; ⌘K "Cross-post selected…".
- [ ] Implement, commit `Cross-post: bulk send from the entry list. M6`.

### Task 5: Catch up, bulk skip, docs

- [ ] Catch up row in a destination's settings ("14 published entries were never sent to dev.to. Review 14 entries…") opens the same review. Bulk Skip…/Un-skip (one draft per entry through the existing save path) with a review count. ADR 0061, AGENTS.md, handoff 076, full verification, final whole-branch review, ask before merging.
