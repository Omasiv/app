# 0119: Removing a site from the list marks it removed in the device state and keeps its clone on the device

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Extends ADR 0099 (device state synced through iCloud) and ADR 0109 (derived site ids).

## Context

The site list can offer Remove from This Device. A site is listed from the device state (`DeviceState.sites`), and the
state syncs through iCloud to the user's other devices. A site has two parts on the device: its record in the device
state, and a clone folder of its repository. The clone can hold commits and drafts that were never published, so
deleting it can lose work.

A record that is simply deleted would come back: the merge keeps the record from the other device that still has it.
ADR 0099 already has a tombstone: `SyncedSite.removed`, kept so a removal reaches the other devices.

## Decision

1. **Remove marks the site's record `removed`** and sets `updatedAt` to now, then syncs (`AppModel.removeSite`). The
   merge picks the later record, so the removal reaches the other devices, and it survives a device that still has the
   site listed.
2. **The clone folder stays.** Removing a site does not delete its folder: the folder may hold commits or drafts that
   were never published, and nothing in the list tells the user they are there. Adding the same repository again reuses
   that clone (ADR 0109, `addSite` keeps an existing clone).
3. **The menu asks first.** Remove is destructive, so the list shows a confirmation that says the site leaves this device
   and the user's other devices that sync, and that its folder stays.
4. **Re-adding a removed site** is a new record with a newer `updatedAt`, so it wins over the tombstone on every device.

## Considered

- **Delete the clone too.** Frees disk space, but can lose unpublished work. Rejected: the way back matters more than the
  space. A later "Delete local copy" can be a separate, explicit action.
- **Delete the record.** The record would return from the other devices. Rejected: the tombstone already exists.

## Consequences

- A removed site leaves the list on every device that syncs.
- A site removed while its page is open closes that page: the phone goes back to the app's tabs and the split view goes
  back to the sites list. Remove is in the list's context menu and, on the phone, its trailing swipe actions.
- Turning iCloud sync off on the device keeps the removal on the device only, the same as any other change (ADR 0110).

## Verification

- `AppModelTests`: `RemoveSiteTests` covers a removed site leaving the list and being recorded as removed in the device
  state, and that the clone folder is not touched.
- Builds: the Mac, iPad and iPhone.
