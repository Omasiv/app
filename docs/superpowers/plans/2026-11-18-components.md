# Design-language components Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `@pressroom/components` package with the canvas's base components (cards, buttons, pills, badges, notices, nav, toolbar, dialog, popover, toasts) and a dev-only gallery page.

**Architecture:** Simple pieces are Tamagui `styled()` views reading `@pressroom/theme` tokens and state sub-themes; overlays wrap `@tamagui/dialog`, `@tamagui/popover` and `@tamagui/toast`. Nothing in existing screens changes.

**Tech Stack:** React 19, Tamagui 3.3.1, vitest + jsdom + Testing Library.

**Spec:** `docs/superpowers/specs/2026-11-18-components-design.md`

## Global Constraints

- New packages pinned at exactly `3.3.1`: `@tamagui/dialog`, `@tamagui/popover`, `@tamagui/toast`, plus any peer pnpm asks for (`@tamagui/portal`). MIT. Respect `.npmrc` `minimum-release-age`; never override it.
- `ui/components` never imports Wails or `@wailsio/runtime`; no default exports; code in `src/<feature>/` with `index.ts`; tests in `test/` mirroring `src/`.
- No hardcoded colours or sizes: tokens (`$panel`, `$line`, `$accent`, `radius.panel`, `size.button` …) from `@pressroom/theme`.
- DOM-only code (e.g. reading `data-platform`) lives only under a `web/` folder.
- Every component renders inside `ThemeProvider`; tests use a `renderThemed(ui)` helper.
- No existing screen imports `@pressroom/components` in this plan.
- Commit bodies end with `M6`; no attribution lines.

## Review Focus

- Dialog: Escape and backdrop close it, focus moves inside on open and returns to the trigger on close; an `alert` dialog does not close on backdrop click.
- Toasts: several toasts at once all show and each can be dismissed; error toasts don't auto-dismiss; toasts are announced (`role="status"`/`"alert"`).
- Disabled buttons don't fire `onPress` and are exposed as disabled.
- Dark mode: badges, notices and the dark popover use the dark scheme's colours (sub-themes resolve under `dark`).
- NavItem: selected item has `aria-current="page"`; items reachable and activatable by keyboard (Enter/Space).

---

### Task 1: Package skeleton and basic pieces

**Files:**
- Create: `ui/components/package.json` (`@pressroom/components`, deps `@pressroom/theme: workspace:*`, `@tamagui/core: 3.3.1`, peer react `*`)
- Create: `ui/components/src/index.ts`, `src/surface/{Panel.tsx,index.ts}`, `src/controls/{Button.tsx,Pill.tsx,SearchPill.tsx,Kbd.tsx,index.ts}`, `src/status/{Badge.tsx,Notice.tsx,Spinner.tsx,index.ts}`
- Create: `ui/components/test/support/render.tsx` (`renderThemed(ui, {scheme?: "light"|"dark"})` wraps in `ThemeProvider` with an in-memory store set to the scheme)
- Test: `ui/components/test/surface/Panel.test.tsx`, `test/controls/Button.test.tsx`, `test/controls/SearchPill.test.tsx`, `test/status/Badge.test.tsx`, `test/status/Notice.test.tsx`

**Interfaces:**
- Produces:
  - `Panel` (`floating?: boolean`, children, View props)
  - `Button({variant?: "default"|"primary"|"danger"|"ghost", size?: "default"|"small", icon?: ReactNode, disabled?, onPress?, children, "aria-label"?})` → renders a `<button>`
  - `Pill` (row container, 34 px, radius 17)
  - `SearchPill({value, onChange(v: string), placeholder?, shortcut?: string, label: string})` → input with accessible name `label`
  - `Kbd({children})`
  - `Badge({state: StateName | "neutral", children})` (uses `Theme name={state}`)
  - `Notice({kind: "info"|"warn"|"error", title: string, children?, busy?: boolean})` → `role="status"` for info, `"alert"` otherwise; `busy` shows `Spinner`
  - `Spinner({label?: string})` → `role="progressbar"` with name, default "Loading"
  - `renderThemed` (test support)

- [ ] **Step 1: Write failing tests**
  - Panel: renders children; `floating` panel's computed `box-shadow` differs from default.
  - Button: `getByRole("button", {name: "Save"})`; click calls `onPress` once; `disabled` → `toBeDisabled()` and click does not call `onPress`; `variant="primary"` background is `colors.light.accent` (`#3451b2`) and in dark `#8ea6f2`.
  - SearchPill: `getByRole("searchbox"|"textbox", {name: label})`; typing calls `onChange`; `shortcut="⌘K"` text shown.
  - Badge: `state="draft"` text colour is `colors.light.blue` light and `colors.dark.blue` dark.
  - Notice: info has `role="status"`, warn `role="alert"`, title text shown; `busy` shows `role="progressbar"`.
- [ ] **Step 2: Run** `pnpm exec vitest run ui/components` — Expected: FAIL (modules missing).
- [ ] **Step 3: `pnpm install`, implement the components** with `styled()` and token values; Button renders `tag="button"` and maps `disabled` to the DOM attribute.
- [ ] **Step 4: Run** `pnpm exec vitest run ui/components && pnpm exec tsc -p tsconfig.ui.json` — Expected: PASS, no type errors. (Add `ui/components` to the tsconfig include if needed.)
- [ ] **Step 5: Commit** "Add the components package with the basic pieces".

### Task 2: Sidebar nav and Toolbar

**Files:**
- Create: `ui/components/src/nav/{Sidebar.tsx,NavSection.tsx,NavItem.tsx,Toolbar.tsx,index.ts}`, `src/nav/web/platform.ts` (`isMac(): boolean` reads `document.documentElement.dataset.platform === "mac"`, false without a document)
- Test: `ui/components/test/nav/Nav.test.tsx`, `test/nav/Toolbar.test.tsx`

**Interfaces:**
- Consumes: `renderThemed` (Task 1).
- Produces:
  - `Sidebar({label: string, children})` → `<nav aria-label={label}>`; on macOS a top inset of 52 px reserved (`data-window-controls` attribute set) for the native window buttons
  - `NavSection({title: string, children})` → heading + list
  - `NavItem({label, icon?, count?: number, selected?: boolean, onPress})` → a button; `aria-current="page"` when selected
  - `Toolbar({title?: ReactNode, leading?: ReactNode, trailing?: ReactNode, inset?: boolean})` → `role="toolbar"`; `inset` (default: `isMac()`) reserves 78 px leading space for the window buttons

- [ ] **Step 1: Write failing tests**: `getByRole("navigation", {name: "Sites"})`; selected NavItem has `aria-current="page"`, others don't; count text rendered; Enter on a focused item calls `onPress`; with `document.documentElement.dataset.platform="mac"` Sidebar has `data-window-controls` and Toolbar with default inset does too; without it, neither (clean up dataset in `afterEach`).
- [ ] **Step 2: Run** `pnpm exec vitest run ui/components/test/nav` — Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `pnpm exec vitest run ui/components && pnpm exec tsc -p tsconfig.ui.json` — Expected: PASS.
- [ ] **Step 5: Commit** "Add the sidebar nav and toolbar".

### Task 3: Dialog and Popover

**Files:**
- Modify: `ui/components/package.json` (add `@tamagui/dialog`, `@tamagui/popover` at `3.3.1`)
- Create: `ui/components/src/overlay/{Dialog.tsx,Popover.tsx,index.ts}`
- Test: `ui/components/test/overlay/Dialog.test.tsx`, `test/overlay/Popover.test.tsx`

**Interfaces:**
- Consumes: `Button`, `Panel` (Task 1).
- Produces:
  - `Dialog({open, onOpenChange(open: boolean), title: string, description?: ReactNode, actions?: ReactNode, alert?: boolean, children?})` → `role="dialog"` (or `"alertdialog"` when `alert`), named by `title`; scrim dims behind; `alert` ignores backdrop clicks
  - `Popover({trigger: ReactElement, children, dark?: boolean, open?, onOpenChange?})`

- [ ] **Step 1: Write failing tests**
  - Dialog open → `getByRole("dialog", {name: "Rename"})`; focus is inside it; Escape calls `onOpenChange(false)`; backdrop click calls `onOpenChange(false)`; after close focus returns to the trigger button; `alert` → `role="alertdialog"` and backdrop click does not call `onOpenChange`.
  - Popover: clicking trigger shows content; Escape hides it; `dark` content background is the inverted surface (light scheme: dark background `#1c1c1b`-ish, assert it differs from `colors.light.panel`).
- [ ] **Step 2: Run** `pnpm exec vitest run ui/components/test/overlay` — Expected: FAIL.
- [ ] **Step 3: `pnpm install`; implement** on `@tamagui/dialog` (Portal, Overlay, Content, Title, Description) and `@tamagui/popover`; mount Tamagui's `PortalProvider` inside `ThemeProvider` if required (record as a ruling if the theme package needs changing).
- [ ] **Step 4: Run** `pnpm exec vitest run ui/components && pnpm exec tsc -p tsconfig.ui.json` — Expected: PASS.
- [ ] **Step 5: Commit** "Add Dialog and Popover".

### Task 4: Toasts

**Files:**
- Modify: `ui/components/package.json` (add `@tamagui/toast` `3.3.1`)
- Create: `ui/components/src/toast/{ToastProvider.tsx,useToast.ts,index.ts}`
- Test: `ui/components/test/toast/Toast.test.tsx`

**Interfaces:**
- Produces:
  - `ToastProvider({children, duration?: number = 5000})` — renders the viewport bottom-right
  - `useToast(): { toast(t: {title: string, body?: string, kind?: "info"|"success"|"warn"|"error", action?: {label: string, onPress(): void}}): string; dismiss(id: string): void }`

- [ ] **Step 1: Write failing tests** (fake timers): two `toast()` calls show both titles; info toast is `role="status"`, error is `role="alert"`; info disappears after `duration`; error is still shown after `duration * 3`; each toast's "Dismiss" button removes only it; `action` button calls `onPress` and dismisses; `useToast` outside the provider throws "useToast needs a ToastProvider".
- [ ] **Step 2: Run** `pnpm exec vitest run ui/components/test/toast` — Expected: FAIL.
- [ ] **Step 3: `pnpm install`; implement** on `@tamagui/toast` (`ToastProvider`, `ToastViewport`, `Toast`) keeping our own list state (ids, kinds); errors get no duration.
- [ ] **Step 4: Run** `pnpm exec vitest run ui/components && pnpm exec tsc -p tsconfig.ui.json` — Expected: PASS.
- [ ] **Step 5: Commit** "Add toasts".

### Task 5: Gallery, docs, review

**Files:**
- Create: `desktop/frontend/gallery.html`, `desktop/frontend/src/gallery/Gallery.tsx` (every component, a Light/Dark/System switch via `useThemeMode`, buttons that open a dialog, an alert dialog, a popover and each toast kind)
- Modify: `desktop/frontend/package.json` (dep `@pressroom/components: workspace:*`), `desktop/frontend/vite.config.ts` only if needed so `gallery.html` is served in dev but not in the build input
- Modify: `AGENTS.md` §3 (row for `ui/components`), `docs/adr/0023-tamagui-ui-system.md` (Consequences: component packages and gallery)
- Test: `ui/components/test/gallery/smoke.test.tsx` is not needed; instead `cd desktop/frontend && pnpm exec tsc --noEmit && pnpm exec vite build` proves it compiles and the build stays app-only.

- [ ] **Step 1: Write gallery and docs.**
- [ ] **Step 2: Run** `pnpm test` and `cd desktop/frontend && pnpm exec tsc --noEmit && pnpm exec vite build` — Expected: all pass; `dist/` has no `gallery.html`.
- [ ] **Step 3: Commit** "Add the component gallery".
- [ ] **Step 4: Fresh reviewer** (feature-dev:code-reviewer, opus, read-only) on `git diff m6/theme...m6/components` with this plan's Review Focus; one fix pass (each fix RED→GREEN); handoff `.handoff/017-2026-11-18-components.md`.
