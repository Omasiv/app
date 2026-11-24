# Flat Design Language Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn the app's card-on-window look into one flat surface with hairline dividers, keeping elevation only for floating layers.

**Architecture:** Step 1 flattens everything at once through the theme tokens (`win`, `shadow`), the library `Panel`, and the shared CSS classes (`ctl-panel`, `pr-module`, the sidebar and its dock). It adds a `Divider` component. Step 2 is one task per screen, done when the user asks. This plan covers Step 1 and the first screen (Home). Later screens and the final token and class removal get their own short plans.

**Tech Stack:** React 19, Tamagui (`@tamagui/core`), plain CSS in `ui/app/src/styles`, Vitest + Testing Library (jsdom).

**Spec:** `docs/superpowers/specs/2026-11-24-flat-design-language-design.md`

## Global Constraints

- Lines go *between* regions, never around them. No boxed outlines replace the cards.
- Controls keep their shape: `Button`, `IconButton`, `Chip`, `Segmented`, `Tabs`, `NavItem`, `Switch`, `TextField`, `Badge` and `Kbd` keep their radius and fills.
- Floating layers keep `float`, their radius and their hairline border. These are the pills, `ActionBar`, `Fab`, `Popover`, `Menu`, `Dialog`, `Sheet`, `Tooltip` and toasts.
- The frosted pills must look as they do now. The macOS translucent backdrop (`desktop/main.go`) stays.
- The selection and hover fills (`sunk`, `accentWeak`) don't change.
- No new colours and no theme switch. Nothing falls back to the card look.
- Edits go through the Edit tool. Run the tests before each commit, not after every tweak. Commit bodies end with `M6` and carry no attribution.
- Checks: `pnpm typecheck && pnpm test:ui && pnpm format:check`.

## Review Focus

1. **Dark mode pill tint.** The pills sit over a page that is now `panel`-coloured. Their tint must still come from the *old* `win` value, or they look lighter. Task 1 pins this with a test on `--frost`.
2. **Overlays on a same-coloured page.** Popovers, menus and dialogs are `panel` on a `panel` page. If one blends in, raise its border from `$hair` to `$line` (spec scope call). Check this in Task 4's review, not with a test.
3. **`Panel floating` must stay elevated.** Flattening `Panel` must not flatten `floating`. Task 2 tests this.
4. **An empty sidebar dock.** `blur.css` hides an empty dock. The flattened dock must still disappear when it has nothing in it, and must not leave a stray hairline behind. Task 3 covers this in its CSS assertions.
5. **The collapsed rail (84px).** The sidebar's trailing hairline and the flat background must hold when the sidebar is collapsed. Check this in Task 4's review.

---

### Task 1: Flatten the tokens

**Files:**
- Modify: `ui/theme/src/tokens.ts`. In `colors.light` and `colors.dark`, set `win` to the `panel` value and add `frost` with the old `win` value. Set `shadows.*.shadow` to `"none"`.
- Modify: `ui/app/src/styles/blur.css:6`. `--pblur-tint` mixes `var(--frost)` instead of `var(--win)`.
- Modify: any pill or glass rule that mixes `--win` for its frost. Search `ui/*/src/styles` and `ui/components/src` for `win` and switch frost tints to `--frost`. Uses that paint the page stay on `--win`.
- Test: `ui/theme/test/tokens.test.ts`

**Interfaces:**
- Produces: the colour token `frost` (CSS `--frost`), in light `#ecebe8` and in dark `#121211`. `win === panel` in both schemes. `--shadow: none`.

- [ ] **Step 1: Write the failing tests** in `tokens.test.ts`

```ts
it("is one surface: the window is the panel colour, and the page casts no shadow", () => {
  for (const s of ["light", "dark"] as const) {
    expect(colors[s].win).toBe(colors[s].panel);
    expect(cssVariables(s)).toContain("--shadow: none");
  }
});
it("keeps the frosted pills' tint on the old window colour", () => {
  expect(colors.light.frost).toBe("#ecebe8");
  expect(colors.dark.frost).toBe("#121211");
  expect(stylesheets().join("\n")).toMatch(/--pblur-tint:[^;]*var\(--frost\)/);
});
it("leaves floating layers their shadow", () => {
  expect(cssVariables("dark")).toMatch(/--float: 0 2px 6px/);
});
```

(Adjust the `--shadow: none` match to the exact format `cssVariables` emits.)

- [ ] **Step 2: Run** `pnpm exec vitest run ui/theme`. Expected: the new tests FAIL.
- [ ] **Step 3: Make the token and `blur.css` changes** listed under Files.
- [ ] **Step 4: Run** `pnpm exec vitest run ui/theme`. Expected: PASS.
- [ ] **Step 5: Commit** `Flatten the page tokens: one surface, no page shadow`.

### Task 2: A flat `Panel` and a `Divider`

**Files:**
- Modify: `ui/components/src/surface/Panel.tsx`
- Create: `ui/components/src/surface/Divider.tsx`, exported from `surface/index.ts`
- Modify: `desktop/frontend/src/gallery/Gallery.tsx`. Add a `Divider` entry (horizontal, vertical in a row, inset).
- Test: `ui/components/test/surface/Panel.test.tsx` (create, or extend the existing test), `ui/components/test/surface/Divider.test.tsx`

**Interfaces:**
- Produces: `Divider({ orientation?: "horizontal" | "vertical"; inset?: number })`. It renders a 1px `$hair` line, horizontal by default, with `role="separator"` and `aria-orientation`. `inset` is margin in px on both ends of the line.
- `Panel` keeps its props (`floating`, `danger`). The default is a transparent background with no border, no radius and no shadow. `floating` keeps the `$panel` background, the `panel` radius, the 1px `$hair` border and `var(--float)`. `danger` becomes a 1px `$red` top border only.

- [ ] **Step 1: Write the failing tests**

```tsx
it("is flat by default: no border, radius or shadow", () => {
  renderThemed(<Panel testID="p" />);
  const p = screen.getByTestId("p");
  expect(css(p, "box-shadow")).toBe("");
  expect(css(p, "border-width")).toMatch(/^(0|0px|)$/);
});
it("floating stays elevated", () => {
  renderThemed(<Panel testID="f" floating />);
  expect(css(screen.getByTestId("f"), "box-shadow")).toContain("--float");
});
it("danger is a red rule along the top, not a box", () => { /* border-top colour is $red; other sides 0 */ });
// Divider
it("is a horizontal separator by default", () => {
  renderThemed(<Divider />);
  expect(screen.getByRole("separator").getAttribute("aria-orientation")).toBe("horizontal");
});
it("can stand vertically between columns", () => {
  renderThemed(<Divider orientation="vertical" />);
  expect(screen.getByRole("separator").getAttribute("aria-orientation")).toBe("vertical");
});
```

In jsdom, colours read as CSS variables. Compare with `css()` from `test/support/render`. Where padding or margin can't be read, compare `_m…`/`_p…` class names (see the 084 handoff notes).

- [ ] **Step 2: Run** `pnpm exec vitest run ui/components/test/surface`. Expected: FAIL.
- [ ] **Step 3: Implement** `Divider`, the `Panel` variants and the gallery entry.
- [ ] **Step 4: Run** `pnpm exec vitest run ui/components && pnpm test:ui`. Expected: PASS. Fix any app test that asserted a card border or shadow by updating its expectation, not by restoring the look.
- [ ] **Step 5: Commit** `Panel is flat; add Divider`.

### Task 3: Flatten the shared classes and the shell

**Files:**
- Modify: `ui/app/src/styles/controls.css:162` (`.ctl-panel`), `settings.css:58` and `entry-editor.css:9` (`.pr-module`). Each gets a transparent background, no border, no radius and no shadow. Keep `box-sizing` and `min-width`.
- Modify: `ui/app/src/styles/shell.css`, `.pr-sidebar`. Background transparent, no border, radius or shadow, `margin: 0`. Add `border-right: 1px solid var(--hair)`. Keep the padding and the macOS `padding-top: 40px`.
- Modify: `ui/app/src/styles/layout.css:318`, `.pr-sidebar-dock`. No background, radius or ring. Add `border-top: 1px solid var(--hair)` on the dock. Remove the inner `border-top` on `.pr-sidebar-foot` that only separated it from status lines. The dock line covers that now.
- Modify: `ui/app/src/styles/home.css`, the `.hm-*` pane gap (about line 50, `gap: 10px`). Set it to `0`, and give `.hm-act` `border-left: 1px solid var(--hair)`. This keeps the Home screenshot coherent until Task 5.
- Modify: `AGENTS.md`, the `ui/components` row. Append: "The page is flat: one background, regions separated by `Divider` or a 1px `--hair` line, never boxed; only floating layers have elevation; controls keep their shape."
- Test: `ui/theme/test/tokens.test.ts`. It already reads every stylesheet with `stylesheets()`.

**Interfaces:**
- Consumes: `--frost` and `--shadow: none` from Task 1.

- [ ] **Step 1: Write the failing test.** A helper `rule(sel)` returns the body of the first CSS rule whose selector list is exactly `sel`, from `stylesheets()`.

```ts
it("draws no cards: shared panes and the sidebar are flat", () => {
  for (const sel of [".ctl-panel", ".pr-module", ".pr-sidebar", ".pr-sidebar-dock"]) {
    const body = rule(sel);
    expect(body, sel).not.toMatch(/box-shadow:\s*(?!none)/);
    expect(body, sel).not.toMatch(/border-radius/);
  }
  expect(rule(".pr-sidebar")).toMatch(/border-right:\s*1px solid var\(--hair\)/);
});
```

- [ ] **Step 2: Run** `pnpm exec vitest run ui/theme`. Expected: FAIL.
- [ ] **Step 3: Make the CSS and AGENTS.md changes** listed under Files.
- [ ] **Step 4: Run** `pnpm typecheck && pnpm test:ui && pnpm format:check`. Expected: PASS. In jsdom, check that the empty-dock rule in `blur.css` still hides the dock: an existing shell test should cover it. If none does, add one to `ui/app/test/shell/` that renders the settings view and expects the dock to be absent or hidden.
- [ ] **Step 5: Commit** `Flatten shared panes, the sidebar and its dock`.

### Task 4: User review checkpoint

- [ ] **Step 1:** Ask the user to run `pnpm dev`. Have them check Home, an entry, Settings, Reader, Media, Library and Health in light and dark, plus the collapsed rail, popovers, menus, dialogs and the frosted pills (Review Focus 1, 2 and 5).
- [ ] **Step 2:** From their screenshots, write the step-2 list into this plan under "Later screens": each screen, and what looks unstructured or still boxed. If an overlay blends into the page, raise its border from `$hair` to `$line` in its own commit (`Overlays keep an edge on the flat page`).
- [ ] **Step 3:** If the selection fills look too faint (spec: a follow-up), note it for the user. Don't change it here.

### Task 5: Home, flat

**Files:**
- Modify: `ui/app/src/home/Home.tsx`, `SitesPane.tsx`, `ActivityPane.tsx` and `ActivityCard.tsx`. Drop `ctl-panel` from `hm-sites`, `hm-act` and `hm-none`. In `ActivityCard`, replace `<Card>` with a plain row.
- Modify: `ui/app/src/styles/home.css`. Remove the card styling that is now dead (radius, `--panel`/`--win` backgrounds as at about line 394, and the gaps between cards). Put a `Divider` or a `--hair` line between the "Needs attention" and "Other sites" groups and between the Activity day groups. Rows inside a group are separated by spacing only (both lists are short). Keep a 16px inner gutter.
- Test: `ui/app/test/home/` (the existing Home tests).

**Interfaces:**
- Consumes: `Divider` from Task 2.

- [ ] **Step 1: Write the failing test** in the Home tests:

```tsx
it("separates the site groups and the activity days with dividers, not cards", async () => {
  // render Home with the fake bridge: one site needing attention, one not, activity on two days
  expect(screen.getAllByRole("separator").length).toBeGreaterThanOrEqual(2);
  expect(document.querySelector(".ctl-panel")).toBeNull();
});
```

- [ ] **Step 2: Run** `pnpm exec vitest run ui/app/test/home`. Expected: FAIL.
- [ ] **Step 3: Make the Home changes** listed under Files.
- [ ] **Step 4: Run** `pnpm typecheck && pnpm test:ui && pnpm format:check`. Expected: PASS.
- [ ] **Step 5: Commit** `Home on the flat page: dividers between groups`. Then ask the user for a screenshot.

## Later screens (filled in at Task 4)

Each later screen is one task in the same shape as Task 5: drop the card wrappers, add dividers between groups, delete dead card CSS, and add a test that asserts separators and no `ctl-panel`/`pr-module`/`Card`. Once no screen uses them, a final task removes `Card`, the non-floating `Panel` default, `.ctl-panel`, `.pr-module`, the `shadow` token and the `win` token (moving its uses to `panel`), and updates `tokens.test.ts`.
