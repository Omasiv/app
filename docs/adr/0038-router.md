# 0038: A memory router holds where the app is

Status: accepted

## Context

Screens were a hand-written reducer over a `Screen` union with its own history stack. Nothing separated
"outside a site" (Home, onboarding) from "inside a site", so shared chrome (header crumbs, sidebar) had to
guess, and Home kept looking like a site page.

## Decision

- `react-router` 7.18.0 (MIT), pinned, with a **memory** router: the desktop window has no address bar.
- Every screen has an address (`ui/app/src/shell/routes.ts`): `/home`, `/welcome/<step>`, and everything
  else under `/sites/:siteId/...`. `screenPath` and `parseScreen` convert between the `Screen` union and
  addresses, and have round-trip tests.
- `useNav` (`shell/useNav.ts`) derives the current `Screen` from the router and keeps the unsaved-changes
  guard: a move away from a dirty screen is held until confirmed or cancelled. Back and forward are the
  router's history.
- Navigations the app makes for itself (landing in a site) are replaces; only the user's moves (push, pop)
  change the selected site.

## Consequences

- Moves commit asynchronously; tests wait for the screen they expect (`renderApp` waits for Home to go).
- A future mobile shell can reuse the same addresses.
- The route tree (`ui/app/src/routes`) nests Home and `sites/:siteId` as separate layouts inside one window `Frame`; `welcome/*` and `loading` have no chrome. `App.tsx` keeps the shared state and offers it through `ShellContext`.
- Each layout owns its chrome: `Frame mode="home"|"site"` picks the sidebar and the header trail. Route components read the site, collection, entry and tab from the address, not from a screen value.
