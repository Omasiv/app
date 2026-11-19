# 0036: Site overview snapshots and clone progress

- Status: accepted (2026-11-19)

## Context

M6 item 12 adds a site overview with local draft and conflict counts, cached health and deploy results, and clone progress while AddSite is still cloning. Health runs locally. Deploy status asks the host. AddSite clones before its site ID is registered. The app uses Wails bindings for core API calls, while desktop owns event delivery.

## Approaches

- Poll AddSite and derive progress from elapsed time. This cannot report clone phases or reliable work and leaves hung operations ambiguous.
- Add a persistent clone job API with start, poll and cancel methods. This supports app restart and retry but introduces a job store and lifecycle beyond the current one-shot AddSite contract.
- Add an optional request-scoped progress callback to AddSite and relay snapshots through desktop events. This keeps the core OS-independent, reports actual lifecycle phases and has no persistent jobs. Use this approach.

## Proposed decision

### Overview snapshot

- `SiteOverview(siteID)` reads local state and returns the current published revision, total drafts, and distinct conflicts. Conflict count includes drafts whose touched paths conflict with the current published tree and drafts blocked during sync. A queued publish request alone is not a conflict. Multi-file drafts count once, including taxonomy drafts.
- Health and deploy summaries are device-local snapshots keyed by site. Each stores the revision it describes and its check time. No snapshot means unknown. A checked zero issue count is zero. A snapshot is stale when its revision differs from the current published revision. Failed refreshes leave the last successful snapshot intact.
- Successful `CheckHealth` writes the issue count, skipped/truncated state, revision and check time after the local scan completes. Successful `DeployStatus` writes the state, URL, revision and check time. An explicit historical lookup may be returned to its caller but does not replace a cached result for a newer revision.
- Store snapshots in a versioned JSON file under the app data directory, following existing device-local cache patterns. Writes are atomic. Site removal deletes its snapshot. The overview remains available offline and reports whether a cached result is stale.

### Clone progress

- Add `AddSiteWithProgress(ctx, request, reporter)` and retain `AddSite` as a compatibility wrapper with no reporter. The reporter receives an operation ID and snapshots with phase, terminal state and optional detail. It reports validating, cloning, checking the repository, registering, completed, failed or cancelled. No percentage is claimed unless the clone layer supplies a reliable total.
- Allocate the operation ID before cloning. Report clone progress from the actual transfer callback when available, otherwise the cloning phase remains indeterminate. Emit a terminal event for every return after operation start. Complete only after site registration and persistence succeed.
- The core reporter is a callback and carries no Wails or OS dependency. The caller creates the operation ID before subscribing. Desktop forwards that ID, adapts callbacks to Wails events, and associates events with the initiating AddSite call. The bridge exposes a subscribe/unsubscribe method scoped to that operation. Overlapping requests have independent IDs. Progress is transient and is not persisted after process exit.
- Cancellation uses an optional AbortSignal in the shared bridge and the AddSite context and reports cancelled. No separate cancel API is added; callers cancel their request context.

### Components

Build `StatTile` and `OverviewCard` as reusable components with loading, unknown, stale and failed states. Display snapshot time and revision context. Clone progress supports indeterminate status and terminal failure. Components take refresh and navigation callbacks; Home and onboarding wiring follow in the later integration phase.

## Verification

Use local repository fixtures and a fake clock where timestamps matter. Cover draft and conflict deduplication, taxonomy drafts, offline snapshots, stale and zero health, failed cache refresh, historical deploy ordering, site removal, overlapping clone IDs, cancellation, and terminal completion after registration. Verify the Wails event adapter and fake bridge, then run the standard full suite and fresh review.
