# 0113: Settings is a root list of rows, each row a page; the Duo's book posture shows the page beside the list

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Amends: ADR 0112 (the settings page). The page is now a root list that opens its own pages, as the React Native app
  does (`mobile/app/(tabs)/settings/index.tsx`: one grouped card of rows, each opening its own page).
- Related: ADR 0105 (registry), 0110 (sync), 0111 (split column)

## Context

ADR 0112 put accounts and sync in one long page. The React Native app keeps the settings as a root card of rows, and
each row opens its own page: Git accounts, Sync, and so on. On the Duo's partial open, the page showed one column, where
the posture calls for the list and the detail side by side. The page also ignored the app's palette: the grouped list
used the system background.

## Decision

1. **The settings root is a card of rows.** Each row names a group and shows its state in one line: Accounts (how many
   signed in), Sync & offline (On or Off). Rows use the app's palette (`Palette.page` behind, `Palette.sunk` for rows).
2. **Each row opens its own page.** Accounts lists the signed-in accounts and the sign-in actions; the sign-in screens
   are pushed from it. Sync & offline holds the iCloud switch, the last merge time, "Sync now", and any problem.
3. **The registry gives the root its shape.** The phone and the Duo's cover are one column that pushes. The Duo's book
   posture, in landscape, is a split at the hinge: the root list on the left and the selected page on the right. Portrait
   is one column on every target. The Mac, iPad and the Duo's full open keep one column for now; they are built next, in
   the order the user set (iPhone first, then iPad, then Mac).
4. **The open page is marked in the list.** On a split, the row for the open page takes the accent tint, as Apple's
   Settings marks its selected row.
5. **The Duo's full open splits too.** The `tablet` family is shared with the iPad, so in landscape the iPad's settings
   split the same way. A page inside the Mac's or iPad's sidebar detail column is one column (ADR 0111), so it is not
   split again inside the column.
6. **The palette applies everywhere the settings draw.** The grouped system background is hidden and the app's colours
   are used, as the site pages do.

## Consequences

- The Duo's partial open now splits the settings, as the registry requires for the book.
- The Mac still shows one column; that is a known gap until its turn. The iPad's sidebar detail is one column for now.
- Pressroom's remaining settings groups (appearance, notifications, about, site settings) add rows and pages later, on
  the same root.

## Verification

- `swift test` in `OmasivUI`: the registry has a shape for every screen on every target (`LayoutRegistry.missing()`).
- Builds for the iPhone, the Duo, the iPad and the Mac.
- Results on 2026-12-19: `swift test` in `OmasivUI` 92 tests pass, including the settings registry tests. Builds
  succeed for the macOS, iPad Air 11-inch (M4), iPhone 18 Pro Max and iPhone Duo simulators.
- On device: not yet. Check the iPhone's root and pages first, then the Duo's cover and book (landscape split, portrait
  single).
