# 0134: The user sets the type of what they read, from the page or the settings

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0110, 0127, 0130, 0133

## Context

A saved copy used the system's text size and font. The user wants to change how it reads without leaving it.

## Decision

1. **Four reading options**: the size in seven steps from 80 to 140 per cent, the font (system, serif, rounded, mono), the line
   spacing and the line width. They apply to text the user reads: saved copies, highlights and notes on links now, and the
   Reader's articles and the Library's notes when those exist. Menus and lists keep the system's type.
2. **The size multiplies the system's own**, so the device's text size setting still counts.
3. **An Aa button in the toolbar** opens them with the theme and the palette, and the Duo's cover shows it in its side rail. It is a
   menu on the iPhone, the Duo and the iPad, which stays open while the user tries things (the user, after a sheet was tried). It
   is a popover on the Mac, where a menu closes after every choice. The same options are in Settings, under Appearance, with a
   sample.
4. **They are kept in the device's settings and not synced**, as the theme is (ADR 0127). An unknown value stays in the file until
   the user changes that option. Reset clears these four and leaves the theme and the palette.
5. **Line width is offered only where it matters**: the Mac, the iPad and the fully open Duo.

## Consequences

- Code keeps a fixed-width font in every choice, and grows with the size.
- One more screen that shows text to read only has to use `ReadingStyle`.

## Verification

`AppearanceTests` and `CopyMarkTests` in OmasivUI.
