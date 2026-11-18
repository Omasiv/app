# 0023: Tamagui as the cross-platform UI system

- Status: accepted (2026-11-18)

## Context

The UI redesign needs a theme and a set of components (cards, pills, nav, dialogs, toasts, a command palette) that the desktop app (Wails, React in a webview) and the coming Expo app can share. The current UI is hand-written React with plain CSS. The user asked for an existing design system usable on mobile too, not hand-built pieces. The look comes from the design canvas (Foundation board: floating panels on a window background, pills, a 14 px panel radius, five state colours).

Options weighed:
- **Tamagui**: one theme and component system for React and React Native; on the web it renders DOM and CSS; ships Button, Dialog, Popover, Sheet, Toast and more. MIT.
- **gluestack-ui v2 / react-native-reusables**: shadcn-style copy-in components on NativeWind; web through react-native-web. MIT. Components become our code to keep up.
- **shadcn/ui + a shared tokens package**: best desktop result, but web-only; mobile would get a second component set.

## Decision

- Use **Tamagui** (pinned, `@tamagui/core` 3.3.1 now; component packages added as they are used). React moves to 19 (Tamagui 3 needs it), pinned through a root pnpm override.
- **`ui/theme` (`@pressroom/theme`)** holds the design tokens as plain data (`tokens.ts`, mobile-safe), the Tamagui config (light, dark and a sub-theme per state: `published`, `draft`, `new`, `warn`, `error`) and the same tokens as CSS variables for the stylesheets that predate Tamagui.
- **Theme mode** is light, dark or system (default), saved per device through a `PreferenceStore` the shell passes (desktop: localStorage; mobile: AsyncStorage). `ThemeProvider` (`@pressroom/theme/web`; the root entry has no DOM code) mirrors it on `<html data-theme>`, which selects the CSS variables; desktop's `index.html` sets it before the first paint.
- Screens move onto Tamagui components gradually during the redesign; the old CSS keeps working meanwhile.
- The Tamagui compiler is not used yet (runtime only); it can be added for speed later.
- The repo's `.npmrc` `minimum-release-age` (7 days) stays: versions are picked to satisfy it.

## Consequences

- One theme for both platforms; mobile reuses `ui/theme` as is.
- About 62 KB (23 KB gzipped) more JavaScript on desktop, before components.
- react-native-web comes in as a transitive dependency of Tamagui on the web.
- The CodeMirror editor stays web-only; mobile needs its own editor.
- `ui/components` (`@pressroom/components`) holds the base components. Overlays use `@tamagui/dialog`, `@tamagui/popover` and `@tamagui/toast` (3.3.1, MIT), and the config uses the CSS animation driver (`@tamagui/animations-css/extras`); mobile will need a native driver. A dev-only `desktop/frontend/gallery.html` shows them; it isn't in the build.
- In Tamagui 3.3.1 colour tokens are written `$accent` but space, size, radius and font tokens without the `$` (`"pill"`, `"body"`), and pseudo states inline (`opacity: { default: 1, hover: 0.9 }`).
