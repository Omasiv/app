# 0122: Sites and sign-in records sync through CloudKit, not the iCloud key-value store

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: ADR 0099 for the transport only (the merge rules, tombstones and per-device namespaces stay). Amends ADR 0110
  (restore) and ADR 0121 (the sign-in note).

## Context

Device state (sites and account records) syncs through `NSUbiquitousKeyValueStore`. The store has no way to force a
sync: `synchronize()` saves locally, and the system sends and receives changes on its own schedule. In testing, a site
removed on the iPad reached the Mac minutes late, or not at all until the Mac was relaunched. Sync Now cannot fix that.

CloudKit's private database pushes changes to the other devices through subscriptions, and a device can fetch changes
on demand. That gives a change on one device a path to the others that does not depend on the key-value store's schedule.

## Decision (proposed)

1. **One record holds the device state.** A record of type `DeviceState` in the private database, in a custom zone
   `OmasivState`, with record name `state.v1` (release) or `state.dev.v1` (debug, ADR 0097). Its payload is the same JSON
   the key-value store holds today, in a `Data` field. The merge rules (ADR 0099) do not change.
2. **Saves are conditional.** A save sends the record's change tag. If the server reports a conflict, the device fetches
   the record, merges it with its own state, and saves again. No change is lost (the merge keeps both sides' records).
3. **Changes arrive by subscription.** A `CKDatabaseSubscription` on the zone sends a silent push when the record
   changes. The app also fetches changes when it becomes active, so a missed push is caught on the next foreground.
4. **Sync Now does a real round trip:** it fetches the record from the server, merges, and saves. Its label is then true.
5. **The key-value store is read once, for migration.** On the first run after the change, the app merges the key-value
   state into the CloudKit record, then stops writing the key-value store. The key-value copy is left in place.
6. **Sign-ins stay in the keychain** (ADR 0110, 0121). CloudKit carries only the device state, never a token.
7. **Container:** `iCloud.com.omasiv.app`, the CloudKit service, and the push entitlement. The container must exist in the
   Apple Developer account before the app can sync. Debug builds use the same container with the `dev` record name.

## Considered

- **Keep the key-value store and poll.** Cheaper to build, but the latency stays at the store's schedule, and polling
  costs battery. Rejected.
- **One record per site.** Smaller saves and fewer conflicts on a busy list, but many more fetches and a harder merge to
  get right. Deferred: the state is small (tens of records), so one record is enough for now.
- **A third-party sync service.** Rejected: the data stays in the user's iCloud (ADR 0003, the file-over-app principle).

## Consequences

- The app needs iCloud and push entitlements in both targets, and a CloudKit container set up in the developer account.
- The sync layer becomes asynchronous: `DeviceStateStore` takes a state backing with async calls instead of the
  synchronous key-value protocol. The tests use an in-memory backing.
- Users on iOS and macOS sign in to iCloud; without it, sync stays off on the device, as it does now.

## Steps (after approval)

1. Create the container in the developer account (or let automatic signing create it), add the entitlements.
2. Add the `StateBacking` protocol, a key-value adapter (for migration and tests), and a `CloudKitStateBacking`.
3. Make `DeviceStateStore` async, and move `AppModel` to it. Keep every merge test passing.
4. Migration from the key-value store, with a test that the old state is merged once.
5. Test on the iPad and the Mac: a removal on one reaches the other without relaunch.

## Verification

- Package tests: the merge, migration and conflict paths, with the in-memory backing.
- Device: the removal and the sign-in note from ADR 0119 and 0121 reach the other device in seconds, with the app in
  the foreground on both.

## Implementation status (2026-12-19)

Done:
- `StateBacking` with `CloudKitStateBacking` (private database, zone `OmasivState`, record `DeviceState`, the change tag
  as the version), `KeyValueStateBacking` (migration and tests) and `MemoryStateBacking` (tests, with simulated conflicts).
- `DeviceStateStore` is async. A save that loses a race is merged and retried up to 5 times, then fails with
  `DeviceStateError.conflict`.
- One-time migration: `AppModel` merges the key-value list on the first load, then writes `shell/cloudkit-migrated`.
- Entitlements in both targets: container `iCloud.com.omasiv.app` and service `CloudKit`.
- Tests: the sync package has 31 passing tests, including the conflict retry and the migration read. The OmasivUI package
  has 96 passing tests. Mac, iPad and iPhone debug builds succeed.

Also done:
- **Push subscription (step 3).** `CloudKitStateBacking` creates a `CKRecordZoneSubscription` on the zone with
  `shouldSendContentAvailable`, when the zone is first used. The app registers for remote notifications on launch
  (`AppDelegate` in `MyApp.swift`) and `CloudChanges.received()` refreshes the model on each push. The entitlement
  (`aps-environment`) and the `remote-notification` background mode are in place.

Not done:
- **Live test on device (step 5).** Not yet run. It needs each device signed in to iCloud, and the push must reach the
  other device with the app in the background. Also check that a push arriving on iPad reaches the Mac.
- **Production schema.** The debug build writes to the development environment. The record type and zone must be
  deployed to production before a release.
- **Restore keychain (-50).** Unchanged by CloudKit; the sign-in note in ADR 0121 covers it.

## Amendment (2026-12-19): the device's own list comes first

With sync on and no iCloud account (a simulator, or a signed-out device) or no network, the first CloudKit call failed
before the saved list was shown. The app then stopped at "Could not read your sites".

1. The device's copy is written and shown before iCloud is contacted. An iCloud failure is kept as the model's problem,
   which the sync settings show.
2. A change the user makes (adding or removing a site, a deploy setting, a sign-in) succeeds once it is saved on the
   device. The next sync sends it.
3. Only a list that cannot be read from the device stops the app. With no saved sites, the onboarding shows.
4. A refresh that arrives before the list is read does nothing, so it cannot replace the list with an empty one.
   Turning sync on and "Restore from iCloud" still report a failure.

Tests: `UnreachableICloudTests` (OmasivUI).
