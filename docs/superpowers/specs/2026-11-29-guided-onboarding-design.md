# Guided onboarding: design

Status: approved 2026-11-29 (mockups `combined-v1` reviewed and accepted; the user asked to build it). Covers a ground-up redesign of first-run and add-site onboarding in `ui/app/src/onboarding/`.

## Intent

The welcome page today is a headline, three promises in text, and buttons. It tells people what the app is. The user wants it to show how the app works instead, and to keep guiding through every step after it: small animations, SVG scenes, a guided feel from the first screen to the first site opening.

## Goals

- **A welcome scene** that shows the whole model in one loop: you write a Markdown post, it is committed to your own repository, your host builds the page, and there is no server in between.
- **A map pinned beside every step.** The scene shrinks into a small map that plays one beat per step: sign in (key into the system keychain), repository (pick one, the branch follows), setup (a scan recognises the generator), adding (files come down to this computer), found (collections appear one by one, then a single clear action).
- **Micro-motion** on step changes and controls, in the app's existing motion language (short, answers what you did).
- The three promises (files stay yours, drafts sync privately, works offline) are carried by the beats' captions and the Found step, not a text list.
- The Open a folder path keeps the map: a "folder" node replaces the host, and beats 1 and 2 are skipped.
- Reduced motion shows a still final frame of each scene and animates nothing.

## Non-goals

- A try-it sandbox editor (direction C in the mockups). Possible later.
- Changing what the steps do: sign-in, repository choice, setup form, copy job, found screen behave as they do today. No core or API changes.
- A mobile implementation. Mobile is redesigned later; only the beat data (ids, captions, durations) is kept free of DOM so it can be reused.
- Sound, confetti, or any motion unrelated to explaining the model.

## Anti-goals

- Motion that delays or blocks input: every control is usable from the first frame.
- Loops that burn CPU when nobody is looking: scenes pause when the window is hidden or the step is not shown.
- Layout shift when a scene starts, loops or stops.
- A scene that says something the app does not do (for example a server in the path, or a file copied to a service).

## Constraints

- `ui/*` never imports Wails; scenes live in `ui/app/src/onboarding/scenes/`. Screen CSS goes in the feature's file under `ui/app/src/styles/` (add to the `app.css` index), never in `app.css` itself.
- Existing controls come from `ui/components` (`Button`, `RowButton`, `StepFlow`, `StepBars`, ...). Scenes are art, not library components.
- Tests only in `ui/app/test/`, against the fake bridge. jsdom has no real animation; tests assert structure, captions, step wiring and reduced-motion behaviour.
- A new dependency needs a pinned version and an AGPL-compatible licence. `motion` 14.14.0 is MIT.
- Names: the product is `omasiv`; no `pressroom` anywhere.

## Approaches considered

1. **`motion` library driving inline SVG (chosen).** One declarative timeline per scene, springs, path drawing, one reduced-motion switch (`MotionConfig reducedMotion="user"`), state-driven transitions between steps. Adds a dependency (MIT, web only).
2. Hand-authored SVG with CSS keyframes. No dependency, but the app only has Tamagui's CSS driver and sequencing a shared multi-beat timeline that survives step changes is brittle. Rejected.
3. Lottie or Rive. Needs an external authoring tool and binary assets that cannot be produced here. Rejected.

Visual direction chosen by the user: the welcome scene from direction A with real content, carried into the map from direction B (combined v1 mockups).

## Design

### Structure

```
ui/app/src/onboarding/scenes/
  beats.ts          pure data: Beat ids ("signin" | "repository" | "setup" | "adding" | "found" | "local"), captions, durations
  WelcomeScene.tsx  the full-width scene (10 s loop)
  StepMap.tsx       the pinned map: shows the current beat, labels it with its caption
  beats/*.tsx       one small SVG beat component per step
  useSceneMotion.ts reduced-motion + visibility (pause when hidden) helper
  index.ts
ui/app/src/styles/onboarding-scenes.css   layout of the stage, map and scene; imported from app.css
```

### Flow integration (`AddSiteFlow.tsx`)

- `welcome`: `WelcomeScene` above the existing headline and actions; the promise list is removed, the "Works with" badges and Open a folder row stay.
- `signin`, `repository`, `setup`, `adding`, `found`, `local`: a two-column stage on wide windows (map left, the step's form right), stacked on narrow ones (map above). The step's own component is unchanged.
- Entry `"app"` (opened from a site's sidebar or Home) gets the same stage; it skips the welcome scene.
- The map takes the current `step` and `choice` and renders the matching beat; moving between steps cross-fades the beat and keeps shared pieces (the host and computer nodes) mounted so the transition reads as one diagram.
- A caption under the map (also its accessible name) states the promise for that beat.

### Motion rules

- Welcome scene: 10 s loop; typed Markdown with frontmatter, commit chip `Add hello-world · 3f9a1c`, a packet to the repo, a dot on `main`, a "no server" marker that appears in the gap and fades, host build, the page drawing on the site card.
- Beats: 6 s loops, each starts when its step mounts.
- Step changes: the existing `ss-in` style fade and short slide. Easing from the existing tokens.
- Everything stops under `prefers-reduced-motion` (final frame drawn, no loop) and when `document.hidden`.

### Accessibility

- Each scene is `role="img"` with an `aria-label` equal to its caption; the caption is also visible text.
- Focus order is unchanged: the step's heading keeps `as-focus` and autofocus behaviour.

## Decisions

1. `motion` 14.14.0 (MIT), pinned in `ui/app/package.json`; recorded in ADR 0071.
2. SVG art is authored inline as React components; timings and captions are pure data in `beats.ts`.
3. The promise list leaves the welcome page; "drafts sync privately" and "works offline" are carried as the Found step's two supporting lines.
4. Calls made without being asked (the builder may adjust): scene colours use existing tokens (accent for flow and highlight, success for check marks, `--hair` for strokes); pause-when-hidden via the Page Visibility API; no gallery entry because scenes are screen art, not library components.

## Left to the builder

Exact geometry and easing of each beat; the narrow-window breakpoint; fake-bridge test setup for reduced motion; the CSS file's internal organisation; wording of captions within the promises above.

## Revision 1 (2026-11-29, after the user saw the first build)

The user ran the app: the animation is fine; the content is misplaced, the padding is uneven on all sides, there is still too much text, and the "Works with" pills are hard to notice. Findings and decisions:

- **Uneven padding is a bug, not taste.** On macOS `desktop/frontend/src/desktop.css` gives `.pr-onboarding` 52px top padding for the traffic lights and out-specifies the page's own zero padding, so the full-height page is 52px taller than the window and centred content hangs off the bottom. The inset moves into the page as `--onboarding-inset` so top and bottom match.
- **The scene's left edge is 10px inside the column.** Its viewBox is cropped to the art (`10 0 680 250`) so the art and the headline share both edges.
- **Text diet.** Out: the paragraph (repeats the scene) and the footer line (says "no server" a third time). Kept: headline, one supporting line, Works with, actions, Open a folder.
- **Works with gets weight:** a labelled row of five bordered chips at 13px in the main text colour, directly above the actions, not small grey pills.
- Left aligned, one 680px column, the app's existing flat dark language and tokens (no new colours or fonts).
