# 0099: Device state in iCloud: accounts, sites and sign-in tokens

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0011 (secrets live in the shell's store), ADR 0095 (shared Swift packages), ADR 0096 and 0082 (sign-in
  tokens), ADR 0097 (site list, dev data folder).

## Context

A user who signs in and adds a site on a Mac should not have to do it again on their iPhone or iPad, and the reverse.
The state that makes this true is the list of signed-in accounts and the list of sites, plus the sign-in tokens that
let each device reach the repositories.

The data differs in what it is:
- **Accounts and sites** are small, non-secret metadata: a host, a username, a site name and URL, an optional live
  address.
- **Tokens** are secrets. They must be encrypted end to end and must not sit in a file.

## Decision

1. **A standalone Swift package, `OmasivSync`,** holds the sync. It depends only on Foundation and Security, so the
   app, the shared UI and later a command-line tool can all use it. It contains no screens.
2. **Metadata goes in iCloud key-value storage** (`NSUbiquitousKeyValueStore`) as one JSON value, `DeviceState`:
   - `accounts`: one record per host (provider, host, username, updated time, removed flag).
   - `sites`: one record per site ID (name, URL, optional live address, updated time, removed flag).
   - `DeviceState` is 1 MB or less in practice; the key-value limit is 1 MB per store.
3. **Merging is a pure function** `DeviceState.merged(_:_:)`. For each record, the one with the later update time
   wins, and a removal is a record with the removed flag set. The merge is commutative, associative and idempotent, so
   two devices that change different things both keep their changes, and a repeated sync changes nothing.
4. **Tokens go in iCloud Keychain** as synchronizable generic-password items (`kSecAttrSynchronizable`). Apple encrypts
   them end to end. The sync package stores each one as JSON under its host, and nothing secret goes in the key-value store.
5. **Dev isolation (ADR 0097).** A debug build uses the key `omasiv.device-state.dev.v1` and the keychain service
   `app.omasiv.git.dev`. A release build uses `omasiv.device-state.v1` and `app.omasiv.git`. The app passes the namespace in;
   the package has no default.
6. **Local copy.** Each device keeps the merged state in its own data folder, so the app starts with the last known list
   when iCloud is not signed in or not reachable. Changes made offline are merged when the store next synchronises.
7. **Clones are per device.** A site synced from another device has no clone here until the user sets it up on this
   device. The site list shows it as not set up, and a clone runs from the site's detail screen.

## Consequences

- Sync needs the app to be signed in to iCloud, and the app needs the iCloud key-value and keychain entitlements. An
  unsigned local build (`CODE_SIGNING_ALLOWED=NO`) keeps its state on that device only.
- A removal is kept as a tombstone for a site or account. Tombstones are not pruned yet.
- Live address is a field of the site record, validated as an http or https address.

## Verification

- `OmasivSync` tests: the merge (later wins, removal, commutativity, idempotence), the key-value round trip with an
  in-memory backing, and the namespaces keeping dev and release apart. None of them uses iCloud.
- The app builds for macOS and the iOS Simulator. Syncing between two real devices is checked by hand, with both signed
  in to the same iCloud account.
