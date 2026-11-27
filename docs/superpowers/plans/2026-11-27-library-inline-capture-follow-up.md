# Library Inline Capture Follow-up Plan

**Goal:** Let users navigate to Library Notes and Scratchpad or capture a note / scratchpad addition from Cmd-K without replacing the current route, while making scratchpad reopening land at the writable document end.

**Architecture:** Extend the palette with a typed inline-panel state and keep-open actions. The app owns a shared capture panel and its resumable draft; an active scratchpad context appends through its `DocumentSaver`, while an unmounted scratchpad uses revision-checked bridge reads and writes. The editor gains an explicit end-focus request that places the cursor at `doc.length`, focuses, and scrolls.

**Tech Stack:** Existing React/TypeScript palette, app shell, `@pressroom/editor` MarkdownEditor, and `@pressroom/bridge` API. No dependencies or backend API changes.

**Spec:** `docs/superpowers/specs/2026-11-27-library-notes-design.md`; follow-up requirements approved by the parent on 2026-11-27.

## Global Constraints

- Keep the active route mounted when opening inline capture.
- Preserve capture text across dismiss/reopen and expose visible Resume and Discard actions; clear only after successful save or explicit discard.
- Serialize scratchpad append with current saves and extraction; unresolved extraction retries must not be bypassed.
- Preserve revision checks for unmounted scratchpad writes.
- Keep the purpose helper outside persisted body text.
- Scratchpad focus runs once per route opening, including empty documents, and returns from Preview to Edit.

## Review Focus

- Capture dismissal and reopen preserve the draft and show a restore action; verify with palette/component test.
- Scratchpad typing/save/extraction races cannot be bypassed by capture append; verify active-handler flow.
- Unmounted append uses the fetched revision and surfaces stale-write rejection; verify with bridge fake.
- Empty and non-empty scratchpad opens place cursor at end and scroll; verify editor focus API tests.
- Palette navigation and capture actions leave the current route mounted; verify app flow tests.

## Tasks

### Task 1: Editor and scratchpad end focus

**Files:** `ui/editor/src/editor/MarkdownEditor.tsx`, editor tests, `ui/app/src/notes/Scratchpad.tsx`, notes tests.

- [x] Add a failing test for a focus request selecting `doc.length`, focusing, and scrolling on empty and populated documents.
- [x] Implement a one-shot end-focus request in MarkdownEditor and trigger it once after each Scratchpad route load; return from Preview to Edit before focusing.
- [x] Add the visible purpose helper outside the body and the terminal blank-line behavior for nonempty content.
- [x] Run focused editor and notes tests.

### Task 2: Typed inline palette panel

**Files:** `ui/palette/src/search/types.ts`, `ui/palette/src/react/PaletteProvider.tsx`, `ui/palette/src/view/Palette.tsx`, palette tests.

- [x] Add typed panel actions/content and keep-open behavior; prove with a failing test that a panel action keeps the palette mounted and a normal action still closes it.
- [x] Implement the smallest panel contract needed by the app capture panel and run palette tests.

### Task 3: App navigation and resumable capture

**Files:** `ui/app/src/shell/PaletteSources.tsx`, app shell context/provider, notes capture components, app tests.

- [x] Add global Notes/Scratchpad navigation, note search, Create note, and Write to Scratchpad palette items.
- [x] Add a shared Markdown capture panel with note title, basic shared formatter actions, Save/Cancel, and visible Resume/Discard for a retained draft.
- [x] Expose the active scratchpad append handler through React context; serialize append through saver flush and reject while extraction outcome is unresolved. Add an unmounted revision-checked bridge fallback.
- [x] Test note save, scratchpad append in mounted/unmounted cases, route preservation, retained draft resume/discard, and extraction serialization.
- [x] Run focused palette/notes/app tests, typecheck, formatting, and build; inspect diff and report exact results.
