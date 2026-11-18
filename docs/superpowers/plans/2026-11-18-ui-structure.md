# UI Package Structure Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Reorganise `ui/*` by feature with tests in `test/`, no behaviour change.
**Architecture:** `git mv` per the map below, then fix import paths; split `ui/bridge/src/index.ts` by topic.
**Tech Stack:** TypeScript, React, Vitest, pnpm workspace.
**Spec:** `docs/superpowers/specs/2026-11-18-ui-structure-design.md`

## Global Constraints
- Only file moves and import-path edits (plus new barrel `index.ts` files and the bridge split). No logic, markup or CSS changes.
- `git mv` for every move.
- Public exports of `@pressroom/bridge`, `@pressroom/editor`, `@pressroom/forms` unchanged; `@pressroom/app` drops `createFakeBridge`, `sampleSeed`, `FakeBridge`, `FakeSeed`.
- Gate after every task: `pnpm exec tsc -p tsconfig.ui.json && pnpm test:ui` green with the same test count (184) and, for the last task, `pnpm test` + frontend `vite build`.

## Review Focus
- A test silently dropped by the new vitest `include` (count must stay 184).
- A CSS import in `desktop/frontend/src/App.tsx` left pointing at the old path (vite build fails or styles vanish).
- Circular imports introduced by barrels (e.g. `content/index.ts` ↔ `library/source.ts`).
- Type-only exports lost in the bridge split (`export type` vs value exports like `conflictOf`).
- `fakeBridge` still reachable from production code.

## Map

`ui/app/src` → 
- `shell/`: App.tsx stays at `src/App.tsx`; Sidebar.tsx, Header.tsx, PageHeader.tsx, nav.ts, brand.ts
- `content/`: EntryList, EntryScreen, NewEntry, EntryOps, EntryHistory, ConflictDialog, DeployStatus, BlueskyDialog, media.ts
- `files/`: FileScreen · `drafts/`: Drafts · `sync/`: useBackgroundSync · `styles/`: app.css, tokens.css
- `library/`, `onboarding/`, `settings/`: stay
- tests → `ui/app/test/`: flows/{App,Header,Publish,ContentModel,AtprotoEntry}.test.tsx; content/{EntryList,EntryScreen,EntryOps,Media}.test.tsx; drafts/Drafts.test.tsx; shell/nav.test.ts; sync/useBackgroundSync.test.tsx; library/Library.test.tsx; onboarding/*.test.tsx; settings/*.test.tsx; support/fakeBridge.ts + support/fakeBridge.test.ts

`ui/editor/src` → `editor/MarkdownEditor.tsx`, `preview/{Preview.tsx,render.ts}`, `references/{ReferencePicker.tsx,references.ts}`, `styles/editor.css`; tests → `test/{editor,preview,references}/`.

`ui/forms/src` → `form/{EntryForm.tsx,diff.ts}`, `fields/fields.tsx`, `media/media.tsx`, `styles/forms.css`; tests → `test/form/`.

`ui/bridge/src` → `types/{sites,accounts,schema,content,media,atproto,feed,seo,library}.ts`, `errors.ts` (conflictOf, errorText, unboundMediaOf, isNoLibrary, ConflictKind/Info), `bridge.ts` (Bridge interface), `index.ts` (`export * from` each).

### Task 1: Tooling and test dirs for all packages
- [ ] Vitest `include`: `ui/*/test/**/*.test.{ts,tsx}`; `tsconfig.ui.json` include adds `ui/*/test`.
- [ ] Move editor, forms tests to `test/` and app tests to `test/` per the map; fakeBridge to `test/support/`; drop it from `ui/app/src/index.ts`; fix imports.
- [ ] Gate (184 tests). Commit `Move UI tests into test/ folders`.

### Task 2: Group ui/app/src by feature
- [ ] `git mv` per the map; add `index.ts` barrels re-exporting each folder's components; fix imports in src, test and `desktop/frontend/src/App.tsx` CSS paths.
- [ ] Gate. Commit `Group the app UI by feature`.

### Task 3: Group ui/editor and ui/forms
- [ ] `git mv` per the map; fix `index.tsx`/`index.ts`, tests, desktop CSS paths.
- [ ] Gate. Commit `Group the editor and forms packages`.

### Task 4: Split ui/bridge
- [ ] Split by topic per the map with `import type` between files; `index.ts` = `export *`.
- [ ] Gate + `pnpm test` + `vite build`. Update AGENTS.md §3 layout row for `ui/*` (tests in `test/`, grouped by feature). Commit `Split the bridge types by topic`.

### Task 5: Review and handoff
- [ ] Fresh reviewer (sonnet; mechanical change) over `main...HEAD` with this Review Focus; one fix pass; handoff 015. No merge/push.
