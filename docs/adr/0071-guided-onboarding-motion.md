# 0071: Guided onboarding with SVG scenes and `motion`

- Status: accepted (2026-11-29)
- Builds on the Tamagui and design-language rules (ADR 0023) and the add-site flow. Design: `docs/superpowers/specs/2026-11-29-guided-onboarding-design.md`.

## Context

The welcome page told people what the app is in text. The goal is to show how it works (write, commit to your own repository, your host builds it, no server in between) and to guide through every step after it. The app's styling stack has only Tamagui's CSS animation driver; a shared timeline that carries across steps is brittle in plain CSS.

## Decision

- Onboarding scenes are inline SVG React components in `ui/app/src/onboarding/scenes/`, animated with the `motion` package (MIT, pinned at 14.14.0 in `ui/app/package.json`).
- One welcome scene plus a pinned map that plays one beat per step. Beat ids, captions and durations are pure data (`beats.ts`), free of DOM, so a future mobile renderer can reuse them. The art itself is web only.
- Reduced motion shows a still final frame; scenes pause when the window is hidden.
- No core or API change. The steps keep their current behavior.

## Consequences

- One runtime dependency in the app bundle. It is not imported by `ui/components` or `ui/theme`.
- Mobile needs its own renderer later (Motion is web only); the data module and the captions carry over.
- Tests assert structure, captions, step wiring and reduced-motion output, not animation frames.
