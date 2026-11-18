# Theme on Tamagui (design)

- Date: 2026-11-18 · Milestone: M6 · Branch: `m6/theme` (on `m6/ui-structure`)

## Intent
First foundation for the UI redesign: one theme for desktop now and the Expo app later, from the design canvas's Foundation board. The user asked for an existing design system usable on mobile, not hand-built pieces, and picked Tamagui (over gluestack-ui and shadcn + shared tokens).

## Goals
- React 18 → 19 everywhere (Tamagui 3 needs React ≥ 19).
- `ui/theme` (`@pressroom/theme`): Tamagui config with the Foundation tokens: surfaces (window, glass, panel, inset/sunk, line, hair, text, muted, faint), accent, accent-weak, accent-ink, states (published/green, draft/blue, new/violet, warn/amber, error/red, each with a background), shadows (shadow, float), radii (pill 17, panel 14, input 8, chip 10), spacing, type sizes (meta 11, label 11.5, body 13, toolbar title 15), fonts (system UI; Source Serif 4 for reading; JetBrains Mono). Light and dark themes; state sub-themes (`published`, `draft`, `new`, `warn`, `error`).
- `ThemeProvider` + `useThemeMode()` → `{ mode: "light"|"dark"|"system", resolved: "light"|"dark", setMode }`. Default `system`; follows the OS when `system`.
- Preference saved per device through `PreferenceStore { get(key): string|null; set(key, value): void }` passed by the shell (desktop: localStorage, wrapped in try/catch).
- The same tokens are emitted as the CSS variables `app.css`/`forms.css`/`editor.css` use today, so current screens take the new palette now.
- A Light / Dark / System switch in the header.
- ADR 0023: Tamagui as the cross-platform UI system.

## Non-goals
Components (step 2), keymap + palette (step 3), WYSIWYG (dropped), the Tamagui compiler (runtime only for now), restyling screens.

## Constraints
- Exact pinned versions: tamagui 3.3.1 family, MIT (3.3.3 was too new for `.npmrc` minimum-release-age). React 19.x. User approved the dependency.
- `ui/*` stays free of Wails; the theme package also free of DOM-only APIs except behind the web provider (mobile-safe).
- vitest (jsdom) and `vite build` keep working; 184 tests stay green.
