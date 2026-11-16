# 0012: Interface structure

- Status: accepted (2026-11-16)

## Decision

**Screens live in `ui/app`, shared pieces in `ui/forms` and `ui/editor`.** `desktop/frontend` only mounts `<App bridge={wailsBridge} />` and imports the CSS. The Expo app will mount the same `App` with its own bridge. Nothing in `ui/*` imports Wails.

**Navigation is a reducer, not a router.** `ui/app/src/nav.ts` holds the current screen (onboarding, collection, entry, new entry, drafts) and whether it has unsaved changes. A move asked for while dirty waits for Discard or Cancel. A desktop app has no URLs to keep, and a reducer is simple to test.

**Styling is plain CSS on design tokens.** `ui/app/src/tokens.css` defines colours, spacing, radii and type as custom properties, with dark values under `prefers-color-scheme`. Component CSS uses only those. No CSS framework.

**The fake bridge is the test seam.** `createFakeBridge` is an in-memory `Bridge` that follows ADR 0011 (drafts per entry, stale bases refused, no-op saves). Every screen is tested against it in jsdom with Vitest and Testing Library; `pnpm test` runs them and type-checks `ui/*` with `tsconfig.ui.json`.

**Saves send only what changed.** `formDiff` gives `SaveDraft` the changed keys and the cleared ones. The body is sent only when the user edited it, so a file's line endings are never rewritten by an untouched body (a browser text control turns CRLF into LF). Dates the user did not touch are shown as written and never reformatted.

**Conflicts keep the user's work.** A "changed elsewhere" save leaves the form as typed; Reload loads the new version and shows the unsaved text to copy.

**The preview is sanitised.** Markdown goes through `marked` (GFM) and then DOMPurify, which also drops frames and form controls. Entry titles and field values are always rendered as text.

**Links open in the user's browser** through `Bridge.openUrl`, which the desktop implements with the Wails browser call.

## Consequences

- Adding a screen means a `Screen` kind, a component in `ui/app` and a test against the fake bridge.
- The fake bridge must follow core changes to the content contract, or screen tests will pass against behaviour the core no longer has.
