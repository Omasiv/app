# 0111: A page in the split view's detail column fills the column; the frame is not centred again

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Amends: ADR 0107 (the iPad and the Mac use the sidebar layout) and ADR 0108 (the iPad's target skips the centred frame). Both stay accepted; this extends the rule from the iPad to the Mac.

## Context

On the iPad, the registry's centred frame wrapped the scroll view, and the navigation bar's background was clipped to
the narrow column. The fix (ADR 0108 and the registry modifier) skips the centred frame when the target is `.iPad`.

The Mac has the same arrangement: the site pages sit in the `NavigationSplitView`'s detail column, and the registry's
`.centred(640)` frame narrows them the same way. The navigation bar and its background stop at the centred column, and
a dark strip appears above the page.

## Decision

1. **A page shown in the split view's detail column is not framed again.** The split view has already given the page its
   column. The registry only applies the page background there.
2. **The split view says so with one environment value,** `\.inSplitColumn`, set on the detail column. The registry
   modifier skips the centred frame when the target is `.iPad` or the value is set. No view reads the device idiom.
3. **A page keeps its own width limit where it needs one.** The overview already limits its content to 900 points inside
   its scroll view. Health and Deploys fill the column.

## Consequences

- On a wide Mac window, Health and Deploys lists are as wide as the detail column, not 640 points. Their rows read fine
  at that width; if they need a narrower measure, the page sets it inside its scroll view.
- The phone and the Duo keep the registry's frames. They do not use the split view's detail column.

## Verification

- Build for macOS and the iOS Simulator (iPhone 17).
- On device: check the Mac overview, Health and Deploys (the header should span the detail column, with no dark strip),
  and the iPad's sidebar layout (unchanged).
