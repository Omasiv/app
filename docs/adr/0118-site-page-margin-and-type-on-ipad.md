# 0118: The site page margin is 20 pt on the iPad and 24 pt elsewhere, shared by the site list and the overview; the iPad's list text is larger

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Related: ADR 0116 (grouped site list)

## Context

On the iPad, the site list and the overview both kept 24 pt from the window's edge. In a narrow iPad window that left a
wide gap on both sides, and the list's text (captions and footnotes) was too small to read comfortably.

## Decision

1. **One margin for the site pages** (`SitePageMetrics.margin(for:)`): 20 pt on the iPad (the system's large-title inset, matching the "Sites" title's left edge), 24 pt on the Mac and other
   targets. The site list and the site overview both use it, so their edges line up.
2. **The iPad's site list text is larger:** the name uses the title-3 size, the host and the deploy line use the
   subheadline, the counts use the body size, and the column titles use the subheadline. The Mac keeps its sizes.

## Consequences

- The overview and the list keep one measure on every target, because both read the same margin.
- The iPad's column widths for the counts are unchanged; if larger digits clip on a narrow window, widen the columns.

## Verification

- `swift test` in `OmasivUI`: 92 tests pass.
- Builds: the Mac, the iPad Air 11-inch (M4) and the other targets.
- On device: the iPad's site list and overview edges line up, and the list text reads at a comfortable size.

## Amendment: left-aligned on the iPad

On the iPad the site list and the overview are left-aligned at the margin, so the cards start at the same edge as the
page title. The 900 pt maximum width still applies. The Mac keeps the content centred.

