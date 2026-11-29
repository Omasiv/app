# Site-copy Navigation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development. One bounded Luna medium implementation batch, followed by Sol low review, preserves the user's execution preference. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add Destination → Fields → Media & review navigation and fix the copy dialog's scrolling and hierarchy.

**Architecture:** Preserve `useSiteCopy` as the owner of plans, choices and operation identity. Add local step navigation to `SiteCopyDialog`; compose existing shared Buttons and use `Dialog.actions` for a stable footer. The dialog remains the only scroll owner.

**Tech Stack:** React, TypeScript, existing shared controls/theme, Vitest.

**Spec:** `docs/superpowers/specs/2026-11-29-site-copy-navigation-design.md`

## Global Constraints

- UI only; no Go/API/dependency changes or custom raw controls/listeners.
- Preserve all existing stale/async/receipt/binding/navigation guards and the user's AGENTS.md edit.
- Existing feature branch `m7/site-crosspost` supplies isolation; do not merge or push.

## Review Focus

1. Switching steps retains explicit values and reviewed choices.
2. Media blockers do not trap users on Fields, but prevent Create draft.
3. Destination changes invalidate old review and step eligibility.
4. Settings return and pending-operation recovery remain reachable.
5. Async refresh/create guards still apply regardless of the visible step.

## Task 1: Navigate and polish the existing dialog

**Files:** Modify `ui/app/src/sitecopy/SiteCopyDialog.tsx`, `ui/app/src/styles/sitecopy.css`, and covering tests in `ui/app/test/sitecopy/` and `ui/app/test/flows/SiteCopy.test.tsx`.

**Interfaces:** Keep `SiteCopyDialogProps` and the bridge unchanged. Consume the current hook's plan/choices/review/busy/error/recovery operations. Produce local step state and semantic navigation; no separate persisted operation state.

- [x] Add meaningful navigation tests: Destination starts visible, Next requires current preparation, Back/visited navigation retains edited fields, final media blockers allow reaching review but disable Create, destination changes reset dependent eligibility, settings resume reaches Media & review.
- [x] Run covering tests to reproduce missing navigation, then implement the three panels and guarded step transitions. Focus the active step heading; keep global recovery/errors reachable.
- [x] Move Back/Next/Cancel/Create to `Dialog.actions`. Remove the nested scroll owner/sticky footer. Compact mapping rows with accessible hidden labels and consistent select widths; keep secondary revision detail readable.
- [x] Adapt existing feature tests to navigate explicitly; preserve their behavioral assertions rather than weakening them. Run `pnpm typecheck` and `pnpm exec vitest run ui/app/test/sitecopy ui/app/test/flows/SiteCopy.test.tsx ui/app/test/content/EntryScreen.test.tsx ui/app/test/guards ui/theme/test/tokens.test.ts`.
- [x] Format touched files, run `git diff --check`, then request a scoped Sol low review. Resolve demonstrated findings and rerun covering checks. Parent writes the handoff and reports any visual-QA limitation.

## Verification record

Luna medium implemented one batch. Sol low reviewed and re-reviewed sequential step eligibility, failed-review navigation, and warning placement; no remaining blocker was found. Parent's final typecheck, 10 files/75 focused tests, frontend production build, touched Prettier and diff checks passed. An earlier full UI run passed 229 files/1,662 tests before the final step-eligibility adjustments; covering checks were rerun afterward. Browser/native preview access was unavailable, so visual QA remains outstanding. Changes are uncommitted on `m7/site-crosspost`.
