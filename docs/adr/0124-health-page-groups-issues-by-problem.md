# 0124: The Health page groups issues by problem, and its rows have no actions yet

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Amends ADR 0105's registry entry for the Health page.
- Related: ADR 0063 (site overview), 0080 (rule and image checks), 0105 (layout registry), 0116 and 0118 (the site
  list's cards and margins), 0123 (Activity page),
  [design](../superpowers/specs/2026-12-19-health-page-design.md)

## Context

The Health page is a flat list of titles (`HealthView` in `Sites/SiteSections.swift`). On the product owner's site it
showed "4 to fix". Three of those were one cause: the site's configuration marks `draft` as required. The fourth was a
false alarm: the missing-image check stops reading at a space, although the Markdown destination was in angle brackets.

The overview also reports how many entries it read, could not read, or did not measure (ADR 0063). The page shows none
of that.

## Decision

1. **Issues are grouped by problem.** Each check is a group, and a rule error has a group per message. Broken things
   come first (missing images, broken links, rule errors), then improvements (descriptions, large images, old drafts).
   A check this version does not know is shown under "Other", never dropped.
2. **The page says what was checked and what was left out**: the entries read, the time, and any entries or images that
   were skipped.
3. **Rows have no tap or long-press action** until the in-app pages they will open exist.
4. **One column on every target.** The Mac and iPad show cards in the site list's column. The iPhone and every Duo
   posture show one full-width list, so the Health entry in the registry is a single column there.
5. **An image destination in angle brackets is read to its closing bracket**, spaces included, as CommonMark has it.
   The same holds for the media library's usage and for the images of a social post, which had the same fault.

## Consequences

- One cause behind many entries reads as one problem.
- The count elsewhere in the app stays the number of issues, not of groups.
- A new check in the core needs a title here. Until it has one, it shows under "Other".
- Revisit trigger: the entry page or editor exists in the app. Rows then open it.

## Alternatives considered

- **Open the file on its Git host from a row**: proposed first. The product owner preferred to wait for in-app pages.
- **Group by entry**: repeats one cause across many entries. Rejected.

## Verification

Run 2026-12-19:

- `pnpm core:test`: 44 packages pass, with tests for image paths in `overview`, `media` and `postmedia`. Format, vet and
  lint are clean.
- `swift test` in OmasivUI: 127 tests pass. `HealthReportTests` covers the groups, their order, the wording and the notes.
  `SiteLayoutsTests` covers the single column on every Duo posture.
- On a copy of the product owner's site the check reports 3 issues, not 4: the false missing image is gone.
- `xcodebuild` for macOS and for the iOS Simulator: BUILD SUCCEEDED.

Not yet verified: how the page looks and behaves on screen, on any target. The product owner is checking this.
