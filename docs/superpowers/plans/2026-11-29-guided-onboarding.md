# Guided onboarding Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the text welcome page with an animated SVG scene and carry a pinned animated map beside every add-site step.

**Architecture:** Pure-data beats (`beats.ts`) plus inline-SVG React scene components animated with the `motion` library, rendered by a `StepMap` next to the unchanged step forms in `AddSiteFlow`. No core or bridge change.

**Tech Stack:** React 19-style function components, `motion` 14.14.0 (`motion/react`), plain CSS on existing tokens, vitest + the fake bridge.

**Spec:** `docs/superpowers/specs/2026-11-29-guided-onboarding-design.md` (and `docs/adr/0071-guided-onboarding-motion.md`). Visual reference: `.superpowers/brainstorm/*/content/combined-v1.html` (open it in a browser; it holds the exact shapes and timings the scenes reproduce).

## Global Constraints

- Dependency: `motion` pinned exactly at `14.14.0`, MIT, added only to `ui/app/package.json`; never imported by `ui/components` or `ui/theme`.
- Scenes live in `ui/app/src/onboarding/scenes/`; CSS in `ui/app/src/styles/onboarding-scenes.css` imported from `app.css` (never written into `app.css`). Tests only in `ui/app/test/onboarding/`, mirroring `src/`.
- No default exports, strict TS, function components. Product name is `omasiv`; the word `pressroom` appears nowhere.
- Colours from existing tokens only: `--accent` for flow and highlight, `--ok` (or the existing success token; check `ui/app/src/tokens.css`) for check marks, `--hair` for strokes, `--panel`/`--text`/`--muted` for surfaces and text.
- Welcome scene loops 10 s; beats loop 6 s. Reduced motion shows a still final frame and animates nothing. Scenes pause when `document.hidden`.
- Every control is usable from the first frame; no layout shift when a scene starts, loops or stops (SVGs have a fixed `viewBox` and the container reserves its aspect ratio).
- Existing behaviour of the steps (sign-in, repository, setup, adding, found, local) does not change. The headline "Write for your site, straight into its repository" stays (existing tests match it).
- Commits: imperative subject ending `(M7)`, last line `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>` for Haiku implementers.

## Review Focus

- Window hidden or tab switched mid-loop: motion must pause and resume (Task 1 test).
- Reduced motion on: no running animation anywhere, final frame drawn (Tasks 2 to 4 `still` tests).
- Going Back and forward between steps: the map always shows the current step's caption and never blanks or double-mounts (Task 5 test).
- Flow opened from inside the app (`entry="app"`, a 640px sheet): no welcome scene, map is a compact strip, not two columns (Task 6 test).
- Open a folder path: the map shows the local beat (no keychain, no host node) and the Found step after it works (Task 6 test).

---

### Task 1: Dependency, beat data and motion hook

**Files:**
- Modify: `ui/app/package.json` (add `"motion": "14.14.0"`), `pnpm-lock.yaml`
- Create: `ui/app/src/onboarding/scenes/beats.ts`, `ui/app/src/onboarding/scenes/useSceneMotion.ts`, `ui/app/src/onboarding/scenes/index.ts`
- Test: `ui/app/test/onboarding/scenes/beats.test.ts`, `ui/app/test/onboarding/scenes/useSceneMotion.test.tsx`

**Interfaces:**
- Produces (`beats.ts`): `type BeatId = "signin" | "repository" | "setup" | "adding" | "found" | "local"`; `interface Beat { id: BeatId; caption: string; seconds: number }`; `const BEATS: Record<BeatId, Beat>` (all `seconds: 6`); `const WELCOME: { caption: string; seconds: number }` (`seconds: 10`); `function beatForStep(step: string): BeatId | null` (`"welcome"` and unknown ids give `null`; every other flow step id maps to the same-named beat).
- Produces (`useSceneMotion.ts`): `function useSceneMotion(): { animate: boolean }`. `animate` is false when the user prefers reduced motion, when `window.matchMedia` is missing (jsdom), or when `document.hidden`; it updates on the media query's `change` event and on `visibilitychange`.
- Captions (exact): signin "Your sign-in stays in the system keychain."; repository "Pick the repository your site lives in."; setup "We recognise your site generator from its files."; adding "Files come down to this computer. Nothing is copied to a service."; found "Your collections are ready. Drafts sync privately, and it works offline."; local "Your folder is read in place. No account needed."; welcome "You write a post, it goes into your repository, and your host builds the page. No server in between."

- [ ] **Step 1: Write failing tests.** `beats.test.ts`: `beatForStep("signin") === "signin"`, `beatForStep("welcome") === null`, `beatForStep("nope") === null`; every `BEATS[id].caption` is non-empty and the text `pressroom` appears in none. `useSceneMotion.test.tsx` (renderHook): with `window.matchMedia` stubbed to `matches:false` and `document.hidden=false` → `animate` is true; stub `matches:true` → false; no `matchMedia` → false; dispatching `visibilitychange` with `document.hidden=true` flips it to false.
- [ ] **Step 2: Run to fail.** `pnpm exec vitest run ui/app/test/onboarding/scenes` → FAIL (modules missing).
- [ ] **Step 3: Install.** `pnpm --filter @omasiv/app add motion@14.14.0 --save-exact`; confirm `ui/app/package.json` shows exactly `"motion": "14.14.0"` and the licence in `node_modules/motion/package.json` is MIT. Skim `node_modules/motion/` typings for the `motion/react` exports (`motion`, `AnimatePresence`, `useReducedMotion`) so later tasks use the installed API.
- [ ] **Step 4: Implement** `beats.ts`, `useSceneMotion.ts` (plain React hooks, no motion import needed) and `index.ts` re-exporting both. Implement exactly the signatures above.
- [ ] **Step 5: Verify.** `pnpm exec vitest run ui/app/test/onboarding/scenes` PASS; `pnpm typecheck` clean; `pnpm format:check` clean.
- [ ] **Step 6: Commit** `Add the motion dependency, beat data and scene motion hook (M7)`.

### Task 2: Welcome scene

**Files:**
- Create: `ui/app/src/onboarding/scenes/WelcomeScene.tsx`, `ui/app/src/styles/onboarding-scenes.css` (scene rules only for now); modify `ui/app/src/styles/app.css` (add `@import "./onboarding-scenes.css";` after the `add-site.css` import); modify `ui/app/src/onboarding/scenes/index.ts`
- Test: `ui/app/test/onboarding/scenes/WelcomeScene.test.tsx`

**Interfaces:**
- Consumes: `WELCOME` (Task 1), `useSceneMotion` (Task 1).
- Produces: `function WelcomeScene(props: { still?: boolean }): JSX.Element`. `still` overrides the hook (tests and reduced motion). Root is `<svg role="img" aria-label={WELCOME.caption} data-still={String(still)} viewBox="0 0 700 250" className="sc-welcome">`.

- [ ] **Step 1: Failing tests.** With `still`: role `img` named `WELCOME.caption` exists; the SVG text contains `posts/hello-world.md`, `title: Hello, world`, `Add hello-world · 3f9a1c`, `your repository`, `your site`; `data-still="true"`. Without `still` and with `matchMedia` stubbed `matches:true`: still is chosen by the hook, `data-still="true"`.
- [ ] **Step 2: Run to fail.**
- [ ] **Step 3: Implement** `WelcomeScene` reproducing the "Welcome scene" in `combined-v1.html`: file card (frontmatter lines typed in), commit chip, packet to the repo, dot on `main`, a "no server" marker that fades in and out in the gap, packet to the site card, page lines drawing, success check. Animate with `motion` elements and an infinite 10 s timeline when `!still`; when `still`, render the final frame (everything visible, "no server" marker hidden, no cursor) with no animation props. Colours via CSS classes in `onboarding-scenes.css` using tokens.
- [ ] **Step 4: Verify** tests PASS, `pnpm typecheck`, `pnpm format:check`.
- [ ] **Step 5: Commit** `Add the animated welcome scene (M7)`.

### Task 3: Beats for sign in, repository and setup

**Files:**
- Create: `ui/app/src/onboarding/scenes/beats/SignInBeat.tsx`, `RepositoryBeat.tsx`, `SetupBeat.tsx`; modify `onboarding-scenes.css`
- Test: `ui/app/test/onboarding/scenes/beats123.test.tsx`

**Interfaces:**
- Consumes: `BEATS` (Task 1), `useSceneMotion`.
- Produces: three components, each `function XBeat(props: { still?: boolean }): JSX.Element`, root `<svg role="img" aria-label={BEATS.<id>.caption} data-beat="<id>" data-still=... viewBox="0 0 300 130">`. Art and timings: frames 1 to 3 of `combined-v1.html` (key flies into the lock and a check pops; a highlight moves to the second repo row, check and `main` chip appear; a scan line sweeps a file tree and a "Hugo found" badge pops).

- [ ] **Step 1: Failing tests** (still): each beat has role `img`, the right name, `data-beat`, `data-still="true"`; SignIn contains the text `system keychain`; Repository contains `my-blog`, `notes`, `docs-site`, `main`; Setup contains `Hugo found`.
- [ ] **Step 2: Run to fail. Step 3: Implement** the three. **Step 4: Verify** (tests, typecheck, format). **Step 5: Commit** `Add the sign in, repository and setup beats (M7)`.

### Task 4: Beats for adding, found and local

**Files:**
- Create: `ui/app/src/onboarding/scenes/beats/AddingBeat.tsx`, `FoundBeat.tsx`, `LocalBeat.tsx`; modify `onboarding-scenes.css`
- Test: `ui/app/test/onboarding/scenes/beats456.test.tsx`

**Interfaces:** same shape as Task 3 for `AddingBeat`, `FoundBeat`, `LocalBeat`. Adding: files flow from a "host" node into a "this computer" node while a ring fills, then a check. Found: three collection chips (`Blog 42`, `Notes 12`, `Pages 5`) pop in order, then a `Start writing` pill pulses once. Local: a "your folder" node with a scan line reading files in place and a check, no host node and no key.

- [ ] **Step 1: Failing tests** (still): role `img`, name `BEATS.<id>.caption`, `data-beat`; Adding contains `this computer`; Found contains `Blog`, `Notes`, `Pages`, `Start writing`; Local contains `your folder` and does not contain `keychain`.
- [ ] **Step 2 to 5:** run to fail, implement, verify (tests, typecheck, format), commit `Add the adding, found and folder beats (M7)`.

### Task 5: Step map

**Files:**
- Create: `ui/app/src/onboarding/scenes/StepMap.tsx`; modify `scenes/index.ts`, `onboarding-scenes.css`
- Test: `ui/app/test/onboarding/scenes/StepMap.test.tsx`

**Interfaces:**
- Consumes: `beatForStep`, `BEATS`, the six beat components.
- Produces: `function StepMap(props: { step: string; variant: "side" | "strip"; still?: boolean }): JSX.Element | null`. Returns `null` when `beatForStep(step)` is null. Renders `<aside className="sc-map" data-variant={variant} data-beat={id}>` with the beat and a visible caption `<p className="sc-caption">{BEATS[id].caption}</p>`; changing `step` cross-fades the beat via `AnimatePresence` (instant when `still`); the aside itself is never remounted by a step change.

- [ ] **Step 1: Failing tests:** `step="welcome"` renders nothing; `step="signin"` shows the signin caption and `data-beat="signin"`; `rerender` with `step="repository"` keeps the same `aside` element (`toBe`) and shows the repository caption; `variant="strip"` sets `data-variant="strip"`.
- [ ] **Step 2 to 5:** run to fail, implement, verify, commit `Add the step map that follows the flow (M7)`.

### Task 6: Wire the flow

**Files:**
- Modify: `ui/app/src/onboarding/AddSiteFlow.tsx` (welcome section and stage markup), `ui/app/src/onboarding/FoundStep.tsx` (no change to its behaviour; only if the found promise is not already carried by the map caption, leave it alone), `ui/app/src/styles/add-site.css` (remove `.as-details` rules and anything only they used), `ui/app/src/styles/onboarding-scenes.css` (stage layout)
- Test: `ui/app/test/onboarding/GuidedFlow.test.tsx`; update `ui/app/test/onboarding/AddSiteFlow.test.tsx` and `ui/app/test/flows/App.test.tsx` only where they asserted removed markup (they match the headline, which stays)

**Interfaces:**
- Consumes: `WelcomeScene`, `StepMap`.
- Produces: no new exports. Behaviour: step `welcome` renders `<WelcomeScene />` above the headline; the `<ul className="as-details">` promise list is removed; the "Works with" badges, actions, Open a folder row and footer stay. For every other step except `adding` while its card is covered by a dialog, render `<StepMap step={step === "local" ? "local" : step} variant={entry === "first-run" ? "side" : "strip"} />` beside (first run, wide windows) or above (sheet and narrow windows) the existing `.as-card`; the map sits outside the `key={step}` card so it persists across steps. `entry === "app"` never renders `WelcomeScene`.

- [ ] **Step 1: Failing tests** (fake bridge, reduced motion by default in jsdom): welcome shows `img` named `WELCOME.caption` and still the h1; the old promise text "Your files stay yours." is gone; after Continue with GitHub and sign-in, the map shows the signin then repository captions, and Back returns to the welcome with the scene and no map; `entry="app"` renders a map with `data-variant="strip"` and no welcome `img`; Open a folder shows `data-beat="local"` and no text `keychain`; finishing the local add shows `data-beat="found"`.
- [ ] **Step 2: Run to fail.** `pnpm exec vitest run ui/app/test/onboarding`.
- [ ] **Step 3: Implement** the markup changes and CSS: first run is a two-column grid (map about 38%, card the rest) above a 900px breakpoint, a single column below; `data-variant="strip"` caps the map height (about 110px) with the caption beside the art.
- [ ] **Step 4: Verify.** `pnpm exec vitest run ui/app/test/onboarding ui/app/test/flows`; `pnpm typecheck`; `pnpm format:check`.
- [ ] **Step 5: Commit** `Wire the welcome scene and step map into add site (M7)`.

### Task 7: Docs, handoff and full verification

**Files:** modify `AGENTS.md` (layout table: add a row for `ui/app/src/onboarding/scenes/`), `docs/README.md` (link the spec and ADR 0071), `docs/foundation.md` only if it describes the welcome page; create `.handoff/149-2026-11-29-guided-onboarding.md` from `.handoff/TEMPLATE.md`.

- [ ] **Step 1:** make the doc edits (the word `pressroom` must not appear).
- [ ] **Step 2: Full run.** `pnpm test`; expect exit 0. Also `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` and `pnpm format:check`.
- [ ] **Step 3:** run the app (`pnpm dev`), look at the welcome scene and every step, and record what was seen (or that it was not run) in the handoff.
- [ ] **Step 4: Commit** `Document guided onboarding (M7)`.

### Task 8: Welcome layout pass (design review of the running app)

Spec: "Revision 1" in `docs/superpowers/specs/2026-11-29-guided-onboarding-design.md`. The scene's animation is approved as is; this task fixes composition, spacing, copy and the "Works with" row.

**Files:**
- Modify: `desktop/frontend/src/desktop.css` (macOS inset), `ui/app/src/styles/add-site.css`, `ui/app/src/styles/onboarding-scenes.css`, `ui/app/src/onboarding/AddSiteFlow.tsx` (welcome section only), `ui/app/src/onboarding/scenes/WelcomeScene.tsx` (viewBox and one label anchor only), `ui/components/src/surface/Badge.tsx` (only if it cannot carry the larger style; then a test in `ui/components/test/` and an entry in `desktop/frontend/src/gallery/Gallery.tsx`)
- Test: `ui/app/test/onboarding/GuidedFlow.test.tsx`, `ui/app/test/onboarding/scenes/WelcomeScene.test.tsx`, existing onboarding and flow tests stay green

**Interfaces:**
- Consumes: `WelcomeScene`, existing `Button`, `RowButton`, `Badge`, `OPEN_FOLDER`, `OPEN_FOLDER_SUB`, `GENERATORS`.
- Produces: no new exports (except an optional `size` prop on `Badge` if needed).

- [ ] **Step 1: Failing tests.** In `GuidedFlow.test.tsx` (welcome, first run): the paragraph "There's no server in between." and the footer text "your sign-in stays in the system keychain" are no longer rendered; one supporting line is present (`getByText(/pick your repository/i)`); the "Works with" label and five generator names (`Hugo`, `Zola`, `Jekyll`, `Astro`, `Eleventy`) are present inside an element with `aria-label="Works with"` (a `role="list"`, items `role="listitem"`); the headline `Write for your site, straight into its repository` and the three action buttons and `Open a folder` remain. In `WelcomeScene.test.tsx`: the root `viewBox` is `10 0 680 250`.
- [ ] **Step 2: Run to fail.** `pnpm exec vitest run ui/app/test/onboarding`.
- [ ] **Step 3: Fix the inset (the cause of the uneven padding).** `desktop/frontend/src/desktop.css` gives `.pr-onboarding` 52px top padding on macOS (12px fullscreen) to clear the traffic lights, and it out-specifies the page's own `padding: 0`, so `.as-page` (`min-height: 100vh`) ends up 52px taller than the window and its centred content hangs off the bottom. Change it: define `--onboarding-inset` on `:root` (`52px` for `[data-platform="mac"]`, `12px` when also `[data-fullscreen]`, `0px` otherwise) and make `.as-page` use `box-sizing: border-box; min-height: 100vh; padding-block: var(--onboarding-inset, 0px);` while `.pr-onboarding:has(> .as-flow)` keeps zero padding on every platform (remove or narrow the mac `padding-top` rule so it applies only when the page has no `.as-flow`). Result: the welcome column is centred with the same space above and below, never scrolled off. Short windows still scroll (use `margin-block: auto` on `.as-card` rather than `justify-content: center` on the stage so tall content keeps its top).
- [ ] **Step 4: Align the scene.** `WelcomeScene.tsx`: set `viewBox="10 0 680 250"`, anchor the "Your host builds it, as always." label to the right edge of the site card (`textAnchor="end"` at x=690) so no text crosses the column edge, and update `.sc-welcome { aspect-ratio: 680 / 250 }`. The art then starts and ends exactly on the column edges, in line with the headline.
- [ ] **Step 5: Cut the text and set the rhythm** in the welcome section of `AddSiteFlow.tsx`: remove the paragraph and the `as-foot` line; add one line under the headline: `Connect your git host, pick your repository, and start writing.` (15px, `--muted`, one line at 680px). Order: scene, headline, supporting line, Works with row, actions, hairline (`Divider`/1px `--hair`), Open a folder row. Spacing from this set only (px): 28 scene to headline, 8 headline to line, 20 line to Works with, 28 Works with to actions, 28 actions to hairline, 12 hairline to Open a folder; no group gap below 20 except headline to line. Headline 28px/1.2 weight 600, left aligned, same left edge as the scene.
- [ ] **Step 6: Make Works with noticeable.** Markup: `<div className="as-works" role="list" aria-label="Works with">` with a muted `Works with` label and five `role="listitem"` chips. Chip style: 28px high, 12px horizontal padding, 13px/500 text in `--text` (not muted), `1px solid var(--line)` border, transparent background, fully rounded; 8px gap; the row stays on one line at 680px and wraps cleanly below. Use `Badge` if it can carry this (add a `size="md"` prop with a test and a gallery entry if not); never restyle a library piece from outside from screen CSS.
- [ ] **Step 7: Verify.** `pnpm exec vitest run ui/app/test/onboarding ui/app/test/flows ui/components/test` PASS; `pnpm typecheck`; `pnpm format:check`. State plainly in the report that nobody looked at it in a running app.
- [ ] **Step 8: Commit** `Rework the welcome layout: even inset, less text, visible Works with (M7)`.
