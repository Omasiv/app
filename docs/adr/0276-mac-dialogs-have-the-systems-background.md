# 0276: The Mac's dialogs have the system's background

- Status: accepted
- Date: 2026-12-30
- Deciders: the user
- Supersedes: point 5 of [0275](0275-sheets-are-the-systems-glass.md), for the Mac's dialogs
- Related: [0130](0130-forms-open-as-dialogs-and-sheets.md), [0273](0273-dark-is-true-black-with-lilac-highlights.md)

## Context

ADR 0275 made sheets the system's glass and left the Mac's dialogs in the page's colour. They have the same fault: black on
black. A test window showed what macOS 27 draws behind a dialog with nothing painted: an opaque grey, lighter than the black
page, and white in light. Glass of our own in its place left broken corners. The Mac ignores a grouped form's
`listRowBackground` and draws the rows a little lighter than what is behind them.

## Decision

1. **A Mac dialog has the system's background**, as a sheet has on the iPhone and the iPad. `formSheet`, What's New and the
   picture editor's dialog paint nothing.
2. `isInSheet` replaces `isInGlassSheet`, and is set on every platform.
3. **A box of our own that can be in a dialog uses `Palette.card`.** On the Mac, in dark, it lightens what is behind it by the
   same share that makes `sunk` out of black. Elsewhere it is `sunk`.

## Consequences

- Dialogs stand out from the page, and look like the Mac's others. They are not glass: the system does not draw them so.
- In light, a dialog is white, not the page's cream.
- `Palette.card` is see-through on the Mac, so it is not for a box that lies over other content.

## Alternatives considered

- **`glassEffect` behind the dialog**: its corners do not match the window's, and white shows at them.
- **A raised colour through the environment**: 200 rows to change, for a Mac that ignores them in forms.

## Verification

- The test window, in dark and light. The app's dialogs on the Mac are to be looked at.
- UI tests, and builds for macOS and iOS.
