# Editor banners and publish review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Show the entry editor's states as inline banners (conflict, offline, updated elsewhere, read-only) and put a review dialog with a diff between "Publish" and the publish itself.

**Architecture:** Two small core additions (a read-only reason; a per-draft change report) feed two UI pieces in `ui/app/src/content/`: `EntryBanners` (one component deciding which banners show, built on `Notice` from `ui/components`) and `PublishReview` (a `Dialog` with field and line diffs, then deploy steps). Existing flows (ConflictDialog, DeployStatus, publish) are reused, not rewritten.

**Tech Stack:** Go (`core/api`), React + Tamagui (`ui/components`), vitest against the fake bridge, Wails bindings.

**Spec:** Claude Design canvas "Pressroom app UI" (claude.ai/artifact/7r84ZZSNwWFeeb7xJXgXF7), boards `Main.dc.html` (S3, tweak `banner`) and `Publish.dc.html` (G3, tweak `stage`); local copies in the session scratchpad. Brief: `docs/design/ui-brief.md`. ADR 0013 (publish), 0023 (UI system).

## Global Constraints

- AGENTS.md hard rules apply: core stays cgo/OS-free; API change = edit `core/api`, run `pnpm bindings`, update `ui/bridge` and `desktop/frontend/src/bridge/wails.ts` in the same change (rule 8).
- No new dependencies (rule 9): the line diff is written in-repo.
- `ui/*`: no Wails imports, no default exports, tests only in `test/` mirroring `src/`, tokens only for colour and size, strict TS.
- Banner and button copy are fixed in the Tasks below; the codename must not appear in user-facing strings.
- Accessible: banners keep `Notice` roles (`alert` for error, `status` otherwise); the dialog uses `ui/components` `Dialog`; every action is a real `<button>`.
- Do not claim a feature the core lacks. There is no offline write queue and no commit-message option, so the design's "View queue · 3", "Queued" rows and "Message" field are **out of scope** (see Not in this plan).

## Review Focus

- Entry opened while offline: banner shows, Save and Publish give a clear error, nothing is lost from the form.
- Overwriting a newer draft from another device: always asked first; never silently mixes the two versions.
- Draft whose published file changed (`behind`) AND the user then edits: the conflict banner stays; Publish is still reachable only through the review, which repeats the warning.
- Draft with no body changes, only fields (or only media): review shows an empty body section as "No body changes", not a blank card.
- Large body (thousands of lines): the diff finishes quickly and never freezes the window.
- CRLF files and a trailing-newline-only change: no false "all lines changed" diff.
- Publish fails inside the review (stale, path conflict, network): the dialog stays open with the error; path conflict hands over to the existing ConflictDialog.
- A deletion draft (`entry.pending === "delete"`) reviewed: shows "Deleted", no field diff against nothing.

---

### Task 1: Core: read-only reason and draft change report

**Files:**
- Modify: `core/api/content.go` (`Entry`), `core/api/content_publish.go` (where `ReadOnly` is set, ~line 317)
- Create: `core/api/content_changes.go`, `core/api/content_changes_test.go`
- Modify: `docs/` none; regenerate `desktop/frontend/bindings/`

**Interfaces:**
- Produces (Go, `core/api`):
  - `Entry.ReadOnlyReason string` (`json:"readOnlyReason,omitempty"`): `"JSON front matter"` or `"MDX file"` today; empty when not read-only.
  - `type FileChange struct { Path string; Kind string /* "added"|"changed"|"deleted" */; Size int64; LFS bool }`
  - `type DraftChanges struct { Behind bool; Files []FileChange }` (json camelCase)
  - `func (s *Service) GetDraftChanges(ctx context.Context, siteID string, d DraftRef) (DraftChanges, error)`: `Files` come from the draft's `Touched` paths compared with the publish branch (kind by existence on each side; `Size` from the draft's blob; `LFS` when the path is an LFS pointer, reusing `core/media`'s check); `Behind` is true when the publish branch changed any touched path since the draft's `Base` (the same test `Publish` uses to raise a path conflict, factored into a shared helper, no network).

- [ ] **Step 1: Failing tests** in `content_changes_test.go` (use `core/internal/testgit` like `content_publish_test.go`): `TestGetDraftChangesLists` (edit a post + add an image → `Files` has one `changed` .md and one `added` image with size > 0), `TestGetDraftChangesBehind` (publish a different change to the same file from a second clone, `Sync`, → `Behind == true`; untouched file → `false`), `TestGetDraftChangesDeleted`, and `TestEntryReadOnlyReason` (JSON front matter entry → `"JSON front matter"`; `.mdx` → `"MDX file"`; normal → `""`).
- [ ] **Step 2:** `go test ./core/api -run 'DraftChanges|ReadOnlyReason'` → FAIL (undefined).
- [ ] **Step 3:** Implement per Interfaces; factor the path-conflict test out of `Publish` into an unexported helper both use.
- [ ] **Step 4:** `go test ./core/...` → PASS; `go vet ./core/...`; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` → ok.
- [ ] **Step 5:** `pnpm bindings`; add `getDraftChanges(siteId, draft)` and the new types to `ui/bridge/src` (`bridge.ts`, `types/`), `desktop/frontend/src/bridge/wails.ts`, and the fake bridge `ui/app/test/support/fakeBridge.ts` (with a `fakeBridge.test.ts` case). `pnpm test` → exit 0.
- [ ] **Step 6: Commit** "Report a draft's changes and why an entry is read-only (M6)".

### Task 2: `Notice` gets actions

**Files:** Modify `ui/components/src/status/Notice.tsx`; Test `ui/components/test/status/Notice.test.tsx`

**Interfaces:** Produces `NoticeProps.actions?: ReactNode`, rendered in a row at the end of the notice (wraps below the text on narrow widths).

- [ ] **Step 1:** Add tests: `renders actions after the message` (a button is found inside the notice and is clickable) and `kind error still has role alert with actions`.
- [ ] **Step 2:** Run `pnpm --filter @pressroom/components test` → FAIL. **Step 3:** implement. **Step 4:** PASS.
- [ ] **Step 5:** Add an "actions" sample to the gallery's Notice section. Commit "Let a notice carry actions (M6)".

### Task 3: `EntryBanners` and offline detection

**Files:**
- Create: `ui/app/src/content/EntryBanners.tsx`, `ui/app/src/sync/useOnline.ts` (export from `sync/index.ts`)
- Modify: `ui/app/src/content/EntryScreen.tsx` (replace the `pr-warning`/`pr-error` blocks for these four states; ~lines 440-520, 590)
- Test: `ui/app/test/content/EntryBanners.test.tsx`, `ui/app/test/sync/useOnline.test.tsx`

**Interfaces:**
- Produces: `useOnline(): boolean` (initial `navigator.onLine`, follows window `online`/`offline` events).
- Produces: `EntryBanners(props: { entry: Entry; behind: boolean; offline: boolean; changedElsewhere: boolean; saveError?: { conflict: boolean; text: string }; onCompare(): void; onKeepMine(): void; onStartAgain(): void; onKeepEditing(): void; onLoadNewer(): void; onViewSource(): void }): JSX.Element | null`. Order top to bottom: conflict, offline, updated elsewhere, read-only. Fixed copy:
  - conflict (`warn`): title "This post changed on the published site since your draft began." body "Choose which version to keep before publishing." actions Compare · Start again from published · Keep mine (post → entry noun from the collection label singular, else "entry").
  - offline (`info`): "You're offline." body "Saving and publishing need a connection. What you've typed stays here until you're back."
  - updated elsewhere (`info`): "Updated from another device." body "A newer version of this draft was saved elsewhere." actions Keep editing this one · Load newer draft.
  - read-only (`info`): "Read-only." body `entry.readOnlyReason` as "This file can be read here but not edited ({reason})." actions "View source" only if `onViewSource` is provided.
- Consumes: `Entry.readOnlyReason`, `bridge.getDraftChanges(...).behind` (EntryScreen fetches it after `load()` for `source === "draft"` and again after each sync generation).

- [ ] **Step 1: Failing tests.** `EntryBanners`: one test per banner (text, roles, each action calls its prop), `shows nothing when all clear`, `read-only without a reason still renders`, `conflict and offline together render both, conflict first`. `useOnline`: toggles on `offline`/`online` window events. `rebaseOntoNewer` (fake bridge): fields the user kept differing from the newer draft are sent, fields equal to it are not, a field the user cleared that the newer draft has is deleted, and the returned base is the newer draft's. `EntryScreen`: after "Keep editing this one" and confirm, Save succeeds with the newer base and the saved draft equals the user's version; Cancel leaves the banner and the old base. `EntryScreen` (extend `test/content/EntryScreen.test.tsx`): draft with `behind: true` shows the conflict banner and "Compare" opens the existing ConflictDialog; fake bridge `getDraftChanges` rejecting must not break the screen (banner just absent).
- [ ] **Step 2:** `pnpm test:ui` → FAIL.
- [ ] **Step 3:** Implement. "Start again from published" calls the existing `restartDraft` flow via `ConflictDialog`'s logic: extract its `act("restarted")` into a small `resolveDraft(bridge, siteId, draft, kind)` helper in `content/` so banner and dialog share it; "Keep mine" only dismisses the banner for this session and keeps Publish to the review (which repeats the warning). "Load newer draft" calls the existing `reload()` (the unsaved text stays in the "Your unsaved text" panel). "Keep editing this one" is a deliberate overwrite, no merge (ADR 0002): it asks first in an `alertdialog` ("Your version will replace the newer draft saved on another device the next time you save. Replace it?" with Cancel and "Keep mine"); on confirm it fetches the newer draft with `getEntry`, sets the write base to that entry's `base`, and recomputes what to send with `formDiff(newer.fields, values)` plus the body when it differs from `newer.body`, so the next save makes the draft equal to what the user sees. The banner then goes away. Extract this as `rebaseOntoNewer(bridge, siteId, ref, values, body): Promise<{ base: string }>` in `content/` so it is testable alone.
- [ ] **Step 4:** `pnpm test:ui` → PASS; `cd desktop/frontend && pnpm exec tsc --noEmit`.
- [ ] **Step 5: Commit** "Show editor states as banners (M6)".

### Task 4: Line and field diff (pure)

**Files:** Create `ui/app/src/content/review/lines.ts`, `ui/app/src/content/review/fields.ts`, `ui/app/src/content/review/index.ts`; Test `ui/app/test/content/review/lines.test.ts`, `fields.test.ts`

**Interfaces:**
- Produces: `diffLines(before: string, after: string): Array<{ kind: "same" | "add" | "del"; text: string }>`: line diff (LCS, trimmed to the changed region plus 2 lines of context via `withContext(ops, 2)`, falls back to "whole body replaced" when both sides exceed 5,000 lines), line endings normalised (`\r\n` equals `\n`).
- Produces: `diffFields(before: Record<string, unknown>, after: Record<string, unknown>, keys: string[]): Array<{ key: string; before: string; after: string }>` using `sameValue` from `@pressroom/forms`; values shown as `—` when absent, arrays joined by ", ", other objects as compact JSON; order follows `keys`.

- [ ] **Step 1: Failing tests:** `diffLines` identical → all `same`/empty change set; one line replaced → one `del` then one `add`; CRLF vs LF identical → no changes; trailing newline only → no changes; 20,000-line input finishes under 500 ms (use `performance.now`); `diffFields` tag array change shown as "writing, markdown" → "writing, markdown, git, tools"; absent → "—"; key order follows `keys`; unchanged fields omitted.
- [ ] **Step 2:** FAIL. **Step 3:** implement. **Step 4:** PASS. **Step 5:** Commit "Add line and field diffs for publish review (M6)".

### Task 5: `PublishReview` dialog

**Files:** Create `ui/app/src/content/PublishReview.tsx`; Modify `ui/app/src/content/DeployStatus.tsx` (extract `useDeployStatus(bridge, siteId, rev, interval)` returning `{ status, error }`, keep the component on top of it); Test `ui/app/test/content/PublishReview.test.tsx`

**Interfaces:**
- Consumes: `bridge.getPublished`, `bridge.getEntry`, `bridge.getDraftChanges`, Task 4 diffs, `Dialog`/`Button`/`Notice`/`Badge` from `@pressroom/components`.
- Produces: `PublishReview(props: { bridge: Bridge; siteId: string; draft: DraftRef; siteName: string; atproto?: { show: boolean; checked: boolean; onChange(v: boolean): void }; onClose(): void; onPublished(r: PublishResult): void; onConflict(): void })`.
- Layout (from `Publish.dc.html`): title "Publish {n} change(s) to {siteName}", subtitle "Merges into {branch} on {repo}. Your host deploys from there." (use `RemoteInfo` for the repo; omit the repo part if unknown); a card per changed entry (kind badge Changed/Added/Deleted, title, path, "+N words · M fields"), expandable, containing a Fields diff and a Body diff ("No body changes" when none); a card per other file from `GetDraftChanges.Files` (name, path, size, "Git LFS" when `lfs`); warnings `Notice kind="warn"` titled "{n} thing(s) to check." listing `entry.warnings` only; footer Cancel and Publish (shortcut `⌘↵`, registered with `useCommands` while open, `allowInInputs`). After confirming, the footer becomes steps: "Pushed to {branch}" → "Deploying" (from `useDeployStatus`; skipped when the host reports nothing after the poll gives up) → "Live", with "You can close this; the status pill keeps track." and a Close button.

- [ ] **Step 1: Failing tests** (fake bridge): `lists the changed entry with a field diff and a body diff`; `shows "No body changes" when only fields changed`; `lists media files from the change report with size and LFS`; `deleted draft shows Deleted and no field diff`; `Publish calls bridge.publish once with the atproto opt-in only when shown and checked`; `Cmd+Enter publishes`; `a failed publish keeps the dialog open with the error`; `a path conflict calls onConflict and closes`; `after publishing shows Pushed, then Deploying, then Live as deployStatus changes` (fake timers, small `interval`); `Escape closes before publishing, is ignored while publishing`.
- [ ] **Step 2:** FAIL. **Step 3:** implement; fetch with `Promise.all`, show a spinner while loading. **Step 4:** `pnpm test:ui` PASS.
- [ ] **Step 5:** Add a gallery section ("Publish review", both stages, with sample data). Commit "Add the publish review dialog (M6)".

### Task 6: Wire the review into the editor and drafts

**Files:** Modify `ui/app/src/content/EntryScreen.tsx` (`publish`, ~lines 343-375, and the Publish button), `ui/app/src/drafts/Drafts.tsx` (its Publish button, line ~95); Tests extend `test/content/EntryScreen.test.tsx`, `test/drafts/Drafts.test.tsx`, `test/flows/Publish.test.tsx`

**Interfaces:** Consumes `PublishReview`. The Publish button now opens the review; `onPublished` runs the existing after-publish code (status text, atproto outcome text, `onChanged`, deploy status). `onConflict` opens `ConflictDialog` as before. "Publish the deletion" and "Save & publish" (direct) are unchanged.

- [ ] **Step 1:** Update the existing publish tests to open the review first and confirm; add `Publish on the Drafts screen opens the review`. Run `pnpm test:ui` → FAIL where they publish directly.
- [ ] **Step 2:** Implement; the existing atproto checkbox moves into the review's `atproto` prop (shown under the same condition as today). **Step 3:** `pnpm test` → exit 0; `cd desktop/frontend && pnpm exec tsc --noEmit && pnpm exec vite build` → ok.
- [ ] **Step 4:** Run `pnpm dev` and check by hand: a clean draft, a draft with an image, a conflict (publish from a second clone first), offline (turn Wi-Fi off), a JSON-front-matter entry. Report what was seen.
- [ ] **Step 5:** Write ADR 0026 (banners and review: what is shown, what was left out and why), update the "Current focus" line in `AGENTS.md` only if asked, write the next handoff. Commit "Publish through a review (M6)".

## Not in this plan (needs core work or other screens first)

- Offline write queue ("View queue · 3", "Queued 21:52", Retry): needs a queue in core.
- Commit message field: `PublishOptions` has none; add it with the queue work or when asked.
- "Post to Bluesky after deploy" toggle: Bluesky posting stays the existing post-publish dialog.
- Link and heading checks and description-length warnings ("2 things to check" in the design): they come with Health (S7); the review shows only `entry.warnings` until then.
- Restyling the editor page itself (rail, pill toolbar): the UI sprint.

## Decisions made (2026-11-18)

- "Keep editing this one" is a confirmed overwrite of the newer draft, not a dismissal (Task 3).
- The Drafts screen's Publish opens the review too (Task 6).

## Self-review

- Spec coverage: four banners (T3), diff with fields/body/media/data files (T4, T5, T1), warnings (T5, limited), deploy steps (T5), shortcut (T5), light/dark via tokens (T2, T5). Gaps are listed above on purpose.
- Types: `DraftChanges.behind`, `FileChange`, `Entry.readOnlyReason`, `getDraftChanges`, `diffLines`, `diffFields`, `useDeployStatus` are used under one spelling in every task.
- Length: about 120 lines of tasks for about 12 files; no code bodies except signatures.
