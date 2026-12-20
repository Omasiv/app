# 0144: On the iPad a map is behind the Library's panel

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0107, 0132, 0137, 0142

## Context

On the iPad the title "Library" had a row of its own under the bar, a map had its title in another one, and the map was cut off in a line beside
the list. A panel that reached up behind the bar, with the title in it, was tried on the iPad and the Mac. The user did not want it: the title
belongs in the toolbar, as in Apple's own apps, and the Mac was right before.

## Decision

1. **The iPad's title is in the toolbar**, at the leading side, in two columns. The add button is in the toolbar too. The panel starts under the
   bar, and ends with its own gap at the bottom of the screen, without the space for the home indicator. From iPadOS 26 the title is a toolbar item of its own. The system's `inlineLarge` title was tried: it becomes small and moves when either
   column scrolls, because both are under one bar. The bar has no background, and a link or a note stops at its foot.
2. **A map fills the whole page behind the panel** and the bar on the iPad and the open Duo. It knows what covers it, and "Show all" and a chosen item use
   the part that is free. Until the user moves it, it shows everything again when that part changes.
3. **The map's name is over the map** on the iPad, the Duo and the phone.
4. **The Mac stays as it was**: the window's title, the panel under it, and the map in its own column under its name.

## Verification

`MapTests`: the panel's width, and a map that fits beside the panel.
