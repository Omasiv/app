# Layout framework Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A registry that gives each screen a layout shape per device family and orientation, with a resolver that maps the platform and hinge posture to a target. No screen is migrated.

**Architecture:** Pure Swift types in `apple/Packages/OmasivUI/Sources/OmasivUI/Layout/`, tested with `swift test`. A small SwiftUI view reads the target from the environment and renders the shape. The hinge status mapping lives beside `HingeReader` and is iOS-only.

**Tech Stack:** Swift 6.4 tools, SwiftUI, Swift Testing (`import Testing`), SwiftPM package `OmasivUI`.

**Spec:** `docs/adr/0105-adaptive-layouts-per-screen-and-target.md` (accepted 2026-12-19).

## Global Constraints

- Targets: Mac, iPhone, Duo cover, Duo book, Duo full open, iPad (ADR 0105, decision 2).
- Families share layouts: iPhone and Duo cover = `phone`; Duo full open and iPad = `tablet`; Duo book = `book`; Mac = `mac`.
- Shapes: `single`, `split`, `centred` (ADR 0105, decision 3).
- Portrait is `single` on every family. Landscape `split` is the default for list-to-detail screens (decision 4).
- Split point is per family: book uses the hinge (crease), tablet split is one third for the sidebar, phone and mac have no split (decision 4).
- Bars and tab bars stay system-placed. The framework declares no glass and no bar placement (decision 5).
- Mac keeps its own layouts: no existing Mac view is changed (decision 6).
- No screen is migrated in this plan (decision 7).

## Review Focus

- A screen with no registry entry for a family must not crash the app: the lookup returns nil and the view falls back to `single`.
- A hinge status the code does not know (`unknown`, or a value a later iOS adds) resolves to the no-hinge target, not to a Duo target.
- A width of zero or less must not produce a negative split width.
- A split fraction outside 0...1 is clamped, so a bad value cannot push the detail off screen.
- Every screen must have an entry for every family and both orientations: a test fails when one is missing.

## File Structure

- Create: `Sources/OmasivUI/Layout/LayoutTarget.swift` (platform, posture, target, family, resolver)
- Create: `Sources/OmasivUI/Layout/LayoutShape.swift` (shape, split point, width math)
- Create: `Sources/OmasivUI/Layout/LayoutRegistry.swift` (screen protocol, per-family choice, lookup)
- Create: `Sources/OmasivUI/Layout/AdaptiveScreen.swift` (environment key and the view that renders a shape)
- Modify: `Sources/OmasivUI/Shared/HingeReader.swift` (add the iOS-only `HingePosture(hingeStatus:)` mapping)
- Test: `Tests/OmasivUITests/LayoutTargetTests.swift`, `LayoutShapeTests.swift`, `LayoutRegistryTests.swift`

## Task 1: Target resolver

**Files:**
- Create: `Sources/OmasivUI/Layout/LayoutTarget.swift`
- Test: `Tests/OmasivUITests/LayoutTargetTests.swift`

**Interfaces:**
- Produces: `LayoutPlatform` (`mac`, `phone`, `pad`), `HingePosture` (`none`, `cover`, `book`, `fullOpen`), `LayoutTarget` (`mac`, `iPhone`, `duoCover`, `duoBook`, `duoFull`, `iPad`, `CaseIterable`), `LayoutTarget.resolve(platform:posture:) -> LayoutTarget`, `LayoutTarget.family: LayoutFamily`, `LayoutFamily` (`mac`, `phone`, `book`, `tablet`, `CaseIterable`).

- [ ] **Step 1: Write the failing tests**

```swift
@Test func phoneWithoutHingeIsIPhone() {
    #expect(LayoutTarget.resolve(platform: .phone, posture: .none) == .iPhone)
}
@Test func phonePostures() {
    #expect(LayoutTarget.resolve(platform: .phone, posture: .cover) == .duoCover)
    #expect(LayoutTarget.resolve(platform: .phone, posture: .book) == .duoBook)
    #expect(LayoutTarget.resolve(platform: .phone, posture: .fullOpen) == .duoFull)
}
@Test func padIgnoresPosture() {
    #expect(LayoutTarget.resolve(platform: .pad, posture: .none) == .iPad)
    #expect(LayoutTarget.resolve(platform: .pad, posture: .fullOpen) == .iPad)
}
@Test func macIsMacWhateverThePosture() {
    #expect(LayoutTarget.resolve(platform: .mac, posture: .book) == .mac)
}
@Test func familiesShareLayouts() {
    #expect(LayoutTarget.iPhone.family == .phone)
    #expect(LayoutTarget.duoCover.family == .phone)
    #expect(LayoutTarget.duoBook.family == .book)
    #expect(LayoutTarget.duoFull.family == .tablet)
    #expect(LayoutTarget.iPad.family == .tablet)
    #expect(LayoutTarget.mac.family == .mac)
}
```

- [ ] **Step 2: Run to verify it fails**

Run: `cd apple/Packages/OmasivUI && swift test --filter LayoutTargetTests`
Expected: FAIL, "cannot find 'LayoutTarget' in scope".

- [ ] **Step 3: Implement in `LayoutTarget.swift`**

`resolve` is a switch over `platform`; for `.phone` it switches over `posture`. Pad and mac ignore posture. No other logic.

- [ ] **Step 4: Run to verify it passes**

Run: `swift test --filter LayoutTargetTests`
Expected: PASS, 5 tests.

## Task 2: Shape and width math

**Files:**
- Create: `Sources/OmasivUI/Layout/LayoutShape.swift`
- Test: `Tests/OmasivUITests/LayoutShapeTests.swift`

**Interfaces:**
- Consumes: nothing from Task 1.
- Produces: `LayoutShape` (`single`, `split(SplitPoint)`, `centred(maxWidth: CGFloat)`, `Equatable`, `Sendable`), `SplitPoint` (`hinge`, `fraction(CGFloat)`, `Equatable`, `Sendable`), `LayoutShape.primaryWidth(total: CGFloat) -> CGFloat?` (nil for `single` and `centred`; for `.hinge` it is `total / 2`; for `.fraction(f)` it is `total * clamp(f, 0, 1)`; a total of `<= 0` returns `0`).

- [ ] **Step 1: Write the failing tests**

```swift
@Test func fractionIsTheShareOfTheWidth() {
    #expect(LayoutShape.split(.fraction(1.0 / 3.0)).primaryWidth(total: 900) == 300)
}
@Test func hingeSplitsAtTheHalf() {
    #expect(LayoutShape.split(.hinge).primaryWidth(total: 890) == 445)
}
@Test func fractionIsClamped() {
    #expect(LayoutShape.split(.fraction(1.5)).primaryWidth(total: 900) == 900)
    #expect(LayoutShape.split(.fraction(-0.2)).primaryWidth(total: 900) == 0)
}
@Test func zeroOrNegativeWidthGivesZero() {
    #expect(LayoutShape.split(.fraction(0.5)).primaryWidth(total: 0) == 0)
    #expect(LayoutShape.split(.fraction(0.5)).primaryWidth(total: -10) == 0)
}
@Test func singleAndCentredHaveNoSplitWidth() {
    #expect(LayoutShape.single.primaryWidth(total: 900) == nil)
    #expect(LayoutShape.centred(maxWidth: 440).primaryWidth(total: 900) == nil)
}
```

- [ ] **Step 2: Run to verify it fails**

Run: `swift test --filter LayoutShapeTests`
Expected: FAIL, "cannot find 'LayoutShape' in scope".

- [ ] **Step 3: Implement in `LayoutShape.swift`** per the Interfaces block.

- [ ] **Step 4: Run to verify it passes**

Run: `swift test --filter LayoutShapeTests`
Expected: PASS, 5 tests.

## Task 3: Registry

**Files:**
- Create: `Sources/OmasivUI/Layout/LayoutRegistry.swift`
- Test: `Tests/OmasivUITests/LayoutRegistryTests.swift`

**Interfaces:**
- Consumes: `LayoutFamily`, `LayoutTarget`, `LayoutShape` (Tasks 1 and 2).
- Produces: `protocol LayoutScreen: CaseIterable, Hashable {}`; `struct FamilyLayout: Equatable, Sendable` with `landscape: LayoutShape` and `portrait: LayoutShape`; `struct LayoutRegistry<Screen: LayoutScreen>` with `init(_ entries: [Screen: [LayoutFamily: FamilyLayout]])`, `func shape(for screen: Screen, target: LayoutTarget, isLandscape: Bool) -> LayoutShape?` (nil when the screen has no entry for the target's family), and `func missing() -> [(Screen, LayoutFamily)]` listing every screen and family without an entry.

- [ ] **Step 1: Write the failing tests**

Define a test enum `enum TestScreen: LayoutScreen { case list, form }` and a registry covering all four families. Tests:

```swift
@Test func landscapeAndPortraitComeFromTheFamilyEntry() {
    let registry = LayoutRegistry<TestScreen>(complete)  // list: split(.fraction(1/3)) landscape, single portrait, for .tablet
    #expect(registry.shape(for: .list, target: .iPad, isLandscape: true) == .split(.fraction(1.0 / 3.0)))
    #expect(registry.shape(for: .list, target: .iPad, isLandscape: false) == .single)
}
@Test func targetsOfOneFamilyGetTheSameShape() {
    #expect(registry.shape(for: .list, target: .iPhone, isLandscape: true) == registry.shape(for: .list, target: .duoCover, isLandscape: true))
}
@Test func missingEntryReturnsNil() {
    let partial = LayoutRegistry<TestScreen>([.list: [.phone: FamilyLayout(landscape: .single, portrait: .single)]])
    #expect(partial.shape(for: .list, target: .duoBook, isLandscape: true) == nil)
}
@Test func missingListsEveryGap() {
    let partial = LayoutRegistry<TestScreen>([.list: [.phone: FamilyLayout(landscape: .single, portrait: .single)]])
    #expect(partial.missing().count == 3 + 4)  // list lacks book, tablet, mac; form lacks all four
}
@Test func completeRegistryHasNoGaps() {
    #expect(LayoutRegistry<TestScreen>(complete).missing().isEmpty)
}
```

`complete` is a fixture covering every screen and family. Fix the expected count to match the fixture before running.

- [ ] **Step 2: Run to verify it fails**

Run: `swift test --filter LayoutRegistryTests`
Expected: FAIL, "cannot find 'LayoutRegistry' in scope".

- [ ] **Step 3: Implement in `LayoutRegistry.swift`**: a dictionary lookup; `missing()` iterates `Screen.allCases` by `LayoutFamily.allCases`.

- [ ] **Step 4: Run to verify it passes**

Run: `swift test --filter LayoutRegistryTests`
Expected: PASS, 5 tests.

## Task 4: Environment and the adaptive screen view

**Files:**
- Create: `Sources/OmasivUI/Layout/AdaptiveScreen.swift`

**Interfaces:**
- Consumes: `LayoutTarget`, `LayoutShape`, `LayoutRegistry` (Tasks 1 to 3).
- Produces: `EnvironmentValues.layoutTarget: LayoutTarget` (default: `resolve` from the build platform with posture `.none`, `.mac` on macOS, `.iPhone` on iOS unless the idiom is iPad, then `.iPad`); `struct AdaptiveScreen<Primary: View, Secondary: View>: View` initialised with `shape: LayoutShape` and two `@ViewBuilder` closures. It renders `single` as the primary only, `split` as an `HStack` with the primary at `primaryWidth` and the secondary filling the rest, and `centred` as the primary at `maxWidth`, centred.

- [ ] **Step 1: No unit test.** SwiftUI rendering is checked by the iOS and macOS builds in Task 5. The width math it uses is already tested in Task 2.

- [ ] **Step 2: Implement** `AdaptiveScreen.swift`, reading width with `GeometryReader`. Use `primaryWidth` from Task 2 and never compute widths in the view.

- [ ] **Step 3: Build for macOS**

Run: `cd /Users/sm2101/Projects/Omasiv && xcodebuild -project apple/apple.xcodeproj -scheme Omasiv -configuration Debug -destination 'generic/platform=macOS' -allowProvisioningUpdates build`
Expected: BUILD SUCCEEDED.

## Task 5: Hinge posture mapping and checks

**Files:**
- Modify: `Sources/OmasivUI/Shared/HingeReader.swift`

**Interfaces:**
- Consumes: `HingePosture` (Task 1).
- Produces: `extension HingePosture { init(hingeStatus: Int?) }` inside `#if os(iOS)`: `nil` and `UIHinge.Status.unknown` map to `.none`; `.closed` maps to `.cover`; `.partiallyOpen` to `.book`; `.fullyOpen` to `.fullOpen`; `@unknown default` maps to `.none`. Gated with `@available(iOS 27.1, *)` to match `HingeReader`.

- [ ] **Step 1: No `swift test` for this step.** The mapping uses `UIHinge`, which the macOS test host does not have. It is checked by the iOS build in Step 3.

- [ ] **Step 2: Implement** the init beside `HingeReader.isOpen`, reusing its raw-value decoding.

- [ ] **Step 3: Run the full set**

Run: `cd apple/Packages/OmasivUI && swift test`
Expected: all existing suites and the 15 new tests pass (the handoff recorded 22 tests in 7 suites before this change).

Run: `cd /Users/sm2101/Projects/Omasiv && xcodebuild -project apple/apple.xcodeproj -scheme Omasiv -configuration Debug -destination 'generic/platform=iOS Simulator,name=iPhone 17' CODE_SIGNING_ALLOWED=NO build`
Expected: BUILD SUCCEEDED.

## Done means

- Tasks 1 to 5 complete, each with its test run shown.
- `swift test` in `apple/Packages/OmasivUI` green, no screen changed.
- Both builds succeed.
- Nothing staged or committed; new files listed in the final report.
