# Activity page Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An Activity page with clear rows, full errors, "Fetch again", a site filter, and a layout for each of the Mac, iPad, iPhone and Duo.

**Architecture:** Each logged event records its action. Pure functions in `ActivityGroups` and a new `ActivityRowText` decide merging, filtering, wording and retry. `ActivityView` draws their results in the shape the layout registry gives it.

**Tech Stack:** Swift 6.4, SwiftUI, Swift Testing; SwiftPM packages `OmasivKit` and `OmasivUI`.

**Spec:** `docs/superpowers/specs/2026-12-19-activity-page-design.md` and `docs/adr/0123-activity-page-layout-and-actions.md`

> **Superseded in part:** the Duo split (Task 3, and its part of Task 4) was built and then removed. The page is one column everywhere; see ADR 0123.

## Global Constraints

- Work on `dev`. **Do not commit**: the user commits by asking. Each task ends by leaving its changes in the working tree.
- The core, the bridge and the generated Swift do not change.
- Views read `layoutTarget` and the registry. They never check the device, posture or size class.
- No network in unit tests.
- Paths below are relative to `apple/Packages/`. `UI/` means `OmasivUI/Sources/OmasivUI/`, and `UITests/` means `OmasivUI/Tests/OmasivUITests/`.
- Match the repo's `.swift-format`.

## Review Focus

- A log holding an action this version does not know (written by a newer app): the event loads with no action, and the rest of the log is kept. (Task 1)
- Events out of order because the clock moved: "Fetch again" follows the newest time, and the later log entry wins a tie. (Task 2)
- The filtered site is removed, here or by a sync: the filter returns to "All sites" instead of showing an empty page. (Task 2)
- A failed add of a site that is listed later: its old row offers no "Fetch again". (Task 2)
- A very long error, or one with line breaks: it wraps in full and does not push the time or button off screen. (Task 5, on screen)

---

### Task 1: Events record their action

**Files:**
- Modify: `OmasivKit/Sources/OmasivKit/Core/Activity.swift`, `UI/App/AppModel.swift`
- Test: `OmasivKit/Tests/OmasivKitTests/ActivityLogTests.swift`, `UITests/RemoveSiteTests.swift`, `UITests/AppModelTests.swift`

**Interfaces:**
- Produces: `public enum ActivityAction: String, Codable, CaseIterable, Sendable { case add, remove, fetch }`
- Produces: `ActivityEvent.action: ActivityAction?`, with `action: ActivityAction? = nil` as the last parameter of its `init`

- [ ] **Step 1: Write the failing tests**

In `ActivityLogTests`:
  - `anActionSurvivesAReload`: append one event per `ActivityAction.allCases`; `#expect(try log.load().map(\.action) == [.add, .remove, .fetch])`.
  - `aLogWithoutActionsLoads`: encode an event, delete its `action` key with `JSONSerialization`, and write it as the file's one-item array; `#expect(try log.load().map(\.action) == [nil])`.
  - `anUnknownActionLoadsAsNone`: two events in the file, the first with `"action": "rename"` and the second with `"fetch"`; `#expect(try log.load().map(\.action) == [nil, .fetch])`.

In `RemoveSiteTests`, using `modelWithSite()`:
  - `aRemovalIsLoggedAsARemoval`: after `removeSite`, `#expect(model.activity.last?.action == .remove)`.
  - `aFailedFetchIsLoggedAsAFetch`: the seeded site has no clone, so `await model.fetchSite(site)` fails; `#expect(model.activity.last?.action == .fetch)` and `#expect(model.activity.last?.ok == false)`.

In `AppModelTests`:
  - `aFailedAddIsLoggedAsAnAdd`: `addSite(url: "https://127.0.0.1:1/alice/blog.git", name: "", liveURL: "")` throws, because nothing listens on that port; expect the last event to have action `.add` and `ok == false`.

- [ ] **Step 2: Run them and see them fail**

Run in `OmasivKit/` and in `OmasivUI/`, side by side: `swift test`
Expected: a compile failure that names `action`.

- [ ] **Step 3: Add the type and field**

Write `init(from:)` so an unknown `action` string becomes nil. Every other field decodes as it does now.

- [ ] **Step 4: Record the action**

Change the helper to `record(_ kind: ActivityKind, _ action: ActivityAction, site: Site, ok: Bool, message: String)`. Pass `.add` at both calls in `addSite`, `.remove` in `removeSite`, and `.fetch` at both calls in `fetch`. The messages do not change.

- [ ] **Step 5: Run both suites**

Expected: both pass, with three more tests in each than the 26 (Kit) and 96 (UI) they started with.

---

### Task 2: Merging, filtering, retry and wording

**Files:**
- Modify: `UI/Sites/ActivityGroups.swift`
- Create: `UI/Sites/ActivityRowText.swift`
- Test: `UITests/ActivityGroupsTests.swift`, `UITests/ActivityRowTextTests.swift` (new)

**Interfaces:**
- Consumes: `ActivityEvent.action`
- Produces, on `ActivityGroups`:
  - `static func events(_ events: [ActivityEvent], for siteID: UUID?) -> [ActivityEvent]` (nil keeps all)
  - `static func validFilter(_ siteID: UUID?, listed: [UUID]) -> UUID?` (nil when the site is not listed)
  - `static func retryable(_ events: [ActivityEvent], listed: Set<UUID>) -> Set<UUID>` (event ids that offer "Fetch again")
- Produces: `struct ActivityRowText: Equatable { let title: String; let siteName: String; let error: String?; init(_ row: ActivityGroups.Row) }`

- [ ] **Step 1: Update the fixtures and write the failing tests**

Give the suite's `event(...)` helper an `action: ActivityAction? = .fetch` parameter, so the existing merge tests still describe fetches.

New tests in `ActivityGroupsTests`:
  - `anAddAndARemovalKeepTheirOwnRows`: for one site, fetch, remove, add, fetch, one minute apart, give 4 rows.
  - `eventsWithNoActionDoNotMerge`: two successful events with `action: nil` give 2 rows.
  - `theFilterKeepsOneSite`: `events(_, for: siteB)` returns only site B's events, and `for: nil` returns all.
  - `aFilterOnARemovedSiteIsCleared`: `validFilter(siteA, listed: [siteB]) == nil` and `validFilter(siteA, listed: [siteA]) == siteA`.
  - `onlyTheNewestFailedFetchOffersARetry`: a failed fetch is retryable on its own. It stops being so after any later event of that site, or when the site is not listed. A later event of another site does not matter.
  - `retryFollowsTimeNotLogOrder`: with the log order [failed fetch at minute 5, success at minute 1], the failure is retryable. With both at minute 5, the later entry wins, so it is not.
  - `aFailedAddOffersNoRetry`: a failed `.add` and a failed event with no action are not retryable, even for a listed site.

`ActivityRowTextTests`, one test per row of this table, for a site named "blog":

| Row | `title` | `error` |
|---|---|---|
| add, ok | `Added` | nil |
| remove, ok | `Removed from this device` | nil |
| fetch, ok | `Fetched` | nil |
| run of 3 | `Fetched 3 times` | nil |
| add, failed, "offline" | `Could not add` | `offline` |
| fetch, failed, "offline" | `Fetch failed` | `offline` |
| no action, ok, "Added blog" | `Added blog` | nil |
| no action, failed, "offline" | `Sync failed` | `offline` |

A failed `.remove` is never logged today. Give it the title `Could not remove`.

- [ ] **Step 2: Run them and see them fail**

Run in `OmasivUI/`: `swift test --filter "Activity"`
Expected: a compile failure that names the missing functions.

- [ ] **Step 3: Implement**

In `make`, the merge test becomes `ok && action == .fetch` for both the first and the following events. `retryable` makes one pass to find each site's newest event; it must not rescan the log for each row.

- [ ] **Step 4: Run the whole UI suite**

Run: `swift test`
Expected: all pass.

---

### Task 3: The registry entry

**Files:**
- Modify: `UI/Sites/SitesLayouts.swift`
- Test: `UITests/SitesLayoutsTests.swift`

**Interfaces:**
- Produces: `SitesLayoutScreen.activity`

- [ ] **Step 1: Write the failing test** `theActivityPageSplitsOnlyOnTheOpenDuoInLandscape`

Expected shapes: `.duoBook` landscape `.split(.hinge)`; `.duoFull` landscape `.split(.fraction(1.0 / 3.0))`; `.iPhone`, `.duoCover` and `.mac` `.single` in both orientations; `.duoBook` and `.duoFull` portrait `.single`.

- [ ] **Step 2: Run it and see it fail**: `swift test --filter "Sites layouts"`
- [ ] **Step 3: Add the case and its entry.** The iPad does not read it, like the `siteList` entry; say so in the comment.
- [ ] **Step 4: Run it again.** Expected: pass, including the existing check for gaps.

---

### Task 4: The page, its rows and where they lead

**Files:**
- Modify: `UI/Sites/ActivityView.swift`, `UI/Sites/SitesHome.swift`, `UI/Sites/SiteOverviewView.swift`
- Create: `UI/Sites/ActivityRow.swift` (the row moves out of `ActivityView.swift`)

**Interfaces:**
- Consumes: everything from Tasks 2 and 3, `AdaptiveScreen`, `SitePageMetrics`, `SiteBadge`, `Palette`, `AppModel.fetchSite(_:)`
- Produces: `ActivityView(model:site:onOpen:)`, with `site: Site? = nil` and `onOpen: ((UUID) -> Void)? = nil`
- Produces: `ActivityRow(row:isFetching:onOpen:onFetchAgain:)`, with `isFetching: Bool = false`, and both closures `(() -> Void)?` defaulting to nil. A nil closure means that action is not offered.

- [ ] **Step 1: Build `ActivityRow`**

  - Badge at 28 pt, then the title over the site name, then the time in monospaced digits.
  - A failure's title is `Palette.red` with an `exclamationmark.triangle` symbol. The error wraps with no line limit.
  - The row's content is one plain button when `onOpen` is set. "Fetch again" is a separate button below it, not nested inside it. It is disabled while `isFetching`.
  - The content is one combined accessibility element. On iOS both buttons have a 44 pt minimum height.

- [ ] **Step 2: Build the containers in `ActivityView`**

  - State: `filter: UUID?`, `fetching: Set<UUID>` (site ids), and a measured `isLandscape`, as `SitesHome` measures it. Keep them above the choice of container, so a posture change does not reset them.
  - Mac and iPad: the cards from `SiteListView.groupedCards`: the same 900 pt frame, `SitePageMetrics` margin and alignment, `Palette.sunk` fill, 12 pt corners and header style. Use a `LazyVStack`, since the log holds up to 1000 events.
  - Other targets, `.single`: a plain `List` in sections by day, on `Palette.page`.
  - `.split`: `AdaptiveScreen` with the site filter as the primary column and that same list as the secondary. Clip both, as `wideSplit` does. The filter column lists "All sites" and each site with its badge, and marks the chosen one with a checkmark and the selected accessibility trait.
  - When `site` is set: always the plain list, with no filter and no split.
  - The toolbar filter is a `Menu` holding a `Picker`, labelled with the current choice. It is hidden in a split and when `site` is set.
  - Clear the filter with `validFilter` when `model.sites` changes.
  - Pass `limit: ActivityLog.limit` to `make`, and compute `retryable` from the whole log, not the filtered one.
  - Empty states: "No activity yet" with today's two descriptions; "No activity for <name>" for a filtered site, with the filter still available.

- [ ] **Step 3: Connect the rows**

  - `SitesHome` split view: `onOpen` sets `selection = .site(id, .overview)`. Tabs: it sets `openSiteID = id`.
  - `ActivityView` passes `onOpen` to a row only while that site is in `model.sites`.
  - `SiteOverviewView`: the sheet and `activityCard` pass no `onOpen`. The card's rows offer "Fetch again" using `retryable`.

- [ ] **Step 4: Run the UI suite, then build for the Mac**

Run: `swift test` in `OmasivUI/`, then from the repo root:
`xcodebuild -project apple/apple.xcodeproj -scheme Omasiv -configuration Debug -destination 'generic/platform=macOS' -allowProvisioningUpdates build`
Expected: all tests pass and `BUILD SUCCEEDED`.

---

### Task 5: Check it everywhere and record the result

**Files:**
- Modify: `docs/adr/0123-activity-page-layout-and-actions.md` (Verification)
- Create: the next `.handoff/` note (never committed)

- [ ] **Step 1: Full checks.** Run the Kit and UI suites side by side. Lint the changed Swift files with `xcrun swift-format lint --strict`. Expected: all pass, 0 findings.
- [ ] **Step 2: Simulator builds**, one at a time, with the Task 4 command and these destinations: `iPad Air 11-inch (M4)`, `iPhone 18 Pro Max`, `iPhone Duo`. Expected: `BUILD SUCCEEDED` three times.
- [ ] **Step 3: Look at each layout** in the spec's device table. Use a separate test data folder, never the user's real log. Cover:
  - two events, and 1000 events
  - an error of 400 characters with line breaks
  - light and dark, and the largest accessibility text size
  - the filter, opening a site, and "Fetch again"
  - on the Duo, a filter kept while folding and unfolding
- [ ] **Step 4: Record what was seen** in ADR 0123's Verification. List anything that could not be checked, such as a posture the simulator does not offer, as not verified.
- [ ] **Step 5: Write the handoff** and leave everything uncommitted for the user's review.

## Known limit

On the iPhone and Duo, opening a site replaces the app's tabs (`SitesHome.phoneBody`). Going back therefore lands on the Sites tab, not on Activity, and the filter resets. That is how the tabs work today, and this plan does not change it.
