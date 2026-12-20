# 0137: The Library's list is a panel, and each pane has its own buttons

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0105, 0115, 0132, 0135

## Context

With the list beside the open item, both were on one surface. On the open Duo the system puts every toolbar button in one side rail,
so the list's and the note's buttons were mixed there, and the search field was over the note while it searched the list.

## Decision

1. **The list is on a rounded panel** where there are two columns, and the open item has the plain page. The switch and the search
   field are at the top of the panel. On the open Duo the panel has the same gap at its three outer sides, and its outer corners
   follow the device's.
2. **On the open Duo each pane shows its own buttons** and the navigation bar is hidden, so the rail has only the app's tabs. The Mac
   and the iPad keep the buttons in the window's toolbar.
3. **The sync line is at the foot of the list**, says what is waiting, and is the sync button. It has a strip of its own, so no row is behind it. This holds in one column too.
4. **The scratchpad is a card** over the notes. A note has its date at the right. The open row is a rounded highlight.

## Consequences

- `ListPanel`, `PanelSearchField` and `PageButtons` can be used by other pages with two columns.
- In one column the system's search field and toolbar stay.

## Verification

`LibraryTests` (the sync line) in OmasivUI. How it looks is checked by the user on the devices.
