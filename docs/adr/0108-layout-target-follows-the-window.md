# 0108: The layout target follows the window's width, and views read it from the environment

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Amends ADR 0105 (the target and the iPad) and ADR 0107 (how the sidebar is chosen).
- Related: ADR 0105, ADR 0107

## Context

ADR 0105 puts every screen behind one registry keyed by device and posture. ADR 0107 then used the
device idiom (`LayoutPlatform.current == .pad`) and the size class in `SitesHome` to pick the
iPad's sidebar. A windowed iPad at iPhone width then still used the iPad target, so the registry
gave it the tablet split. Views also received a flag from their parent (`inSidebarLayout`) to skip
the registry's centred frame, which narrowed the nav bar.

SwiftUI already gives the parts the iPad needs: `NavigationSplitView` for the sidebar, the size
class for a narrow window, and the environment to pass a value down the tree. The registry is still
the right place for the layouts that SwiftUI does not give: the onboarding splits, the centred forms,
and the Duo postures.

## Decision

1. **The target follows the window's width on the iPad.** `LayoutPlatform.forWindow(_:compactWidth:)`
   maps an iPad window at compact width to the phone platform. The root view resolves the target from
   that platform and the hinge posture, as before. A regular-width iPad is `.iPad`; a compact one is
   `.iPhone`.
2. **Views read the target from the environment and do not take flags.** A screen is in the sidebar
   layout when `layoutTarget == .iPad`. `SitesHome` chooses the split view on that test, and the
   site pages, Health and Deploys read the same test for their title and page switch. The
   `inSidebarLayout` parameters are removed.
3. **The device idiom is checked in one place**, the root view, through `LayoutPlatform.current`.
   No other view checks it.
4. **The iPad and the Duo full open are no longer one layout for the sites screens.** The `tablet`
   entries of the sites list and the site pages serve the Duo full open only, which keeps its current
   layout. The iPad uses its sidebar and does not read them. The onboarding screens still share the
   `tablet` family between the two. That is kept for now, and it can be dissolved there too when those
   screens are reviewed on each device.
5. **The iPhone's regular-width landscape and the Duo full open keep their current behaviour.** Using
   the size class alone for the sidebar would change them, so this decision does not do that.

## Consequences

- One rule places the iPad sidebar and the iPad's narrow windows. Views need no device checks or flags.
- The centred frame is skipped on the iPad sidebar by the same test, so the nav bar spans the column.
- ADR 0107's statement that the iPad's tablet entries are unused still holds. The Duo full-open
  posture still uses them.
- Open question: should the iPhone's regular-width landscape and the Duo full open use the split view
  too? That is a separate decision. Until it is taken, both keep their current layouts.

## Alternatives considered

- **Size class alone for the sidebar**: rejected for now. It would change the iPhone's regular-width
  landscape and the Duo full open, which were not part of the request.
- **Keep the flags**: rejected. Each new screen would need the flag passed down by its parent.

## Verification

- `LayoutPlatform.forWindow` tests (`PlatformForWindowTests`) cover the compact iPad, the regular iPad,
  and the phone and Mac cases.
- Builds and the OmasivUI tests pass after the change (2026-12-19). On the iPad: none yet. Follow-up:
  check a narrow iPad window shows the iPhone tabs, and a regular one shows the sidebar.
