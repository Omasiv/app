# 0275: Sheets on the iPhone, the iPad and the Duo are the system's glass

- Status: accepted
- Date: 2026-12-30
- Deciders: the user
- Supersedes: none; sheets painted the page's colour by habit, without a decision
- Related: [0130](0130-forms-open-as-dialogs-and-sheets.md), [0273](0273-dark-is-true-black-with-lilac-highlights.md), [0274](0274-two-palettes-and-an-accent-of-the-users-own.md)

## Context

Since the dark page is black (ADR 0273), a sheet painted in the page's colour is black on black, and has no edge. The page's
colour was painted there because the system's grey once showed behind the bar while the form below it had our colour. The
system draws a sheet in Liquid Glass when nothing is painted over it, and in its own raised colour at full height.

## Decision

1. **A sheet has the system's background, whole.** Nothing in it paints the page's colour, not the bar and not the form, so
   the two cannot differ.
2. **Pages are painted with `pageBackground()`**, never with `Palette.page` by hand. It paints nothing in a sheet, which
   `formSheet` announces with `isInGlassSheet`.
3. **Cards and lines are lighter in a dark sheet.** `ThemeSwatch.raised` is used at the system's elevated level. A picked
   accent is made readable on those cards too.
4. **What stays at a sheet's foot is below the content, not over it**, so that nothing shows through.
5. The Mac's dialogs and an editor that covers the whole screen (`sheetPage()`) keep the page's colour.

## Consequences

- A sheet stands out from the black page, and follows the system's own settings for transparency and contrast.
- In light, a sheet at full height has the system's colour, not the page's cream.
- Revisit if text on the glass is hard to read over a bright page, or if the system's light colour looks foreign.

## Alternatives considered

- **A dark grey of our own**: simple, but a flat panel among the system's glass bars and buttons.
- **A line around the sheet**: an edge, but still black on black.
- **Glass for half-height sheets only**: two looks, and a change of colour while the sheet is dragged.

## Verification

- `PaletteTests.aCardInASheetStandsOutAndIsReadable`, for both palettes and for picked accents.
- Builds for macOS and iOS. The look on each device is the user's to check.
