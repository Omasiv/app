# 0037: Cross-site activity and global search

- Status: accepted (2026-11-19)

## Context

M6 items 16 and 17 add device-wide activity, site counts and search. SiteOverview already reads local draft/conflict counts and cached health/deploy results (ADR 0036). Clone progress is request-scoped and transient. The palette supports async sources and prefix filtering (ADR 0025). These features share local site discovery and repository snapshots.

## Approaches

- Persist activity and search in a database updated after each command. This supports fast startup but adds a dependency, migrations and transactional coordination with Git operations.
- Persist a small activity log and derive search indexes from repository revisions in memory. Git remains authoritative and the index can recover after restart or a missed notification. Use this approach for the first slice.

## Decision

### Activity and counts

Keep a device-local, versioned activity file under the app data directory. Retain the newest 1,000 events globally. Serialize concurrent appends and replace the file atomically. Each event has a stable ID, site ID, time, kind, optional draft name and entry reference, and changed-file count. Store short operation labels and identifiers. Exclude content bodies, remote URLs, credentials and raw errors.

Record successful saves that changed files, publishes, discards, site additions and syncs that changed local or remote draft state. Empty background syncs produce no events. A multi-file operation such as a taxonomy edit produces one event. Clone phases continue through the existing transient progress channel; a successful registration adds one persistent site-added event.

Append after the authoritative operation succeeds. If the activity write fails, preserve that operation's successful result and report activity availability separately through the activity query. This avoids prompting a retry of an already completed save or publish. The log is an activity feed with bounded retention; it cannot guarantee recovery of an event lost during a process crash between the Git operation and the append.

ListActivity supports site filtering and bounded pagination. Its cursor binds to the filter and event ordering. A malformed or mismatched cursor requires restarting the listing. Site removal removes that site's events. Removed sites are excluded from reads even if cache cleanup fails.

ListSitesWithStats reuses SiteOverview. Each row carries its site, optional overview and an availability reason. A missing or damaged clone leaves other site rows usable. Multi-file drafts count once. Counts remain available offline from local state.

### Search source and scope

Search locally available entry titles and plain body text, schema-declared tag-like string lists, and site names. Tag hits retain collection and field identity. SearchAll accepts literal text, an optional site scope, requested kinds and a result limit. Queries are limited to 200 Unicode characters; the default result limit is 30 and the maximum is 100. Reject oversized queries and invalid scopes explicitly.

Use the effective local content view: a draft replaces its published entry, draft-only entries are included, pending deletes are excluded and moves use the destination. Apply every draft's touched entry paths, including taxonomy drafts. If competing drafts supply different versions of a path, report ambiguous coverage for that path rather than selecting an arbitrary version. Published-only search can be a later addition if needed.

Rank exact title matches first, then title prefixes, remaining title matches, tag matches and body matches. Break ties by stable site ID, entry path and result kind. Match text case-insensitively while retaining stored spelling for display and navigation. Return plain snippets and let React escape them. Results never contain rendered HTML.

### Index freshness and concurrency

Keep derived per-site indexes in memory. Identify a snapshot by the published revision, the sorted draft names and tips, and the schema revision. Check the fingerprint for every query. Activity events may prompt invalidation, but correctness depends on Git revisions.

Build a replacement snapshot under the site's repository lock, including schema and effective draft content. Release the lock before ranking. Before returning results, check that the indexed fingerprint and live site membership still match. If a site changed during indexing, retry once; if it changes again, omit its results and report incomplete coverage. Never use a revision filesystem while repository writes can run concurrently.

Bound index storage to the currently registered sites and replace obsolete snapshots. Site removal evicts its index. Process restart rebuilds indexes lazily. Index data remains on this device and is never synced or sent to a host.

Search does not fetch absent blobs or hydrate Git LFS objects. Return per-site coverage for unreadable entries, ambiguous draft paths, enumeration limits and unavailable clones. One site failure leaves other results usable. An incomplete query response must not be presented as an exhaustive no-results answer. Honour context cancellation during enumeration and ranking.

### Palette and components

Provide reusable ActivityRow, SiteCard and CloneProgress components. Reuse the ADR 0036 progress payload and existing design primitives. Components accept navigation callbacks and expose unknown counts and unavailable state.

Add reusable palette sources for entry search, # tags and @ sites through the existing source registry. Preserve > action filtering and latest-query handling. Results invoke callbacks with structured site, entry or taxonomy references after the palette closes. Later screen integration determines the destination for taxonomy navigation.

### Delivery

Implement activity and counts before search on one feature branch, with focused commits. Update core API, generated Wails bindings, shared bridge, desktop adapter and fake bridge together. Record the component status in the build list after verification. Home redesign, Reader search and remote history search remain separate milestones.

## Verification

Use in-process Git and HTTP fixtures with deterministic clocks. Test activity retention, restart, concurrent appends, filtered pagination, removal, empty sync and failure after a successful operation. Test site stats with unavailable clones and multi-file drafts.

Test search ranking, Unicode and punctuation, scopes, query limits, draft overlays, taxonomy edits, moves, deletes, concurrent saves, restart and site removal. Verify missing blobs and ambiguous drafts produce partial coverage. Test prefix parsing, stale async responses, navigation callbacks and keyboard activation in the palette.

Run the repository verification commands and request a fresh Superpowers review of the whole branch before requesting local merge approval.
