# 0114: With Settings open, the Mac's and iPad's sidebar becomes the settings' nav

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Amends: ADR 0112 and 0113 (the Mac and iPad show Settings as a page in the detail column)
- Related: ADR 0107 (sidebar layout), 0111 (split column)

## Context

The older Wails desktop app (`pressroom/ui/app/src/shell/Sidebar.tsx`) changes its sidebar when Settings opens. The site
list and the site header give way to the settings' nav: an account header, then the settings groups as rows. The
selected group is highlighted, and its page shows beside the sidebar. "Back" returns to the sites. Omasiv's Mac and
iPad sidebar kept the site list while Settings was open, so the groups had to be reached from a second list in the
detail column.

## Decision

1. **With Settings open, the sidebar is the settings' nav.** It shows "All sites" to go back, a header with the account
   name and a count of accounts and sites, then the groups: Accounts, and App with Sync & offline.
2. **The selected group is highlighted** in the sidebar, and its page shows in the detail column. The detail column shows
   the page directly, not a root list: the sidebar is the list.
3. **Settings is a footer at the foot of the sidebar** (a gear and the word "Settings"), pinned below the list. It is
   hidden while Settings is open, because the header above the groups already shows the account. The footer shows the
   account's name nowhere. (Amended: the first version used the account name as a list row.)
4. The phone and the Duo keep the root list of rows (ADR 0113). The split on the Duo's full open is unchanged.

Amendment (2026-12-19) to decision 3: the Settings footer shows only on the app's own pages, All sites and Activity. With
a site open it is hidden, because that sidebar has the site's own Settings.

Amendment: the phone's tab that opens Settings is labelled "Settings" with the gear icon, as the Mac and iPad footer is.
A narrow iPad window uses the phone's tabs, so it shows the same tab.

## Consequences

- Moving between settings groups is one click in the sidebar on the Mac and iPad.
- The detail column has no root list on the Mac and iPad. Adding a settings group means adding a row to the sidebar's
  settings nav and a case to `SettingsRoute`.

## Verification

- Builds for the macOS, iPad Air 11-inch (M4), iPhone 18 Pro Max and iPhone Duo simulators. The package tests pass (92).
- On device: check the iPad and Mac sidebars with Settings open (the groups change, the selected one is highlighted, "All
  sites" returns to the list) and with a site open (unchanged).
