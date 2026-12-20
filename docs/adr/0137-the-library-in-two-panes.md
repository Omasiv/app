# 0137: A list beside its open item is a panel, and each pane has its own buttons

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

5. **The site list is the same panel on the open Duo**, partly and fully open, in landscape. Its header has Refresh, Add site, and the
   button that closes the open site. The site's pages show their one button at the top right. The panel is 40 per cent of the width
   when the Duo is fully open, as the Library's is, and half of it at the hinge. The Mac and the iPad keep the grouped page
   (ADR 0116).

## Consequences

- A page names its button once, with `pageAction`, and it is in the toolbar or in the page.

- `ListPanel`, `PanelTitle`, `PanelSearchField` and `PageButtons` are shared, for other pages with two columns.
- In one column the system's search field and toolbar stay.

## Verification

`LibraryTests` (the sync line) and `SitesLayoutsTests` in OmasivUI. How it looks is checked by the user on the devices.

## Amendment: the open item's buttons are in the toolbar (2026-12-20)

In use, the buttons at the top of a note took the room of its title. On the open Duo the buttons of what is open, a note, a link or a
site's page, are in the toolbar again, which the Duo shows in its side rail. The list's buttons stay on the panel, so the rail has only
what belongs to the open item. The bar shows no title and no background (`barBesidePanel`), because the panel has the title. This
replaces point 2, and what point 5 says about the site pages' button. `pageAction` is gone.
