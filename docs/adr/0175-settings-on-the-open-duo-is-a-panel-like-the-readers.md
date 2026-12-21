# 0175: Settings on the open Duo is a panel like the Reader's

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: 0113, the root's third of the width on the fully open Duo
- Related: 0113, 0137, 0174

## Context

On the open Duo the Library, the Reader and the sites show their list on a panel with a small title on glass, plain rows
and 40 per cent of the width. Settings had a large title, grouped cards and a third of the width.

## Decision

1. **On the open Duo, Settings' list is the shared `ListPanel` with a `PanelTitle`**, as the Reader's is.
2. **Its rows are plain**, flush in a plain list; the open page's row keeps its accent highlight. Other devices keep the
   grouped cards.
3. **On the fully open Duo the list takes 40 per cent**, as the Library's and the Reader's do. The iPad is not changed,
   since Settings there is in the sidebar's detail column and is not split (ADR 0111).

## Consequences

- The Duo's lists look and size alike in every tab.
- Revisit trigger: Settings' rows need their cards back to read as groups.

## Alternatives considered

- **Keep the grouped cards inside the panel**: unlike the other lists on the same screen.

## Verification

`theDuoFullOpenSplitsTheRootWithTheListAt40PerCent` (OmasivUI `SettingsLayoutsTests`); the look is checked on the Duo by
the user.
