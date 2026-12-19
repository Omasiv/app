# 0112: App settings are one sheet with tabs grouped as the app's own, and Sync & offline is the first

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Related: ADR 0110 (iCloud sync is a device setting), ADR 0111

## Context

The iCloud switch sat in the account menu, and the phone had no settings at all. Pressroom groups its settings
into accounts, app and site (`ui/app/src/settings/settingsTabs.ts`). Omasiv takes the device and user settings first,
with its own names where the products differ.

## Decision

1. **App settings is a page, not a sheet.** The phone's Account tab is the settings page. On the Mac and iPad the
   account name at the foot of the sidebar opens it in the detail column.
2. **The page holds accounts and sync.** Accounts lists the signed-in accounts and the sign-in actions. Sign-in screens
   are pushed onto the page and return to it. Sync & offline holds the iCloud switch, the last merge time, a "Sync now"
   action and any sync problem.
3. **Offline has no queue to show.** Changes are kept on the device as local commits and sent on sync or publish (ADR
   0003), so the tab says that in one line rather than showing a queue.
4. **Later groups** (site settings) follow on the same page. Pressroom's names are used where they fit Omasiv: "Sync &
   offline", not "Sync and offline" in the title.

Amendment (same day): the first version put the settings in a sheet and kept the Account tab for sign-in. The user
found that a sheet is a popup, and that the account tab should be the settings itself. The sign-in sheets are replaced
by pushed screens on the page, so adding an account is part of settings, not a separate workflow.

## Consequences

- The iCloud switch is one tap from the Account tab on the phone, and from the account name on the Mac and iPad.
- The sign-in sheets for the Mac and iPad are gone; sign-in is pushed on the settings page.

## Verification

- `ICloudSyncGateTests` (`LastSyncedTests`): no merge time while sync is off; turning sync on records one.
- Builds on 2026-12-19, after the amendment: macOS; iPad Air 11-inch (M4); iPhone 18 Pro Max (a phone size); iPhone
  Duo. The package tests pass (88).
- Not verified: the screens themselves on each device. The layouts are chosen by the registry (ADR 0105, 0108), and
  they still need a visual check on each target before this is called done.
