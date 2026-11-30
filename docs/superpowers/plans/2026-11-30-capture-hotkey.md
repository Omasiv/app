# Capture Hotkey Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A user-registered, system-wide shortcut opens a small capture window that appends a thought to the end of the Library Scratchpad, works with the main window closed, and floats over full-screen apps on macOS.

**Architecture:** The shortcut and the window live in `desktop/capture/` (Wails `GlobalShortcut` and a second `WebviewWindow` on `/capture`). The window renders the existing `CapturePanel` in scratchpad mode through the existing bridge; saves go through `saveScratchpad` with the current revision. Core (`core/`) is not changed. The desktop page service follows the `updates.Page` pattern.

**Tech Stack:** Go (desktop module, Wails v3.1.0), React + TypeScript (`ui/app`, `ui/bridge`, `desktop/frontend`), vitest with the fake bridge.

**Spec:** [docs/superpowers/specs/2026-11-30-capture-hotkey-design.md](../specs/2026-11-30-capture-hotkey-design.md)

## Global Constraints

- No default shortcut. Until the user records one, nothing is registered.
- `core/` is not changed: no cgo, no OS code, no new `core/api` methods.
- No new dependencies. Wails `application.GlobalShortcut` and the macOS window options already in v3.1.0.
- macOS is the tested platform. Windows and Linux must still compile.
- Window level floating; collection behaviour can join all spaces | full-screen auxiliary.
- Capture saves append to the end of the Scratchpad with a blank line between entries (the existing `appendMarkdown` rule). Save key is ⌘Return; Esc hides and keeps the draft.
- The shortcut is stored in the config dir as `capture-shortcut`, one line, the same way `update-automatic` is stored.
- Commits are small, imperative, and reference M7.

## Review Focus

1. A shortcut another app already holds: `Register` fails, the previous shortcut stays, and Settings shows "Already used by another app".
2. A stored `capture-shortcut` that is empty, unparseable or unsupported: treated as unset, reported in Settings, app still starts.
3. ⌘Return with only whitespace in the window: nothing is written, the window stays open with a message.
4. Capture while the Library is not set up: the setup gate shows, nothing is written, nothing crashes.
5. The shortcut pressed while the window is already visible, or repeatedly: the window is focused, no second window is created, and a draft is not lost.

Each line's test sits in the task that owns the code.

---

### Task 1: Persisted shortcut

**Files:**
- Create: `desktop/capture/shortcut.go`
- Test: `desktop/capture/shortcut_test.go`

**Interfaces:**
- Produces: `const shortcutFileName = "capture-shortcut"`; `func loadShortcut(dir string) (accel string, err error)` returning `("", nil)` when unset; `func saveShortcut(dir, accel string) error` (creates the dir, mode 0o600, writes `accel + "\n"`); `func validShortcut(accel string) error` (non-empty, at least one modifier, one key; key must be one `application.GlobalShortcut` accepts; check the key list by calling `application.GlobalShortcut`'s own validation if exported, otherwise a small allow-list of letters, digits, F-keys and `Space`).

- [ ] **Step 1: Write the failing tests**

```go
func TestLoadShortcutUnsetIsEmpty(t *testing.T) // missing file -> "", nil
func TestShortcutRoundTrip(t *testing.T)        // save "Cmd+Shift+N", load it back
func TestLoadShortcutInvalidIsReported(t *testing.T) // file contains "garbage" -> loadShortcut returns error (Review Focus 2)
func TestValidShortcut(t *testing.T) // table: "" invalid; "N" invalid (no modifier); "Cmd+" invalid; "Cmd+N" valid; "Cmd+Shift+F5" valid
```

- [ ] **Step 2: Run them and see them fail**

Run: `cd desktop && go test ./capture/ -run 'Shortcut' -v`
Expected: FAIL, package or functions undefined.

- [ ] **Step 3: Implement `shortcut.go`** with the interfaces above. Errors wrap with `%w`.

- [ ] **Step 4: Run them and see them pass**

Run: `cd desktop && go test ./capture/ -run 'Shortcut' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add desktop/capture/shortcut.go desktop/capture/shortcut_test.go
git commit -m "Persist the capture shortcut (M7)"
```

---

### Task 2: Register and change the shortcut

**Files:**
- Create: `desktop/capture/hotkey.go`
- Test: `desktop/capture/hotkey_test.go`

**Interfaces:**
- Consumes: `loadShortcut`, `saveShortcut`, `validShortcut` (Task 1).
- Produces: `type Shortcuts interface { Register(accel string, fn func()) error; Unregister(accel string) error }` (satisfied by `*application.GlobalShortcutManager`); `type Hotkey struct` with `func NewHotkey(s Shortcuts, dir string, show func()) *Hotkey`; `func (h *Hotkey) Start() error` (loads the stored key, registers it if set; an unparseable stored key is logged and treated as unset, returns nil); `func (h *Hotkey) Current() string`; `func (h *Hotkey) Set(accel string) error` (validates, unregisters the old key, registers the new one, saves it; if registration fails, re-registers the old key and returns the error); `func (h *Hotkey) Clear() error` (unregisters and removes the stored key).

- [ ] **Step 1: Write the failing tests** with a fake `Shortcuts` that records calls and can refuse a given accelerator:

```go
func TestStartRegistersStoredKey(t *testing.T)            // stored "Cmd+Shift+N" -> Register called once
func TestStartWithNoStoredKeyRegistersNothing(t *testing.T)
func TestSetTakenKeyKeepsPrevious(t *testing.T)          // fake refuses "Cmd+Shift+X"; Set returns error; Current() still old key; old key still registered (Review Focus 1)
func TestSetReplacesOldKey(t *testing.T)                 // Unregister old, Register new, file saved
func TestPressingCallsShow(t *testing.T)                 // invoke the registered fn -> show called
```

- [ ] **Step 2: Run and see them fail**

Run: `cd desktop && go test ./capture/ -run 'Start|Set|Pressing' -v`
Expected: FAIL, undefined.

- [ ] **Step 3: Implement `hotkey.go`.** `Set` order: validate, unregister old (ignore not-registered error), register new; on failure re-register old, return an error that says the key is unavailable.

- [ ] **Step 4: Run and see them pass**

Run: `cd desktop && go test ./capture/ -v`
Expected: PASS for Tasks 1 and 2.

- [ ] **Step 5: Commit**

```bash
git add desktop/capture/hotkey.go desktop/capture/hotkey_test.go
git commit -m "Register and change the capture shortcut (M7)"
```

---

### Task 3: The capture window

**Files:**
- Create: `desktop/capture/window.go`
- Test: `desktop/capture/window_test.go`

**Interfaces:**
- Produces: `type WindowHandle interface { Show(); Focus(); Hide(); IsVisible() bool }`; `type Opener func(opts application.WebviewWindowOptions) WindowHandle` (adapter over `app.Window.NewWithOptions`); `type Window struct`; `func NewWindow(open Opener) *Window`; `func (w *Window) Show()` (create once, then Show+Focus when hidden or Focus when visible); `func (w *Window) Hide()`; `func WindowOptions() application.WebviewWindowOptions` returning: Title "Capture", Width 420, Height 300, MinWidth 320, MinHeight 220, URL "/capture", Mac.WindowLevel `application.MacWindowLevelFloating`, Mac.CollectionBehavior `application.MacWindowCollectionBehaviorCanJoinAllSpaces | application.MacWindowCollectionBehaviorFullScreenAuxiliary`, Mac.TitleBar `application.MacTitleBarHiddenInset`, Mac.Backdrop `application.MacBackdropTranslucent`, AlwaysOnTop true.

- [ ] **Step 1: Write the failing tests**

```go
func TestShowCreatesWindowOnce(t *testing.T)        // two Show calls -> opener called once (Review Focus 5)
func TestShowWhileVisibleFocusesWithoutNewWindow(t *testing.T) // fake IsVisible true -> Focus called, no new window
func TestHideKeepsWindow(t *testing.T)              // Hide -> window hidden, not closed; next Show reuses it
func TestWindowOptionsFullScreen(t *testing.T)      // WindowOptions().Mac.WindowLevel == floating; CollectionBehavior has both bits; URL == "/capture"
```

- [ ] **Step 2: Run and see them fail**

Run: `cd desktop && go test ./capture/ -run 'Window|Show|Hide' -v`
Expected: FAIL, undefined.

- [ ] **Step 3: Implement `window.go`.** Guard with a mutex; `Show` on first call calls `open(WindowOptions())`.

- [ ] **Step 4: Run and see them pass**

Run: `cd desktop && go test ./capture/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add desktop/capture/window.go desktop/capture/window_test.go
git commit -m "Add the capture window (M7)"
```

---

### Task 4: Page service and wiring in main

**Files:**
- Create: `desktop/capture/page.go`
- Test: `desktop/capture/page_test.go`
- Modify: `desktop/main.go` (register the service; create `Hotkey` with `app.GlobalShortcut`, `Window` with an `app.Window.NewWithOptions` adapter; call `Start` after `app.Run` setup; handle `Start` error by logging)

**Interfaces:**
- Consumes: `Hotkey`, `Window` (Tasks 2 and 3).
- Produces: `type Page struct`; `func NewPage(h *Hotkey, w *Window, saved func(), dirty func(bool)) *Page`; methods (exported, so Wails binds them): `Shortcut() string`, `SetShortcut(accel string) error`, `ClearShortcut() error`, `Hide()`, `Saved()` (calls the `saved` callback, which main.go wires to `app.Event.Emit("scratchpad-changed")`), `SetDirty(dirty bool)` (calls the `dirty` callback, which main.go wires to the existing `unsaved` atomic, so Quit asks).

- [ ] **Step 1: Write the failing tests**

```go
func TestPageSetShortcutReportsTaken(t *testing.T)  // delegates to Hotkey.Set; error surfaces
func TestPageSavedCallsCallback(t *testing.T)
func TestPageSetDirtyCallsCallback(t *testing.T)
func TestPageHideHidesWindow(t *testing.T)
```

- [ ] **Step 2: Run and see them fail**

Run: `cd desktop && go test ./capture/ -run 'Page' -v`
Expected: FAIL, undefined.

- [ ] **Step 3: Implement `page.go`** and the `main.go` wiring. Keep the page's exported method set to exactly the list above; no Start/Stop.

- [ ] **Step 4: Run tests, vet, and regenerate bindings**

Run: `cd desktop && go test ./capture/ -v && go vet ./capture/ && cd .. && pnpm bindings`
Expected: tests PASS; `desktop/frontend/bindings/github.com/omasiv/app/desktop/capture/` appears with `Page`. Check `git status` shows no unrelated binding changes; if `models.ts` changes for unrelated core reasons, revert that file only (see handoff 151 note).

- [ ] **Step 5: Commit**

```bash
git add desktop/capture desktop/main.go desktop/frontend/bindings
git commit -m "Wire the capture page and hotkey into the app (M7)"
```

---

### Task 5: Bridge types and implementations

**Files:**
- Create: `ui/bridge/src/types/capture.ts`
- Modify: `ui/bridge/src/bridge.ts` (add optional `capture?: CaptureBridge`), `ui/bridge/src/index.ts` (export the new types file)
- Modify: `desktop/frontend/src/bridge/wails.ts` (implement `capture` from the bound `CapturePage`, and `onScratchpadChanged` via `Events.On("scratchpad-changed", ...)`)
- Modify: `ui/app/test/support/fakeBridge.ts` (an in-memory `capture` implementation)
- Test: `ui/app/test/support/fakeBridge.test.ts` (add a case)

**Interfaces:**
- Produces: `interface CaptureBridge { shortcut(): Promise<string>; setShortcut(accel: string): Promise<void>; clearShortcut(): Promise<void>; hide(): Promise<void>; saved(): Promise<void>; setDirty(dirty: boolean): Promise<void>; onScratchpadChanged(fn: () => void): () => void }`.

- [ ] **Step 1: Write the failing fake-bridge test**: `setShortcut("Cmd+Shift+N")` then `shortcut()` returns it; `setShortcut` with a value the fake marks as taken (`"Cmd+Shift+X"`) rejects and `shortcut()` is unchanged; `onScratchpadChanged` callback runs after `saved()`.

- [ ] **Step 2: Run and see it fail**

Run: `cd ui/app && pnpm exec vitest run test/support/fakeBridge.test.ts`
Expected: FAIL.

- [ ] **Step 3: Add the types, the optional field, the Wails implementation and the fake.** The Wails `shortcut`/`setShortcut` etc. call `CapturePage.Shortcut()` and so on.

- [ ] **Step 4: Run the test, typecheck**

Run: `cd ui/app && pnpm exec vitest run test/support/fakeBridge.test.ts && cd ../.. && pnpm typecheck`
Expected: PASS; typecheck clean.

- [ ] **Step 5: Commit**

```bash
git add ui/bridge ui/app/test/support desktop/frontend/src/bridge/wails.ts
git commit -m "Add the capture bridge to the UI and the desktop shell (M7)"
```

---

### Task 6: Capture window page

**Files:**
- Create: `ui/app/src/capture/CaptureWindow.tsx`, `ui/app/src/capture/index.ts`
- Test: `ui/app/test/capture/CaptureWindow.test.tsx`

**Interfaces:**
- Consumes: `CapturePanel` and `LibraryCaptureGate` (`ui/app/src/notes/CapturePanel.tsx`), `ScratchpadCaptureProvider` and `useScratchpadCapture` (`ui/app/src/notes/scratchpadCapture.tsx`), `Bridge.capture` (Task 5).
- Produces: `export function CaptureWindow({ bridge }: { bridge: Bridge })`. Behaviour: wraps the panel in `LibraryCaptureGate` and `ScratchpadCaptureProvider`; ⌘Return saves via `append` then calls `bridge.capture.saved()` and `bridge.capture.hide()`; Esc calls `hide()` and keeps the draft in component state; an empty (whitespace-only) body shows "Write something before adding it to the Scratchpad." and writes nothing; `setDirty(true)` while the draft is non-empty, `setDirty(false)` after a save.

- [ ] **Step 1: Write the failing tests** (fake bridge):

```tsx
it("appends the thought on ⌘Return and hides the window")
it("keeps the draft when Esc hides the window")               // then reopening shows the text (Review Focus 5 related)
it("refuses an empty thought and writes nothing")             // Review Focus 3
it("shows the Library setup when the Library is not set up")  // Review Focus 4
it("reports dirty while the draft is non-empty")
```

- [ ] **Step 2: Run and see them fail**

Run: `cd ui/app && pnpm exec vitest run test/capture`
Expected: FAIL, module not found.

- [ ] **Step 3: Implement `CaptureWindow.tsx`** using the existing components only (`CapturePanel`, `Notice`, `Button` from `@omasiv/components`). No new styling beyond what `CapturePanel` already uses. Add `pr-capture-window` class in an existing capture stylesheet (`ui/app/src/styles/notes.css`), not in `app.css`.

- [ ] **Step 4: Run the tests**

Run: `cd ui/app && pnpm exec vitest run test/capture`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add ui/app/src/capture ui/app/test/capture ui/app/src/styles/notes.css
git commit -m "Add the capture window page (M7)"
```

---

### Task 7: Route the capture window in the desktop frontend

**Files:**
- Modify: `desktop/frontend/src/App.tsx`

**Interfaces:**
- Consumes: `CaptureWindow` (Task 6), `wailsBridge` (Task 5).
- Produces: `App` renders `<CaptureWindow bridge={wailsBridge} />` when `window.location.pathname === "/capture"`, and the existing `Omasiv` otherwise.

- [ ] **Step 1: Write the change** (a one-branch conditional; no test file, the desktop frontend has no vitest suite). Export `CaptureWindow` from `ui/app/src/index.ts` (or wherever `App` is exported) so the desktop can import it.

- [ ] **Step 2: Verify it builds and type-checks**

Run: `cd desktop/frontend && pnpm exec tsc --noEmit && pnpm exec vite build`
Expected: no errors; build succeeds.

- [ ] **Step 3: Commit**

```bash
git add desktop/frontend/src/App.tsx ui/app/src/index.ts
git commit -m "Route /capture to the capture window (M7)"
```

---

### Task 8: Main window Scratchpad refresh

**Files:**
- Modify: the Scratchpad view, `ui/app/src/notes/Scratchpad.tsx`
- Test: `ui/app/test/notes/Scratchpad.refresh.test.tsx`

**Interfaces:**
- Consumes: `bridge.capture.onScratchpadChanged` (Task 5).
- Produces: when `onScratchpadChanged` fires and the view has no unsaved edits, it reloads the scratchpad (`getScratchpad`) and shows the new text. With unsaved edits, it shows a notice ("The Scratchpad changed in the capture window. Save or discard your edits to see it.") and does not overwrite the text.

- [ ] **Step 1: Write the failing tests**: fire the change with no edits → new text shown; fire with a local unsaved edit → the local text stays and the notice shows (no lost typing).

- [ ] **Step 2: Run and see them fail**

Run: `cd ui/app && pnpm exec vitest run test/notes/Scratchpad.refresh.test.tsx`
Expected: FAIL.

- [ ] **Step 3: Implement the subscription** in the existing Scratchpad effect; unsubscribe on unmount; skip when `bridge.capture` is absent (web builds).

- [ ] **Step 4: Run the tests**

Run: `cd ui/app && pnpm exec vitest run test/notes`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add ui/app/src/notes/Scratchpad.tsx ui/app/test/notes/Scratchpad.refresh.test.tsx
git commit -m "Refresh the Scratchpad after a capture (M7)"
```

---

### Task 9: Shortcut row in Settings

**Files:**
- Create: `ui/app/src/settings/CaptureShortcut.tsx`
- Modify: `ui/app/src/settings/Preferences.tsx` (or the settings section that holds Preferences; add the row there) and the export index in `ui/app/src/settings/index.ts`
- Test: `ui/app/test/settings/CaptureShortcut.test.tsx`

**Interfaces:**
- Consumes: `Bridge.capture` (Task 5).
- Produces: `export function CaptureShortcut({ bridge }: { bridge: Bridge })`. Shows the current key or "No shortcut set"; a "Record shortcut" button captures the next key combination (must include a modifier; Esc cancels); on success shows the key; on rejection shows "Already used by another app. Pick another shortcut."; "Clear" button removes it. The row is hidden when `bridge.capture` is absent.

- [ ] **Step 1: Write the failing tests**:

```tsx
it("shows that no shortcut is set by default")             // no default key
it("records a combination with a modifier and saves it")
it("reports a shortcut another app already holds")         // Review Focus 1
it("treats an unreadable stored shortcut as unset and says so") // Review Focus 2
it("clears the shortcut")
```

- [ ] **Step 2: Run and see them fail**

Run: `cd ui/app && pnpm exec vitest run test/settings/CaptureShortcut.test.tsx`
Expected: FAIL.

- [ ] **Step 3: Implement the component** from `@omasiv/components` pieces only (`Button`, `Notice`, `Kbd`). Key recording uses a keydown listener **inside this component** only while recording; the spec forbids global `keydown` listeners outside `ui/commands`, so instead use the `ui/commands` capture helper if it exists, else add a small helper there with a test. Check `ui/commands` before writing a listener.

- [ ] **Step 4: Run the tests**

Run: `cd ui/app && pnpm exec vitest run test/settings`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add ui/app/src/settings ui/app/test/settings/CaptureShortcut.test.tsx
git commit -m "Add the capture shortcut setting (M7)"
```

---

### Task 10: Decision record and manual check

**Files:**
- Create: `docs/adr/0076-capture-hotkey.md` (next number; ADR 0075 is the latest)
- Modify: `docs/foundation.md` (one line in the Library row or the state section, mentioning the capture hotkey)

**Interfaces:** none.

- [ ] **Step 1: Write ADR 0076** with: context (capture only inside the app), decision (second window, Wails GlobalShortcut, no default key, floating over full-screen with collection behaviour), consequences (macOS-tested only; Carbon hotkey needs no Accessibility permission; full-screen behaviour is verified manually, fallback native panel per ADR 0075).

- [ ] **Step 2: Run the full checks**

Run: `cd desktop && go test -race -count=1 ./capture/ && cd .. && pnpm test && CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`
Expected: all pass.

- [ ] **Step 3: Manual check on a Mac** (required before calling the feature done; record the result in the ADR's "Verified" section):
  1. Run `pnpm dev`. Record a shortcut in Settings. Close the main window. Press the shortcut: the capture window appears; type, ⌘Return; the text is at the end of the Scratchpad when the main window is reopened.
  2. Put a macOS app in full screen. Press the shortcut: the capture window appears over it. If it switches Spaces or does not appear, record that in the ADR and stop; the fallback is a new request.
  3. Record a shortcut already used by another app: Settings shows the "Already used" message and the previous key still works.
  4. Type a thought, press Esc, press the shortcut again: the draft is still there. Quit: the app asks about the unsaved capture.

- [ ] **Step 4: Commit**

```bash
git add docs/adr/0076-capture-hotkey.md docs/foundation.md
git commit -m "Record the capture hotkey decision (ADR 0076, M7)"
```

---

## Self-Review (run by the planner)

- Spec coverage: shortcut registration and persistence (Tasks 1–2); window and float/full-screen options (Task 3); append, save key, Esc, empty refusal, Library gate, dirty flag (Tasks 4, 6); Scratchpad refresh (Task 8); Settings with no default and taken-key handling (Task 9); decision record and manual check (Task 10). Non-goals (new-note capture, Windows/Linux testing, core changes) are not built.
- Types: `Hotkey`, `Window`, `Page`, `CaptureBridge` names match across tasks; the bridge method names (`shortcut`, `setShortcut`, `clearShortcut`, `hide`, `saved`, `setDirty`, `onScratchpadChanged`) match the Go Page methods (`Shortcut`, `SetShortcut`, `ClearShortcut`, `Hide`, `Saved`, `SetDirty`) by Wails' exported-name rule.
- Review Focus 1–5 each have a test named in Tasks 2/6/9 and 3/6.
