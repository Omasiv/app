# 0174: The open Duo keeps the list's buttons in its rail, as the closed Duo does

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: 0137, point 2, for the Library and the Reader (the site list keeps its panel header)
- Related: 0137, 0148, 0171

## Context

ADR 0137 put each pane's buttons on the pane itself on the open Duo, so the list's sync, add and "…" were in the list's
panel. On the closed Duo the same buttons are in the side rail. Opening the Duo moved them, and the Media page's Select
had no room among them.

## Decision

1. **On the open Duo the Library's and the Reader's buttons are in the side rail**, with the open item's, where the closed
   Duo has them: sync, add and "…". The shared `twoPaneBar` shows them on every target.
2. **The list's panel keeps its title and search.** On the Media page, Select is a capsule of its own at the top of the
   list, in the accent colour, as the closed Duo shows it (`PanelTitle.word`). While pictures are selected, the rail has
   Delete and Done, since the open Duo has no bar at its foot.

## Consequences

- The buttons stay in one place when the Duo opens or closes.
- The rail is longer when something is open: the open item's buttons and the list's together.
- The site list on the open Duo is unchanged (0137, point 5).
- Revisit trigger: the rail runs out of room on the open Duo.

## Alternatives considered

- **Keep them in the panel (0137)**: they move when the Duo opens, and a word such as Select is cut short among icons.

## Verification

None automated: the layout is checked on the Duo by the user (2026-12-21). `swift test` in OmasivUI and the iOS
Simulator build pass.
