# 0105: Adaptive layouts per screen and target, from one registry

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal (direction); drafted with Claude Code
- Supersedes: none
- Related: ADR 0097 (first screens), ADR 0095 (shared frameworks), docs/design/adaptive-layouts-duo.md (the evidence)

## Context

The Apple shell has to run on the Mac, the iPhone, the iPad, and the iPhone Duo in four postures: cover (outer
display, narrow), book (half-open, two halves split at the crease), and full open (one large display). Today the
layout is decided inside the views:

- `Onboarding/OnboardingView.swift`: `usesTwoColumns` and `halvesStacked` are computed from size class, the hinge
  posture reported by `Shared/HingeReader.swift`, and `isLandscape`, then passed into each child view.
- `Sites/SitesHome.swift`: `wideLayout` is true only for a regular size class in landscape. Mac uses
  `NavigationSplitView` (`splitBody`); iOS uses `TabView` with a `NavigationStack` (`appTabs`, `siteTabs`), and
  `wideSplit` for landscape.
- `Onboarding/AddSiteView.swift` and `Sites/SiteOverviewView.swift` repeat `#if os(iOS)` and size-class checks.

Each new target adds more `if` branches to the same files. The Duo rules are the first where the same screen needs
different structure in each posture.

Evidence for how Apple and third-party apps lay out a foldable is recorded in
[docs/design/adaptive-layouts-duo.md](../design/adaptive-layouts-duo.md). It was gathered from screenshots the
product owner collected (Settings, Safari, Apple Music, a sports app, Mail, a video editor). Those screenshots are not
measured sizes. Apps differ on the details: how the split is cut, and whether portrait keeps a split.

## Decision

Proposed, not yet accepted. The product owner has not yet chosen the open points listed under "Open".

1. **One registry, keyed by screen and target.** Each screen has a layout entry per target. Views do not test
   the device, the posture or the size class. They receive a layout value from the registry.
2. **Targets.** Mac; iPhone; iPad; Duo cover; Duo book; Duo full open. The target comes from one resolver, which
   takes the platform, the size class and the hinge posture from `HingeReader`. Views never read these directly.
3. **Three shapes, with overrides.** A screen's layout is one of:
   - `single`: one column, with push navigation, and a column count that adapts to width;
   - `split`: a list or selector beside a detail, with the split point given by the screen;
   - `centred`: one task column with a maximum readable width.
   A screen that needs a composition none of these can express registers its own view for that target.
4. **Default rules.**
   - In landscape, a list-to-detail screen is a `split` on book, full open and iPad.
   - In portrait, the same screen is a `single` column on cover, book, full open and iPad. This is a
     temporary choice, to be revisited if a screen needs it.
   - The split point is set per target, not per screen, so every screen on a target splits the same way. On the
     book it is the hinge's reserved region. On full open and iPad it is one fixed fraction of the width, chosen once
     for the target.
   - Column counts (for example favourites or grid cells) come from an adaptive layout, not from the registry.
5. **Chrome.** The system places bars (tab bar, toolbar, navigation bar). On the cover the bars move to a side rail,
   as Apple's Duo guidance describes. Custom Liquid Glass controls are declared per layout, and stay out of the reserved
   regions. The registry never overrides default bar placement.
6. **Mac keeps its own layouts.** Mac entries are added to the registry, but its `splitBody` is not restyled to match
   the iOS rules.
7. **Framework first, layouts second.** The registry, the target resolver and the three shapes are built before any
   screen is moved to them. No screen changes its layout as part of the framework work.

## Open

Decided by the product owner on 2026-12-19:

- **Portrait stays a single column** for list-to-detail screens for now, on every target. Revisit if a screen needs
  otherwise.
- **The split point is per target**, for consistency, not per screen.

- **Full open and iPad split fraction: one third** for the sidebar, as in the Settings full-open screenshot.

Still open:

- **Book-only half-panels.** The video editor and the game use one half for controls. Omasiv has no screen that needs
  this. It is not in scope for the first framework.
- **Measured widths on the device.** The sizes below come from Apple's spec page. The points figures assume a 3x scale
  and are not confirmed; check them at run time on a Duo.

Measured sizes (Apple, [iPhone Duo specs](https://www.apple.com/iphone-duo/specs/)):

- Cover (outer) display: 5.4 inch, 1398 by 2034 pixels at 460 ppi, about 77 by 112 mm.
- Inner display, open: 7.6 inch, 1878 by 2670 pixels at 430 ppi. Open landscape, about 158 by 111 mm.
- Each book half: about 79 by 111 mm (half the inner display, less the crease). At a 3x scale (not confirmed), about 445 by 626 points.

## Consequences

- Each screen's layout for each target is visible in one table, so a change to one target is one edit.
- Views lose the device and posture checks. The existing branches in `OnboardingView`, `SitesHome`, `AddSiteView` and
  `SiteOverviewView` move into registry entries when those screens are migrated.
- The resolver needs a single input for the posture. `HingeReader` is that input; `isLandscape` in each view goes away.
- Adding the framework is a larger change than any one layout. It is done before the Duo layouts, so the first Duo
  layout is a registry entry, not a new branch.
- Revisit trigger: a screen needs a composition neither `single`, `split` nor `centred` can express on two or more
  targets. Then the shapes are extended by a new ADR.

## Alternatives considered

- **Keep branching in each view.** Each new target adds conditions to the same files. Rejected: this is what the
  change is meant to stop.
- **One view file per screen per target, with no shared shapes.** Clear per target, but every shared composition is
  copied. Kept only as the override for a screen that does not fit a shape.
- **Chrome as part of the registry.** Gives explicit control over bars, but goes against Apple's guidance to keep
  system bar placement. Rejected: only custom glass is declared per layout.

## Verification

Framework checks, run 2026-12-19:

- `swift test` in `apple/Packages/OmasivUI`: 37 tests in 10 suites pass. The layout suites are `LayoutTargetTests`,
  `LayoutShapeTests` and `LayoutRegistryTests`. The registry suite checks that a complete registry has no gaps and that
  a partial one lists each missing entry.
- `xcodebuild` for macOS and for iOS Simulator (iPhone 17, `CODE_SIGNING_ALLOWED=NO`): BUILD SUCCEEDED.

Not yet verified:

- The Duo postures on a device, with the hinge logs (`app.omasiv` / `hinge`). The hinge-to-posture mapping compiles but
  has not run on a Duo.
- The book split at the hinge's reserved region. It is a half-width placeholder until measured.
- Each screen's entries, which are added when that screen migrates. Migration is the next step after the framework.
