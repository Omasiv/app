# 0149: The panes are flat, and each has its buttons above it

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Supersedes: the rounded panel of 0137 (points 1 and 5), the map behind the panel of 0144 (point 2), the days of the list in 0148
- Related: 0134, 0137, 0144, 0148

## Context

The list was on a rounded card in another colour. In use it took attention from the open item. The Reader's list had the days as headings, and the
open post and the open link had a row of buttons under their title. The user pointed to Apple's Mail.

## Decision

1. **Both panes have the page's colour, with a thin line between them** from the top of the window to its foot: the Library, the Reader, and the
   open Duo's site list. The rows have lines between them. The open row keeps its rounded highlight.
2. **The list's title and buttons are over the list** on the Mac and the iPad, as one item of the bar with the list's width. The Reader has its
   unread count under the title. The open Duo has them in the pane, as before.
   The list goes on behind its header, which is the system's glass over it, also where the Library's switch and search are. The title is in one
   line with the text of the rows, and an unread post's dot is before that line.
3. **The open item's buttons are in the bar, in groups**: open and save, marks, then reading options and the menu. The row under the title is gone.
   On the Mac and the iPad the open item goes on behind the bar too, under the same glass.
   The phone and the Duo have saving, the reading options and the menu, which has the rest.
4. **A post's row has its own date** in place of the headings: the time today, then Yesterday, then the date.
5. **A map is beside the list**, and on the iPad and the open Duo it still goes on behind the bar.

## Consequences

- The bar's item measures where it starts, because the sidebar's button can be before it. SwiftUI has no columns in the bar of such a page.
- The iPad's bar makes one button out of an item with a menu in it, so the item's content is in a view of its own (`BarContent`).
- On the Mac the glass over the open item is the app's own (`BarGlass`). The system's effect is see-through only over the first of two panes under
  one bar, and hiding the bar's background takes it from both.
- Below version 26 of the systems the title and the list's buttons are where the system puts them.

## Verification

`ReaderTests` (dates, and the width of the list's part of the bar) and `MapTests` (the list's width) in OmasivUI. How it looks is checked by the
user on the devices.
