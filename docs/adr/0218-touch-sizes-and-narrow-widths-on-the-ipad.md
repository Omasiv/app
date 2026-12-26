# 0218: Site pages on the iPad have touch-sized controls, and fit its portrait width

- Status: accepted
- Date: 2026-12-26
- Deciders: Siddharth Mittal
- Supersedes: the part of 0191 that opens a build's log beside the list on every iPad width
- Related: 0115, 0182, 0183, 0185, 0191, 0216, 0217

## Context

The iPad has the Mac's site pages, with the Mac's sizes: a 22-point drag handle, a 28-point column of checkboxes and
40 by 24 segments in the post's sidebar. Apple's smallest target for a finger is 44 points. The sidebar's links had fixed
text sizes. In portrait, beside the sidebar, a build's log left its list a strip, and the bar for the selected posts was
wider than the page.

## Decision

1. **On the iPhone and the iPad these controls take a touch of 44 points**: drag handles, the table's checkboxes, the
   post sidebar's segments, and the buttons in the bar for selected posts. The Mac keeps its sizes.
2. **The sidebar's links follow the system's text size.**
3. **On an iPad page narrower than 720 points a build's log opens in the phone's sheet** (ADR 0217); wider, it is beside
   the list. An open log changes place when the iPad turns. On the Mac it is always beside the list.
4. **The bar for selected posts shows its changes as symbols where the words do not fit**, as on the phone (ADR 0216).

## Consequences

- A drag handle's target reaches into the space round it, so rows do not grow.
- Revisit trigger: another page of the iPad puts two columns in the detail pane.

## Alternatives considered

- **The log in place of the list in portrait**: a second way back on the page, where the sheet already exists.

## Verification

`DeployHistoryTests` (where the log opens), the OmasivUI tests, and the iOS and Mac builds. The user checks the targets and
both orientations on an iPad.
