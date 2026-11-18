# Design-language components (design)

- Date: 2026-11-18
- Milestone: M6 (UI foundations, step 2 after the theme, ADR 0023)
- Branch: `m6/components` (on `m6/theme`)

## Intent

The redesign will be built from a small set of base components that follow the design canvas (Foundation board and the Library boards) and work on desktop now and on mobile later. This step builds those components and nothing else.

## Goals

- A new package `ui/components` (`@pressroom/components`) on Tamagui and `@pressroom/theme`.
- Components:
  - **Panel / Card:** panel background, 14 px radius, hairline border, `shadow`; `floating` variant uses `float`.
  - **Button:** 30 px default and 26 px `small`, fully rounded; variants `default`, `primary` (accent), `danger` (red fill), `ghost`; disabled state; optional icon.
  - **Pill:** 34 px toolbar pill (radius 17) for grouped controls; **SearchPill** (pill with an input and a shortcut hint).
  - **Badge:** 18–20 px chip in a state colour (`published`, `draft`, `new`, `warn`, `error`) through the theme's state sub-themes, plus `neutral`.
  - **Kbd:** a shortcut key hint.
  - **Notice:** inline `info` (blue, optional spinner) and `warn` (amber) and `error` (red), with a title and body; `role="status"` or `role="alert"`.
  - **Spinner.**
  - **Sidebar nav:** `Sidebar`, `NavSection` (heading), `NavItem` (icon, label, count, selected = accent tint, keyboard focusable, `aria-current`).
  - **Toolbar:** the bar above a pane: title, leading and trailing slots. On macOS (`data-platform="mac"`, already set by desktop) the sidebar/toolbar top-left leaves room for the native window buttons that Wails draws; no traffic lights are drawn by us.
  - **Dialog:** modal on a dim scrim (`@tamagui/dialog`): title, description, actions; `alert` variant for confirmations (e.g. delete); Escape and backdrop close, focus trapped and restored.
  - **Popover:** floating panel anchored to a trigger (`@tamagui/popover`); a `dark` variant for the inverted action bar ("Add highlight").
  - **Toasts:** `ToastProvider` + `useToast()` → `toast({title, body?, kind: info|success|warn|error, action?})` (`@tamagui/toast`); styled as floating notices, stacked bottom-right, auto-dismiss (errors stay until dismissed), announced to screen readers.
- A dev-only **gallery** page (`desktop/frontend/gallery.html`, served by the Vite dev server) showing every component in light and dark. Not part of the app.

## Non-goals

- Using the components in any existing screen (the UI sprint does that).
- Library-only pieces (HN marker, highlight block, quote card): they belong to the Library screen.
- Command palette and key bindings (next step), WYSIWYG editor.
- Sheet / mobile-only overlays (added when mobile starts).
- Icons set: components take an icon node; picking an icon library is later.

## Anti-goals

- Hand-written focus traps, portals or toast queues: those come from Tamagui.
- Hardcoded colours or sizes: everything from `@pressroom/theme` tokens.
- DOM-only code outside a `web/` folder.

## Constraints

- AGENTS.md: `ui/*` never imports Wails; no default exports; code in `src/` by feature with `index.ts`; tests in `test/` mirroring `src/`.
- Dependencies pinned at 3.3.1 (`@tamagui/dialog`, `@tamagui/popover`, `@tamagui/toast`, and their peers such as `@tamagui/portal`), MIT, satisfying `.npmrc` minimum-release-age.
- Accessible: proper roles and names, keyboard reachable, visible focus (accent outline), contrast from the tokens.
- Tests run in vitest + jsdom (Tamagui renders DOM on the web).

## Approaches (picked: A)

- **A. Tamagui packages for overlays, our `styled()` pieces for the rest.** Dialog/Popover/Toast bring focus, Escape, positioning and announcements on web and native. More pinned packages, more bundle. **Picked by the user.**
- B. `@tamagui/core` only, overlays written by hand: no new packages, but we own focus traps, portals and the toast queue on two platforms.
- C. Radix overlays styled with Tamagui: best web behaviour, but no mobile.

## Left to the builder

- Exact prop names beyond those above; component file split.
- How the gallery toggles light/dark (a switch using `ThemeProvider`).
- Animations: none or Tamagui's CSS driver, kept short; respect reduced motion.
- If a Tamagui package misbehaves in jsdom, wrap tests accordingly and note it; if it pulls in something large, ask.
