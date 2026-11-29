# Site-copy dialog navigation

The user chose navigation after reviewing the compact-dialog versus step-flow approaches. Implement the selected step flow in the existing copy dialog, using its current theme and shared controls.

## Approaches

- Compact continuous form: less navigation, but mappings, final values and media still compete for space.
- **Selected: Destination → Fields → Media & review.** Shorter focused panels, with explicit navigation and a final confirmation. Existing choices remain in the hook when switching panels.

## Layout and behavior

- Keep the title and a compact three-step navigation visible. Show one step at a time. Use shared Buttons composed with semantic navigation; no custom controls or keyboard listeners.
- Destination contains site and collection. Next is available once preparation succeeds for that selection. Preparing/reviewing does not write anything.
- Fields contains the slug, compact aligned source-to-destination mappings, destination values and optional canonical attribution. Hide repeated visual “Map …” labels while retaining accessible names. Use consistent full-width selects within layout cells. Revision details are secondary, rather than a long exposed hash.
- Media & review contains media handling, configured target/binding choices, portability acknowledgments, output path and diagnostics. Show this step even when media blockers prevent creation. The final action is Create draft only here, subject to existing server review and operation guards.
- Back and Next are in `Dialog.actions`; Cancel remains available under existing busy guards. Visited steps can be revisited through the navigation. Preserve values, mappings, media choices and operation identity; changing destination invalidates dependent review as it does today.
- Use the Dialog's single scroll body. Remove the inner max-height/overflow and sticky footer. Maintain a comfortable minimum content height without overflowing short/narrow windows. Reset/focus the visible step heading on navigation so keyboard users retain context.
- Recovery notices and stale-refresh errors remain reachable from all steps. A settings return with `initialDestination` re-prepares and returns to Media & review. No lost-response, stale-source, generation, target-binding or double-create protections may be weakened.

## Scope and verification

UI only: no Go/API changes or dependencies. Keep existing copy behavior and tests, adapting interactions to the new steps. Add navigation, preservation and final-action gating coverage. Run sitecopy/flow/EntryScreen/guards/theme tests, typecheck, touched formatting and diff checks. Attempt visual inspection if browser access is available; report any environment limitation honestly.
