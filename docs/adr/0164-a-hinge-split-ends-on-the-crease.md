# 0164: A hinge split ends on the crease of the window

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0105, 0162

## Context

ADR 0105 split a half-open Duo's screens on the hinge at the middle of the screen's width. On the Duo the bars are at the
side, so a screen is narrower than the window, and its middle is left of the crease: the Reader's open post ran over the
hinge.

## Decision

1. **The root view measures the middle of the window**, in window coordinates, and gives it to every screen as
   `creaseX`.
2. **A hinge split ends on it**: `LayoutShape.primaryWidth(total:minX:crease:)` takes where the screen starts in the window,
   and the primary column reaches to the crease, within the screen's width. Without a crease it is the middle, as before.
3. AdaptiveScreen, the Reader, the Library, the sites list and the full player all place their split this way.

## Consequences

- Screens that split read their place in the window, so they redraw when it moves.
- Revisit trigger: when UIKit reports the hinge's own region, which may not be the exact middle.

## Verification

`LayoutShapeTests` (a screen beside a side rail keeps its split on the crease). The Duo is checked by the user.
