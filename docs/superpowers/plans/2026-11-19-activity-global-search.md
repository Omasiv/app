# Cross-site Activity and Global Search Implementation Plan

**Status** — Implemented and verified.

**Goal** — Deliver M6 items 16 and 17 in one branch, with focused commits and one fresh review at the end.

**Spec** — docs/plan.md section 11, ADR 0025 and ADR 0036. The proposed contract is recorded in docs/adr/0037-cross-site-activity-and-search.md; accept it before product implementation.

## Architecture and decisions proposed

Use a bounded device-local activity log and a lazy in-memory search index derived from local repository revisions. Reuse SiteOverview for counts and the existing clone lifecycle for progress. Search reads local content and never fetches missing blobs. The index can be rebuilt after restart; activity is persisted across restart. No new dependency is expected.

A persistent search database would reduce cold-start scanning but introduces migrations and another source of state to reconcile. Start with the derived index, expose partial coverage and measure scan cost before choosing a database.

### Activity

Record successful local saves, publishes, discards, syncs with actual changes, and site additions. Capture failure as operation status where the caller already receives an error. Avoid an activity entry for each empty background sync. A bulk taxonomy draft produces one event carrying its changed-file count.

Each ActivityItem contains a stable ID, site ID, time, kind, optional draft name and entry reference, and changed-file count. Store identifiers and short operation labels. Exclude content bodies, raw errors, remote URLs and credentials. Keep at most 1,000 events globally. Removing a site removes its events and cached search data.

Append after an operation succeeds. A log-write failure must not turn an already successful publish or save into an apparent failed operation that encourages a duplicate retry. Return activity availability separately from authoritative operation results. Concurrent appends use one lock and an atomic versioned file write.

### Search

Search entry title and plain body text, exact stored tag values and site names. Include the effective local draft version of an entry, draft-only entries and taxonomy drafts. A pending delete removes that entry from effective search results. A pending move uses its destination.

Index each site against a fingerprint containing the published revision, sorted draft names and tips, and schema revision. Recheck the fingerprint on every query. Build replacement indexes off to the side and swap them only when their fingerprint still matches. Saves, syncs and publishes therefore invalidate by revision, even if an activity write failed. Site removal excludes the site before results are returned.

Bound queries to 200 Unicode characters and return at most 100 results, default 30. Treat user input as literal text. Rank exact title matches, title prefixes, remaining title matches, tags, then body matches, with stable site/path tie-breaking. Return plain snippets for safe React rendering. Do not interpret body snippets as HTML.

Use a scoped query with all-sites or one-site selection and entry/tag/site kinds. Preserve the palette's existing action behavior. Add an async all-sites Entries source and prefix sources for # tags and @ sites. A tag result invokes a navigation callback carrying site, collection, field and term, so the later screen integration can choose its destination.

Report unreadable entries, truncated scans and unavailable sites in response coverage. One damaged or missing clone leaves results from other sites usable. Unknown coverage cannot be presented as an exhaustive no-results answer.

## Task 1 — Activity store and event hooks

**Files** — Create core/api/activity.go and core/api/activity_test.go. Modify successful-operation boundaries in content_save.go, content_publish.go, taxonomy.go, api.go and site_remove.go.

**Interface** — ListActivity(query ActivityQuery) (ActivityPage, error). Query carries optional site ID, cursor and limit. Cursor binds to its site filter and event ordering. ActivityPage carries items, next cursor and availability information.

- [ ] Write tests for restart persistence, retention, concurrent append, filtered pagination, removal and harmless cache-write failure after a successful save.
- [ ] Run the focused tests red, implement the store, and run them green.
- [ ] Add event hooks and tests proving one event per bulk operation and no event for empty sync. Verify credentials and raw error text do not enter the file.
- [ ] Commit this stage with the M6 reference.

## Task 2 — Cross-site counts and components

**Files** — Create core/api/site_stats.go and tests. Add ui/app/src/activity/ and mirrored tests.

**Interface** — ListSitesWithStats() (SiteStatsPage, error). Each row contains SiteSummary, optional SiteOverview, and an availability reason. Reuse the existing overview cache and conflict calculation. Return a partial page if one clone is unavailable.

- [ ] Write fixture tests for multiple sites, one missing clone, bulk drafts counted once and offline use. Observe red, implement, then verify green.
- [ ] Build ActivityRow, SiteCard and CloneProgress using existing UI primitives and the ADR 0036 payload. Cover unknown counts, partial status, indeterminate progress and navigation callbacks.
- [ ] Update bridge types, Wails adapter, fake bridge and generated bindings together. Commit this stage.

## Task 3 — Revision-aware search index

**Files** — Create core/api/search.go, core/api/search_index.go and matching tests. Reuse Markdown plain-text conversion, entry enumeration and draft views. Keep index entries private to the service.

**Interface** — SearchAll(ctx context.Context, query SearchQuery) (SearchPage, error). SearchQuery carries text, optional site ID, kinds and limit. SearchPage carries typed hits and per-site coverage. Hits carry site ID, kind, title, snippet and an entry or taxonomy navigation reference.

- [ ] Write tests for title/body/tag/site matching, ranking, literal punctuation, Unicode, empty queries and limits. Run red, implement minimal ranking and verify green.
- [ ] Test draft-only entries, deletion/move, taxonomy drafts, stale rebuild during a save, sync invalidation, site removal and missing blobs. Build under repository locks, release locks before ranking, and validate the live site set before returning hits.
- [ ] Test that one failing site preserves other results and marks incomplete coverage. Commit this stage.

## Task 4 — Palette sources and bridge

**Files** — Extend ui/bridge/src/types/, bridge.ts, desktop/frontend/src/bridge/wails.ts and ui/app/test/support/fakeBridge.ts. Add an app palette source module and mirrored tests. Reuse ui/palette source registration, parsing and latest-query handling.

- [ ] Add tests for # tags, @ sites, default entry search, explicit site scope, stale async responses and keyboard activation. Preserve existing command results and > actions.
- [ ] Regenerate bindings, implement adapters and fake data, then register reusable sources with navigation callbacks. Global shell redesign remains in the integration phase.
- [ ] Verify type checking and focused palette tests. Commit this stage.

## Task 5 — Verify and fresh review

- [ ] Run pnpm test, go vet ./core/... ./desktop/..., CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/ and git diff --check. Regenerate bindings and verify stable output.
- [ ] Request a fresh Superpowers review of the entire branch against ADR 0037 and this plan. Focus on persistence failure after successful operations, index freshness, draft overlays, concurrent site removal and partial coverage.
- [ ] Fix important findings with regression tests and rerun affected checks. Update docs/plan.md and the handoff, then request local merge approval.

## Scope and open decisions

The proposed log retains 1,000 events, and search uses the effective local draft view. These are implementation defaults for review. Activity is local to this device. Reader items, remote history search and a rebuilt Home screen belong to subsequent work.
