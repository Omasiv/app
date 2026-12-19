# 0107: The iPad uses the Mac's sidebar layout, amending ADR 0105 for the iPad target

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Amends ADR 0105 for the iPad target only.
- Related: ADR 0105 (adaptive layouts per screen and target), ADR 0104 (activity log kept by the shell)

## Context

ADR 0105 gives the iPad the tablet family: a one-third sidebar for list-to-detail screens, beside the
page, with the Duo full-open posture. On the iPad that shows the Duo arrangement: segmented tabs
(Sites, Activity, Account) across the top, the sites list cut to one third, and an empty "Choose a
site" pane. The Mac shows a sidebar of sites and sections beside the content, which is the interaction
the iPad user expects. Screenshot of 2026-12-19: iPad Air, the sites list at one third, and the
segmented control at the top.

The Mac layout already exists: `SitesHome.splitBody`, a `NavigationSplitView` with a sidebar
(All sites, Activity, the sites; or a site's Overview, collections, Health, Deploys, Settings) and a
detail column.

## Decision

On the iPad (`LayoutPlatform.pad`) the sites screen uses the Mac layout: a `NavigationSplitView` with
the sidebar and the detail. The segmented tabs are not shown there. The sites table and the site
pages are the detail column, as on the Mac.

- At regular width only. A narrow iPad window (iPhone-width, compact size class) uses the iPhone
  layout, with its tabs, so a window that is as narrow as an iPhone looks like one.
- In the sidebar layout the overview has no Overview / Health / Deploys switch, because the sidebar
  lists those pages. Its title is large and left-aligned.
- The site switcher at the top of the sidebar is a native menu, not a popover.
- The Duo, which is an iPhone-idiom device, keeps the registry layouts of ADR 0105, unchanged.
- The Mac keeps its layout, unchanged.
- The iPhone keeps its tabs, unchanged.

## Consequences

- The iPad's registry entries for the sites list (`SitesLayoutScreen.siteList`, tablet) and the site
  pages (`SiteLayoutScreen`, tablet) are no longer used on the iPad. They stay in the registry for now,
  to be removed when the Duo full-open posture is decided. Their tests still pass.
- ADR 0105's "one third sidebar on full open and iPad" applies to the Duo full open only. The
  Duo full-open registry entries are unchanged.
- The iPad's sidebar and columns come from the system's split view, so the iPad gets the Mac's
  column behaviour: it collapses and expands as the window size changes, and it appears in
  Stage Manager windows.
- Revisit: if the Duo full-open posture needs the Mac-style sidebar too, or if the iPad needs
  the registry for a screen that the split view does not cover.

## Alternatives considered

- **Keep the one-third split on the iPad and fix the segmented control**: rejected. The user asked for
  the Mac's sidebar interaction, and the one-third split puts the Duo arrangement on the iPad.
- **A new iPad-only layout in the registry**: rejected for now. The Mac's split view already gives the
  needed interaction, and a second copy would have to be kept in step with it.

## Verification

- Builds: the iOS simulator and macOS builds succeed, and the Swift tests pass (2026-12-19).
- On device: none yet. Follow-up: the user checks the iPad sidebar, the sites table, and a site page.
