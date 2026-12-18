# 0102: Site list grouping, health and activity

- Status: proposed
- Date: 2026-12-18
- Related: pressroom ADR 0050 (build marker and live check), pressroom `ui/app/src/home/homeModel.ts`, `core/api/activity.go`,
  `core/api/site_stats.go`; ADR 0014 (deploy providers), ADR 0043 (stateless read API), ADR 0063 (site overview),
  ADR 0088 (build marker), ADR 0099 (device state in iCloud).

## Context

The home screen should group sites as the old app did: Needs attention, Other sites, with per-site Drafts, Conflicts
and Health, and an activity feed. Pinning is a shell feature and is built later, so it is not decided here.

What pressroom does (`homeModel.ts`):

- **Attention, per site.** Red when the site has a conflict or its last deploy failed. Amber when it has health issues.
  Drafts never count toward attention.
- **Groups.** Pinned, then Needs attention (red and amber, sorted by severity), then Other sites. A search replaces the
  groups with one Matching group.
- **Activity.** A device log (`activity.json`, the newest 1000 events) of save, publish and sync operations, grouped by day,
  with runs of syncs collapsed. Failures are never collapsed. The log stays on the device.

What Omasiv already has:

- **Drafts, conflicts and health.** `SiteOverview` (ADR 0063) gives `draftCount`, `conflictCount` and `issues`. The
  issues cover the SEO, validation, missing, image and broken-link checks, and old drafts. Red and amber can be computed
  from these with no core change.
- **Deploy status.** `core/deploy` has read-only providers (ADR 0014), but no bridge function reports a site's last build.
  `BuildMarkerStatus` (ADR 0088) reports whether the generator's build marker is on, not whether the deploy succeeded.
- **Activity.** There is no activity log. The core is stateless per call (ADR 0043), so it keeps no record of what it did.

## Decision

1. **Grouping and columns: accepted and built, with no core change.** The shell calls `SiteOverview` for each site and computes the groups.
   Overview results are cached per site and refreshed when the site is fetched, because a cold load needs one overview
   per site. Red is `conflictCount > 0`; amber is `issues.count > 0`.

2. **Deploy failure (red).** Built in ADR 0103 (core bridge and shell). Originally it needed a core change: a bridge call that reports the last build of a site's deploy host. The
   site stores its deploy host and project in the shell (like its branch), and the call takes the host token per call.
   It makes network calls, so the list does not run it on every load; it runs on fetch or on demand.
   - Option A (proposed): add `SiteDeployStatus` to `core/bridge` with a wire type; it reads the provider's latest build.
   - Option B: leave deploy out of attention for now. Red is then conflicts only.

3. **Activity.** Built in ADR 0104, using option A. The options were:
   - Option A (proposed): **the shell keeps the log.** After each successful save, publish or sync call, the shell appends a
     row to a device-local log, using the call's `Reply` (its path and ref). The core stays stateless (ADR 0043), and the
     log stays on the device (as the read state does).
   - Option B: **the core keeps the log**, as pressroom does. The core would write an `activity.json` in a data folder the
     shell passes on each call. This makes the core stateful, against ADR 0043.

## Consequences

- With option 1 and option A for activity, the core changes are limited to the deploy-status bridge (option 2A).
- The overview cost grows with the number of sites. The shell caches by overview revision (`rev`), so a site that has not
  changed is not recomputed.
- Failures in the activity log are recorded as their own rows and are never collapsed (pressroom's rule).

## Verification

Decision 1 is built. `SiteStatus` and its attention rule are tested in OmasivKit; `SiteGroups` and the device health call
are tested in OmasivUI (a site with no clone reports why its counts are unavailable). The Mac and iOS Simulator apps
build. Decisions 2 and 3 are not built.
