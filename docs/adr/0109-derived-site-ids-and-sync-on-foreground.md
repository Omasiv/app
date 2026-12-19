# 0109: A site's id is derived from its repository, and the device syncs when it comes to the foreground

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Extends ADR 0099 (device state synced through iCloud).
- Related: ADR 0099, ADR 0097 (namespaces), ADR 0104 (activity)

## Context

A site got a random UUID on the device that added it. The sync merges records by that UUID (`DeviceState`
keys sites by `id`). So the same repository added on two devices became two sites. On 2026-12-19 the Mac
held two active `webxsid` records, and the iPad held one of them.

The iPad also showed the state only from its last launch. It merges with iCloud at launch and after its
own changes. It did not merge when the Mac changed while the iPad app was running, so crona was missing
until the iPad app was relaunched.

## Decision

1. **A site's id is derived from its repository.** The id is a version 5 UUID (SHA-1 name-based, RFC 4122)
   of the normalised URL, the branch and the drafts folder, in a fixed namespace (`SiteIdentity`). The URL is
   normalised by trimming, lowercasing, dropping a trailing `/` and a `.git` suffix. The same repository,
   branch and folder get the same id on every device, so the existing merge keeps one record.
2. **Existing records are migrated once, on load.** An active record whose id is not its derived id is
   replaced by a record with the derived id, and the old record is removed (tombstoned, so the removal
   syncs). If a record with the derived id already exists, the old one is only removed. Its clone folder
   moves to the new id's folder when that folder does not exist yet; otherwise the old clone is left in
   place and can be deleted by hand.
3. **The device syncs when the app comes to the foreground**, in addition to launch, its own changes and
   the iCloud change notification.

## Consequences

- Adding a repository that is already on another device adds nothing new: the id is the same, and the
  merge keeps one record. Adding one this device already has is refused with "already on this device",
  before any clone starts.
- A clone folder that existed before an add attempt is never deleted when the attempt fails. Only a copy
  the attempt itself made is removed.
- A repository can be on a site list once per branch and folder. Two sites on the same repository with
  different folders are still two sites.
- Removing a site on one device removes it on all of them. Adding it again on another device gives the
  same id, and the later update wins.
- Clone folders are named by site id, so a migrated site's clone is moved, not cloned again.
- Revisit: if a site needs two identities for the same repository, add a name to the key.

## Alternatives considered

- **Merge duplicates at sync time**: rejected. It must choose a winner and move clones, so it is harder to
  get right on every device.
- **Keep random ids and label duplicates by device**: rejected. It does not do what the user asked for.
- **Sync only at launch**: rejected. The iPad showed a stale list.

## Verification

- `SiteIdentityTests` (`OmasivSync`): equal inputs give equal ids; a different branch or folder gives a
  different id; the normalised URL is the same for `.git`, a trailing slash and host case; the id is a
  version 5 UUID.
- `SiteIdMigrationTests` (`OmasivSync`): an old record is replaced by the derived one, a record already on
  its derived id is left alone, an existing derived record is not duplicated, and removed records are not
  moved.
- `AppModelTests` (`OmasivUI`): a site seeded from the legacy list gets its derived id on load; the two
  tests that seeded random ids now use the migrated site.
- Results on 2026-12-19: `swift test` in `OmasivSync` 25 tests pass; `swift test` in `OmasivUI` 77 tests
  pass; the iOS Simulator (iPhone 17) and macOS builds succeed.
- On device: not yet. Follow-up: on the Mac and the iPad, check that webxsid is one record and that the
  migrated clone is found; background the iPad app, change a site on the Mac, bring the iPad back and check
  the change appears.
- Not yet built: the onboarding wait for iCloud on a new device. It is the second half of the earlier
  request and has its own decision (wait with a timeout, or show onboarding first), so it is left for a
  separate ADR.
