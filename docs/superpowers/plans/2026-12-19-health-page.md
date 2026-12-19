# Health page Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Health page that groups issues by problem, says where each one is and what was checked, and no longer reports images with spaces in their path as missing.

**Architecture:** The core's image check gets one parsing fix. In the shell, a pure `HealthReport` turns a `SiteOverview` into titled groups and summary lines, and `HealthView` draws it as cards or a list.

**Tech Stack:** Go 1.26 (core), Swift 6.4, SwiftUI, Swift Testing.

**Spec:** `docs/superpowers/specs/2026-12-19-health-page-design.md` and `docs/adr/0124-health-page-groups-issues-by-problem.md`

## Global Constraints

- Work on `dev`. Do not commit; the user asks for commits.
- No wire or bridge change: `OverviewIssue` already carries everything needed.
- Go commands use the tags `nodynamic,wasm2go`, through the `pnpm core:*` scripts.
- Rows have no tap, long-press, context-menu or swipe action.
- On-screen checks are the user's. Do not start simulators or preview apps.
- `UI/` means `apple/Packages/OmasivUI/Sources/OmasivUI/`, and `UITests/` means `apple/Packages/OmasivUI/Tests/OmasivUITests/`.

## Review Focus

- A check this version does not know: it shows under "Other" instead of disappearing. (Task 2)
- Two collections with the same rule message: one group, and each row names its own collection. (Task 2)
- An issue with an empty title: the row falls back to the file name, never a blank line. (Task 2)
- Collections cannot be read: the page still shows, with collection names instead of labels. (Task 3)
- A check that fails after an earlier one worked: the last result stays, with the error above it. (Task 3)

---

### Task 1: Images with spaces in their path

**Files:**
- Modify: `core/overview/entries.go` (`markdownImage` and where its match is read)
- Also, at the user's request: `markdownDest` in `core/media/library.go` and `imageRef` in `core/postmedia/postmedia.go`
- Test: `core/overview/entries_test.go`, `core/media/library_test.go`, `core/postmedia/postmedia_test.go`

- [ ] **Step 1: Write the failing test** `TestAnImagePathInAngleBracketsKeepsItsSpaces`, with the package's own site helpers

| Body | In the site | Reported `File` |
|---|---|---|
| `![](</images/Two Words/a.png>)` | yes | none |
| `![](</images/Two Words/gone.png>)` | no | `/images/Two Words/gone.png` |
| `![alt](/images/gone.png "A title")` | no | `/images/gone.png` |
| `![](</images/gone.png>)` | no | `/images/gone.png` |

- [ ] **Step 2: Run it.** `cd core && go test -tags nodynamic,wasm2go ./overview -run AngleBrackets`. Expected: FAIL, reporting `/images/Two`.
- [ ] **Step 3: Fix the pattern.** Two alternatives: `<` up to `>` on the same line, or a bare destination up to whitespace or `)`. Read whichever group matched.
- [ ] **Step 4: Run** `pnpm core:format:check`, `pnpm core:vet`, `pnpm core:lint` and `pnpm core:test`. Expected: all pass.
- [ ] **Step 5: Rebuild the core framework** the Swift packages link, with the repo's own script. Expected: it succeeds.

### Task 2: The report

**Files:**
- Create: `UI/Sites/HealthReport.swift`
- Test: `UITests/HealthReportTests.swift`

**Interfaces:**
- Produces:

```swift
struct HealthReport: Equatable {
    struct Row: Identifiable, Equatable { let id: Int; let title: String; let reason: String?; let place: String? }
    struct Group: Identifiable, Equatable { let id: String; let title: String; let rows: [Row] }
    let groups: [Group]
    let summary: String      // "4 to fix · 25 entries checked at 21:47"; without "to fix" when there is nothing
    let notes: [String]
    init(_ overview: SiteOverview, labels: [String: String], timeZone: TimeZone = .current, locale: Locale = .current)
}
```

- [ ] **Step 1: Write the failing tests**
  - `brokenThingsComeFirst`: one issue of each check, given in the core's order, gives the titles `Missing images`, `Broken links`, `Draft is required`, `No description`, `Large images`, `Old drafts`.
  - `oneRuleIsOneGroup`: three "Draft is required" and one "Title is required" give two groups, of 3 and 1 rows. Two collections share the group, and each row keeps its own place.
  - `aRowSaysWhereItIs`: path `src/content/writing/a.md` in `writing`, with the label `Writing`, gives `Writing · a.md`. With no label it gives `writing · a.md`. A large image gives its full path, and a draft gives nil.
  - `theReasonIsNotRepeated`: nil for `validation` and `seo`; the detail for the other checks.
  - `anUnknownCheckIsShownUnderOther`: it comes last, with its detail as the reason.
  - `anEmptyTitleFallsBackToTheFile`.
  - `theSummaryCountsIssuesAndEntries`, with a fixed time zone and locale. One entry reads `1 entry checked`. An unreadable `checkedAt` leaves the time out.
  - `theNotesSayWhatWasLeftOut`: exact text for skipped, unmeasured and truncated, the singular forms ("1 entry could not be read.", "1 image is not on this device, so its size was not checked."), and an empty list when none apply.
- [ ] **Step 2: Run** `swift test --filter "Health report"`. Expected: a compile failure naming `HealthReport`.
- [ ] **Step 3: Implement it.**
- [ ] **Step 4: Run the UI suite.** Expected: all pass.

### Task 3: The page

**Files:**
- Create: `UI/Sites/HealthView.swift` (`HealthView` moves out of `SiteSections.swift`)
- Modify: `UI/Sites/SiteSections.swift`, `UI/Sites/SiteLayouts.swift`
- Test: `UITests/SiteLayoutsTests.swift`

**Interfaces:**
- Consumes: `HealthReport`, `SiteClient.overview(_:)`, `SiteClient.collections(_:)`, `AppModel.fetching`

- [ ] **Step 1: Change the layout tests first.** Health is `.single` on `iPhone`, `duoCover`, `duoBook` and `duoFull` in both orientations. The Deploys expectations stay as they are. Run them and see the Health ones fail.
- [ ] **Step 2: Give Health its own registry entry**: `.single` for the phone, book and tablet families. The Mac's and the iPad's column comes from the split view (ADR 0111).
- [ ] **Step 3: Build the view**
  - Mac and iPad: cards as in `ActivityView.cards`, with the group's count at the end of its header. Others: a plain `List`, with `Palette.page` rows.
  - A row is the title, then the reason, then the place in muted text. All of them wrap. Each row is one accessibility element.
  - No issues: `ContentUnavailableView("Nothing to fix", systemImage: "checkmark.circle")`, with the summary and notes as its description.
  - Header: an `arrow.clockwise` icon button labelled "Check again", `.primaryAction`, disabled while a check runs. Hidden when the site is not cloned.
  - Check on appear, on pull to refresh, from the button, and when `model.fetching` stops containing the site.
  - A failed collections read gives empty labels. A failed overview read keeps the last report and shows the error above it.
- [ ] **Step 4: Run the UI suite, then the Mac and iOS Simulator builds**, one after the other. Expected: all pass, and `BUILD SUCCEEDED` twice.

### Task 4: Review and record

- [ ] **Step 1:** `xcrun swift-format lint --strict` on the changed Swift files. Expected: 0 findings.
- [ ] **Step 2:** One independent, read-only code review. Fix Critical and Important findings test-first.
- [ ] **Step 3:** Record the results in ADR 0124, list what is not verified on screen, and write the next handoff. Leave everything uncommitted.
