# 0176: The site list's buttons are in the open Duo's rail too

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: 0137, point 5, for the header's Refresh and Add site
- Related: 0137, 0174

## Context

ADR 0174 moved the Library's and the Reader's list buttons into the open Duo's side rail. The site list's panel header
still had Refresh and Add site.

## Decision

On the open Duo, **Refresh and Add site are in the rail**, as icons, always first, so they do not move when a site
opens. **Closing the open site is the back button at the top of the rail**, as the Library's is; the panel's header has
only the title "Sites". The open site's **Fetch** follows them, shown only when there is something to fetch (ADR 0177). Beside the list, a site's Health and Deploys pages have no arrow of their own: the list's Refresh, which
already checks the health and deploys of every site, reads the open page again too (`AppModel.healthRefreshes`), and
pulling either page down checks it. Health's list keeps the overview's side margin there. Elsewhere the site list is unchanged: its bar has Refresh and a
prominent "Add site".

## Consequences

- Every list on the open Duo has its buttons in the same place.
- Revisit trigger: the rail runs out of room with a site's own buttons.

## Alternatives considered

- **Keep them in the header (0137)**: unlike the Library's, the Reader's and Settings'.

## Verification

None automated: checked on the Duo by the user. `swift test` in OmasivUI and the iOS Simulator build pass.
