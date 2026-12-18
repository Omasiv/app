# 0104: Activity log kept on the device by the shell

- Status: accepted
- Date: 2026-12-18
- Deciders: Siddharth Mittal (chose option A in ADR 0102)
- Supersedes: none
- Related: ADR 0043 (stateless read API), ADR 0099 (device state in iCloud), ADR 0102 (site list, decision 3), pressroom
  `core/api/activity.go` (its device log, kept by the core, for reference only).

## Context

The home screen should show what happened recently: a site added, a sync, a save, a publish, and any that failed.
Pressroom keeps this log in the core (`activity.json`, newest 1000 events). The core here is stateless per call (ADR
0043), so the record belongs with the shell.

The calls the shell makes that change something today:

- `SiteClient.clone`, when a site is added (`AppModel.addSite`).
- `SiteClient.fetch`, from the Fetch button on the site detail screen (`SiteDetailView`).

There is no save or publish call in the shell yet. Reads (overview, collections, entries, deploy status) change nothing
and are not logged. Sign-in is not a site operation and is not logged.

## Decision

1. The shell keeps the log in `shell/activity.json` under the data directory. It is not in the synced device state: it
   stays on this device, as the read state does (ADR 0099).
2. Each event has an `id`, `at`, `kind` (`save`, `publish` or `sync`), `siteID`, `siteName`, `ok` and `message`. A clone
   and a fetch are both `sync`. A failed call is recorded with `ok: false` and the error's text.
3. The log keeps the newest 1000 events. Older ones are dropped when a new one is written.
4. The shell records an event after each successful or failed save, publish or sync call. Reads are not recorded.
5. The home screen shows the newest events grouped by day. Runs of successful syncs collapse into one row with a count.
   A failure is never collapsed, so it always has its own row.
6. The core is not changed. The log is written only by the shell, through `AppModel`, so every call that is recorded
   goes through one place.

## Consequences

- The core stays stateless (ADR 0043), and the log's format is the shell's alone.
- The log shows only what the shell does. Until a save and a publish screen exist, the home screen shows adds, fetches
  and their failures.
- A device's log does not reach its other devices. That is intended: it is a record of this device's work.
- A new save or publish call must be recorded where it is made, through `AppModel`, or it will be missing from the log.
  Review new call sites for this.
- Revisit trigger: if the user wants one history across devices, the log moves into the synced device state, and the
  size limit must then be set for the sync store's quota.

## Alternatives considered

- **The core keeps the log, as pressroom does**: the core would write a file in a folder the shell passes on each call.
  Rejected: it makes the core stateful, against ADR 0043.
- **Log every call, reads included**: the list would fill with overview reads that changed nothing. Rejected.
- **Put the log in the synced device state**: it would grow on every device and sync through iCloud's small key-value
  store. Rejected for now; see the revisit trigger.

## Verification

- `OmasivKitTests/ActivityLogTests`: appending keeps the newest 1000 events and the order, and a log file from an empty
  folder loads as empty.
- `OmasivUITests/ActivityGroupsTests`: events group by day, runs of successful syncs collapse, and a failure is never
  collapsed.
- The Mac and iOS Simulator apps build.
