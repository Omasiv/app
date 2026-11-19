# Site Overview Implementation Plan

**Status** — Implemented for review.

**Goal** — Return a site summary that opens from local state and build reusable `StatTile` and `OverviewCard` components.

**Spec** — `docs/plan.md`, item 12. Record the approved cache and clone-progress contract in ADR 0036 before implementation.

## Proposed decisions

- `SiteOverview(siteID)` reads local data. Draft counts include bulk taxonomy edits as one draft. Count distinct conflicting drafts by combining recorded conflicts against the published tip and blocked draft-sync state. A queued publish alone does not count as a conflict.
- Keep the last successful health and deploy snapshots per device and site, with their revision and check time. Populate them through the existing explicit health and deploy checks. Absent data is unknown, zero is a checked result, and data from an older revision is stale. Failed refreshes retain the last successful value. Keep the revision and timestamp visible.
- Track cloning before the site has an ID using an operation ID, scoped to the onboarding request. Expose phases and terminal state, with an indeterminate indicator when a reliable percentage is unavailable. Keep clone progress transient. Reuse the same event contract for item 16.
- Leave Home, onboarding and shell wiring for the integration phase.

## Implementation

1. **Local snapshot.** Add `core/api/site_overview.go` and the matching tests. Reuse the existing draft summaries and conflict checks under the site repository lock. Return the main revision, draft and conflict counts, and optional health and deploy snapshots. Test empty sites, multi-file drafts, a blocked save that overlaps a publish conflict, a deleted site and offline reads.
2. **Refresh snapshots.** On successful `CheckHealth`, store the count of reported issues with revision and timestamp. On successful `DeployStatus`, store its state, revision, timestamp and details link. An explicit historical deploy lookup must not replace a newer cached result. Test never checked, checked zero, old revision, failed refresh, restart and site removal. Avoid holding a site repository lock during a host request.
3. **Clone status.** Trace `AddSite` through the existing clone lifecycle and add a request-scoped progress reporter. Emit terminal failure and cancellation, and emit completion only after site registration succeeds. Adapt to desktop delivery through the bridge. Test two overlapping clone attempts and cancellation with an in-process Git fixture. Use the same status payload for the later cross-site activity work.
4. **Bridge and components.** Update generated bindings, shared bridge, Wails adapter and fake bridge together. Build `StatTile` and `OverviewCard` with explicit loading, unknown, stale and failed states. Accept navigation and refresh callbacks from the caller. Test the difference between zero and unknown, stale deploy display and indeterminate clone progress.
5. **Verify and review.** Run focused red–green tests, `pnpm test`, `go vet ./core/... ./desktop/...`, the cgo-free smoke build and binding regeneration. Ask a fresh Superpowers reviewer to check revision ordering, concurrent cloning, and offline behavior before any merge.

## Dependency

This can be built independently of taxonomies. Implement item 13 first to preserve the M6 order, then include a taxonomy draft in the overview fixture. Item 16 can reuse the snapshot and clone-progress contracts.
