# 0274: Two palettes, and an accent of the user's own

- Status: accepted
- Date: 2026-12-30
- Deciders: user (two palettes, a colour picker for the accent, an option to follow the system), Claude Code (the rest)
- Supersedes: the list of palettes in point 1 of ADR 0127
- Related: 0127 (appearance is a device setting), 0273 (dark is black)

## Context

With a black page in dark (ADR 0273), Default, Paper and Slate differed only in their accent. Four palettes were then a long way to choose a
colour, and three colours were all there was.

## Decision

1. **There are two palettes: Default and High Contrast.** Paper and Slate are gone. A device that has one saved shows Default.
2. **The accent is a setting beside the palette:** Default (the palette's own), System, or Custom, a colour the user picks. It goes with either
   palette and, as they are, is kept on the device and not synced. The picked colour is remembered while another choice is on.
3. **System is offered on the Mac only.** It follows the accent in System Settings as it changes. With Multicolour there, macOS gives the app's own
   accent, lilac. An iPhone and an iPad have no system accent to follow.
4. **An accent can always be read.** It is moved toward black in light, and toward white in dark, by as little as it takes to have 4.5:1 on the page
   and on cards, and 7:1 with High Contrast. The picker keeps showing the colour as it was picked.
5. Red, for problems and for what can't be undone, stays the same whatever the accent is.

## Consequences

- One picked colour works in light and in dark, so there is one picker and not two.
- A very pale colour looks darker in light than in the picker, and a very deep one lighter in dark. The page says so.
- Drawn text that is kept, in the editor and in saved copies, has to be drawn again when the accent changes, so it compares all the colours and not
  the palette's name.
- The Mac draws a sidebar's symbols and selection in the app's fixed accent and takes no tint for them, so each row draws its own (`sidebarTag`). What
  macOS draws alone, such as menus, a text field's focus ring and the buttons of an alert, keeps the app's lilac or the system's accent.
- A red accent makes a main button look like a destructive one. That is the user's choice.

## Alternatives considered

- **Refuse a colour that is hard to read:** the user would have to guess at one that is allowed.
- **A picker for light and one for dark:** more to set, for a difference the app can work out.
- **Turn Paper and Slate into Default with a copper or blue accent:** the app is in beta, and one tap in the picker gives the same.

## Verification

Tests hold nine colours, black, white and yellow among them, to the contrast in both palettes and schemes, and cover saving, remembering, following
the system, an unknown value, and a palette that is gone. How it looks is checked on a screen by the user.
