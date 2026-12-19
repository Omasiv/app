# 0116: The site list on the Mac and iPad is a grouped page, with one column header and the main action as glass

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Related: ADR 0102 (sites grouped by attention), 0107 (iPad sidebar), 0115 (grouped settings forms)

## Context

The site list was a plain list. The column titles (Drafts, Conflicts, Health) were repeated in each attention group's
header, and the groups were not visually separated from the page. Apple's own lists on the Mac and iPad, and the
settings ADR 0115 moved to, are grouped: each group is a card, with one header above it.

## Decision

1. **The Mac and the iPad show the site list as a grouped page.** Each attention group is a card (a grouped section)
   with its own header. The page takes the app's palette, as the settings do.
2. **The column titles appear once**, in a header row above the first group. Their widths match the rows, so each
   number sits under its name.
3. **The main action in the toolbar ("Add site") is glass** where the system provides it, and a bordered prominent
   button otherwise. Toolbar items keep the system's own chrome.
4. **The phone and the Duo keep the plain list** until their turn. The grouping rule is on the target, so the phone and
   the Duo are not changed by this decision.

## Considered

- **A native `Table`.** It gives sortable columns, but it cannot group the sites by attention (ADR 0102) without giving
  that up. Rejected for now.

## Verification

- `swift test` in `OmasivUI`: 92 tests pass.
- Builds: the Mac (with signing on, as Xcode builds it), the iPad Air 11-inch (M4), the iPhone 18 Pro Max and the iPhone
  Duo.
- On device: the Mac and the iPad show cards per group, with one header row of column titles, and the Add site button
  is glass. The phone and the Duo list is unchanged.


## Amendment: the list uses the overview's measure

A `Form` caps its own width, so the grouped list was narrower than the overview's column whatever padding was set
around it. On the Mac and iPad the cards are now drawn in a scroll view with the overview's measure: a 900 pt column
with 24 pt of padding. The cards keep the settings' palette (`Palette.sunk` rows on `Palette.page`). At a 1154 pt
window, the card edge now sits at 151 pt from the window edge, the same as the overview's content.
