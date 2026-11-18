# UI package structure (design)

- Date: 2026-11-18 · Milestone: M6 · Branch: `m6/ui-structure`

## Intent
Before the UI redesign, make `ui/*` easy to find your way around: code grouped by feature, tests out of `src/`. User's words: "test files should stay in a dedicated test/ dir & files should be organised into directories".

## Goals
- Each package: `src/` (code only) and `test/` (mirrors `src/`; app-wide tests in `ui/app/test/flows/`).
- `ui/app/src` grouped by feature: `shell/ content/ files/ drafts/ library/ onboarding/ settings/ sync/ styles/`, each with an `index.ts`.
- `ui/editor/src`: `editor/ preview/ references/ styles/`. `ui/forms/src`: `form/ fields/ media/ styles/`.
- `ui/bridge/src`: `index.ts` re-exporting `types/*.ts`, `errors.ts`, `bridge.ts` (the 904-line file split by topic).
- `fakeBridge` moves to `ui/app/test/support/` and leaves the app's public exports.

## Non-goals / anti-goals
- No behaviour, markup or style change; no renames of components or exports (except dropping fakeBridge from `@pressroom/app`).
- No history loss: files move with `git mv`.

## Approaches
- **By feature (picked by the user)**: a feature's screens, dialogs and helpers live together; fits the redesign, which adds features.
- By type (`screens/ components/ hooks/`): rejected, scatters each feature.
- Tests beside code: rejected by the user.

## Constraints
- Vitest `include` and `tsconfig.ui.json` cover `ui/*/test`; desktop's CSS imports follow the moves.
- `pnpm test`, `tsc --noEmit`, `vite build` stay green; tests are not edited except for import paths.
