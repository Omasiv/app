# Flat design language

- Date: 2026-11-24
- Milestone: M6
- Branch: `m6/design-language`

## Intent

The app draws each region as a card: the sidebar, the site list, the Activity pane, the account box, settings blocks and the editor's modules each sit on a raised panel with a 14px radius, a hairline border and a soft shadow, over a darker window colour. The result is busy, and the boxes tell the user nothing (see the Home screenshot that started this: three cards side by side, a fourth card for the account inside the sidebar card). We move to a flatter language: one background, regions separated by hairlines, and elevation kept only for things that really float.

## Goals

- One surface for the page. The window, sidebar and content share one background colour.
- Structure from hairline dividers: 1px lines between regions (sidebar | main | side pane) and, where a region holds a list, between groups or rows.
- Elevation means "above the page". Shadows stay only on floating layers.
- Done in two steps: flatten everything at once through tokens and shared classes, then fix each screen's structure.

## Non-goals

- Controls keep their shape: `Button`, `IconButton`, `Chip`, `Segmented`, `Tabs`, `NavItem`, `Switch`, `TextField`, `Badge`, `Kbd` keep their radius and fills.
- Floating layers keep their look: the frosted pills (title pill, search pill, view toggle, Add site's group, `Pill`, `SearchPill`), `ActionBar`, `Fab`, `Popover`, `Menu`, `Dialog`, `Sheet`, `Tooltip` and toasts keep the `float` shadow, radius and border.
- No new colours or type scale; this is about surfaces.

## Anti-goals

- A grid of boxed outlines. Removing cards must not mean drawing a border around every region: lines go *between* regions, never around them.
- Lost affordances. Hover, selection and focus states (`sunk`, `accentWeak`, focus rings) stay as visible as they are now.
- A theme switch or fallback to the card look. No two design languages side by side (no backward compatibility, per the project's rule).

## Approaches

1. **New layout pieces, screen by screen.** Add `Pane`/`SplitView`, migrate one screen at a time, delete `Panel` at the end. Clean steps, but the app is half cards and half flat for a while.
2. **Flatten tokens and shared classes first, then fix screens (chosen).** One change makes every card flat at once (tokens, `Panel`, `ctl-panel`, `pr-module`); then each screen gets its dividers and loses dead wrappers. The whole app turns flat in one go; screens look under-structured until their pass lands.
3. **A "flat" theme variant.** Both looks side by side behind a switch. Rejected: two design languages to maintain, against the no-fallbacks rule.

The user picked 2.

## Design

### Step 1: flatten (one change)

Tokens (`ui/theme/src/tokens.ts`, CSS vars from `css.ts`):
- `win` takes `panel`'s value in both schemes, so the window and the regions are one colour. *(My call: the lighter `panel` value wins, because inputs, popovers and dialogs already sit on `panel` and keep reading the same.)* `win` stays as a token for now; step 2 removes its uses and then the token.
- `shadow` becomes `none` in both schemes. Every `var(--shadow)` (36 uses in `ui/app/src/styles`, plus `Panel`) goes flat at once. `float` is unchanged.

`ui/components`:
- `Panel` (and its alias `Card`): transparent background, no border, no radius, no shadow; padding unchanged for now. The `floating` variant keeps the `float` shadow, panel background, radius and hairline border (it is the floating case). The `danger` variant becomes a red 1px top divider instead of a red box. *(My call.)*
- Add `Divider`: a 1px `$hair` line, `orientation: "horizontal" | "vertical"` (horizontal by default), with optional inset. `role="separator"` with `aria-orientation`. Test and gallery entry.
- `Sidebar` gets a vertical hairline on its trailing edge.

`ui/app/src/styles`:
- `.ctl-panel` and both `.pr-module` rules (settings.css, entry-editor.css): transparent background, no border, no radius, no shadow.
- The shell lays the sidebar, main area and any side pane edge to edge, separated by vertical hairlines, with the gaps that used to show the window colour between cards removed. *(The builder finds the exact rules in `shell.css`/`layout.css`.)*
- The sidebar's account box (`webxsid` + settings gear) loses its box and sits under a horizontal hairline.

After step 1, run the screens in `pnpm dev` (light and dark) and list what needs a structural pass.

### Step 2: per screen, as needed

For each screen, in the order the user asks for them (Home first, as in the screenshot):
- Remove wrappers that only existed to make a card (`ctl-panel`, `pr-module`, `Card`) where they no longer group anything.
- Put hairlines between regions and, in lists, between groups (Home's "Needs attention" / "Other sites"; Activity's day groups). Rows within a group get a divider only where scanning needs it (tables and long lists); short lists rely on spacing.
- Keep each region's inner gutter (about 16px) so text doesn't touch the lines.
- Delete CSS that step 1 left dead (`box-shadow: var(--shadow)` lines, radius on flat regions).

When no screen uses them: remove `Card`, the flat-only `Panel` (keep the floating surface as the library's internal surface for overlays), `ctl-panel`, `pr-module`, the `shadow` token and the `win` token.

### Rules (for AGENTS.md once step 1 lands)

- The page is flat: one background, regions separated by `Divider` or a 1px `--hair` line, never wrapped in a box.
- Only floating layers have elevation (`float` shadow, radius, border).
- Controls keep their own shape.

## Decided with the user

- **Selection and hover fills stay as they are** (`sunk`, `accentWeak`). Step 1's review checks them on the one-colour page, light and dark; if they read too faint, strengthening them is a follow-up change.
- **The macOS translucent backdrop stays** (`MacBackdropTranslucent` in `desktop/main.go`). The frosted pills must look as they do now: `blur.css` builds the pill tint from `--win`, so step 1 retunes that tint (e.g. pin it to the old `win` value as its own variable) so the pills don't go lighter when `win` takes `panel`'s value.

## Scope calls

- Step 1 touches only the shared pieces: the `win` and `shadow` tokens, `Panel`/`Card`, `ctl-panel`, both `pr-module` rules, the shell's inter-region gaps and the sidebar's account box. Screen CSS that draws its own card (its own radius and `--panel`/`--win` background, e.g. Home's rows in `home.css`) waits for that screen's step 2 pass. *(My call: keeps step 1 small and reviewable.)*
- Floating layers keep `float` and their hairline as they are. If one blends into the now same-coloured page in review, its border may go from `$hair` to `$line`; that's a step 2 fix, not a new colour. *(My call.)*
- The Rules section goes into AGENTS.md (the `ui/components` row) in step 1. No ADR: it changes how things look, not the architecture, the same reasoning as the components overhaul. *(My call.)*

## Left to the builder

- Exact padding inside flattened regions, and which screen CSS rules to touch to remove inter-card gaps.
- Where step 1 leaves something visibly broken (e.g. a block that relied on its card to read as a group), note it for step 2 rather than fixing structure in step 1.
- Test updates where a test asserts a card's border or shadow.

## Checks

`pnpm typecheck && pnpm test:ui && pnpm format:check`; library additions get tests and a gallery entry; the user reviews by screenshot in `pnpm dev`, light and dark.
