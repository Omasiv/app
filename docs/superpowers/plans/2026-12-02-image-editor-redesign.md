# Image editor redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Open the image editor in its own app window, with the picture filling the window, a floating tool bar (Crop, Size, Frame, Background, Output) and a floating tool card, replacing the four tabs.

**Architecture:** A new desktop service (`desktop/imageeditor`) opens one editor window at `/?window=image-editor`, holds the payload the main window hands over, and forwards the result back as an app event. The frontend gets a bridge (`imageEditor`) and an editor window component. The editor's existing controls and its save/convert operations are reused; no core API changes. Where the bridge is absent (browser and tests), the same editor shows as a dialog.

**Tech Stack:** Go (Wails v3 service, `desktop/`), TypeScript + React (`ui/app`, `ui/bridge`, `desktop/frontend`), Vitest + Testing Library, `go test`.

**Spec:** `docs/superpowers/specs/2026-12-02-image-editor-redesign-design.md`

**Deviation from the spec:** the spec passed the payload over events. This plan has the window pull it: the main window calls `Open(payload)`, which stores it; the editor window calls `Take()` on mount. This avoids a race where an event fires before the window listens. Results still go back as an app event.

## Global Constraints

- Core stays cgo-free and OS-free; no change to `core/api` (AGENTS.md hard rule 1, spec "Constraints").
- `ui/*` never imports Wails or `@wailsio/runtime`; the window is reached only through `@omasiv/bridge` (AGENTS.md section 3).
- Credentials and tokens are not involved; the payload holds image bytes only and is cleared when the editor finishes (no logs of it).
- Window: default 1200 × 800, minimum 900 × 600, standard traffic lights, resizable, not always on top.
- One editor window at a time; a second open focuses the existing window.
- Escape closes the open tool card first, then the window (through the unsaved check).
- ⌘S runs Save…. Cmd-Z is not added.
- Saved results are unchanged: Save copy, Save and update, Use edited image send the same operations as today (`ops` in `ImageEditor.tsx`).
- Naming: identifiers use `imageEditor` / `image-editor`; the product name `omasiv` appears only where it already does.

## Review Focus

1. Opening an image while the editor window is already open must focus it, not create a second window or lose the open edit.
2. An edit finished after the main window has closed must not crash and must not save silently; the result is dropped and the person is told.
3. Closing the editor with unsaved edits must ask first, and the main window's quit must respect the editor's unsaved state.
4. A file of several MB handed over must arrive intact (byte-for-byte), so the edited file uploads the same content.
5. At the 900 × 600 minimum window, the tool bar and the tool card must not overlap each other or cover the Save controls.

---

### Task 1: Desktop image editor service (window and handoff)

**Files:**
- Create: `desktop/imageeditor/window.go`
- Create: `desktop/imageeditor/page.go`
- Create: `desktop/imageeditor/wails.go`
- Create: `desktop/imageeditor/window_test.go`
- Modify: `desktop/main.go` (register the service next to the capture service, around line 278–287)

**Interfaces:**
- Consumes: `application.WebviewWindowOptions`, `application.App` (as in `desktop/capture/window.go`, `desktop/capture/wails.go`).
- Produces:
  - `type Payload struct { Kind string; SiteID string; ItemID string; Target string; Key string; Name string; Mime string; Data string }` — `Kind` is `"stored"` or `"file"`; `Data` is base64 for `"file"` and empty for `"stored"`.
  - `type Result struct { Kind string; Ref json.RawMessage; Edited *FileOut }` where `FileOut` is `{ Name, Mime, Data string }` (base64). `Kind` is `"saved"` (Save copy), `"converted"` (Save and update) or `"used"` (Use edited image).
  - `type Page struct` with methods: `Open(p Payload) error` (store payload, create or focus window), `Take() (Payload, error)` (return stored payload, error if none), `Finish(r Result) error` (emit event `image-editor-result` with `Result`, close window), `Close() error`, `SetDirty(dirty bool)`.
  - `func NewPage(w *Window, emit func(name string, data any), dirty func(bool)) *Page`.
  - Events: `image-editor-result` carries `Result`.
  - Window URL: `/?window=image-editor`.

- [ ] **Step 1: Write the failing test** in `desktop/imageeditor/window_test.go`

Test the window object with a fake opener (as `capture` does):

```go
func TestOpenFocusesTheExistingWindow(t *testing.T) {
    // a fake WindowHandle records Show/Focus calls; the second Open must not call the opener again
    // and must Focus the existing handle.
}

func TestFinishEmitsResultAndCloses(t *testing.T) {
    // Finish emits "image-editor-result" with the Result and closes the handle.
}

func TestTakeWithoutPayloadErrors(t *testing.T) {
    // Take before any Open returns an error.
}

func TestDirtyIsForwarded(t *testing.T) {
    // SetDirty(true) calls the dirty func with true.
}
```

Write each as a real test body using the fake; assert the call counts and the emitted name.

- [ ] **Step 2: Run tests, confirm they fail**

Run: `go test ./desktop/imageeditor/ -v`
Expected: FAIL (package does not exist yet / undefined symbols).

- [ ] **Step 3: Implement `window.go`** following `desktop/capture/window.go`: a `WindowHandle` interface (Show, Focus, Hide, Close, IsVisible), an `Opener`, a `Window` with a mutex that creates on first use and reuses while open, `WindowOptions()` with Width 1200, Height 800, MinWidth 900, MinHeight 600, URL `/?window=image-editor`, Title "Edit image", standard buttons (not AlwaysOnTop, not a panel).

- [ ] **Step 4: Implement `page.go`** with `Payload`, `Result`, `FileOut`, `Page`. `Open` stores the payload under a mutex, then opens or focuses the window. `Take` returns and does not clear the payload (the window may reload; it is cleared on `Finish` or `Close`). `Finish` emits `image-editor-result`, clears the payload, and closes the window. `Close` clears the payload and closes the window.

- [ ] **Step 5: Implement `wails.go`** with `WailsOpener(app *application.App) Opener`, as in `desktop/capture/wails.go`, and the emit closure using `app.Event.Emit`.

- [ ] **Step 6: Wire it in `desktop/main.go`**: create `editorWindow := imageeditor.NewWindow(imageeditor.WailsOpener(app))` and `editorPage := imageeditor.NewPage(editorWindow, func(n string, d any){ app.Event.Emit(n, d) }, func(dirty bool){ editorDirty.Store(dirty) })`, and register it with `app.RegisterService(application.NewService(editorPage))`, alongside the capture service. Add an `editorDirty atomic.Bool` and make the main window's close check (around line 162–165, where `captureDirty` is read) also treat `editorDirty.Load()` as unsaved.

- [ ] **Step 7: Run tests, confirm they pass**

Run: `go test ./desktop/imageeditor/ -v`
Expected: PASS (4 tests).

Run: `go vet ./desktop/...`
Expected: no output.

- [ ] **Step 8: Regenerate bindings** (the page is a Wails service)

Run: `pnpm bindings`
Expected: new files under `desktop/frontend/bindings/github.com/omasiv/app/desktop/imageeditor/`; no other binding changes beyond the new service.

- [ ] **Step 9: Commit**

```bash
git add desktop/imageeditor desktop/main.go desktop/frontend/bindings
git commit -m "Add the image editor window service (M7)"
```

---

### Task 2: Bridge contract and Wails adapter

**Files:**
- Create: `ui/bridge/src/types/imageEditor.ts`
- Modify: `ui/bridge/src/bridge.ts` (add `imageEditor?: ImageEditorBridge` next to `capture?` at line 212–213)
- Modify: `desktop/frontend/src/bridge/wails.ts` (adapter next to the `capture:` block around line 939)
- Modify: `ui/app/test/support/fakeBridge.ts` (no `imageEditor` in the fake: the editor falls back to a dialog)

**Interfaces:**
- Consumes: Task 1's `Page` (generated `ImageEditorPage` binding).
- Produces:

```ts
export interface EditorPayload {
  kind: "stored" | "file";
  siteId: string;
  itemId?: string;   // stored
  target?: string;   // stored, the media target
  key?: string;      // stored, S3 key
  name: string;
  mime: string;
  data?: string;     // file, base64
}
export interface EditorResult {
  kind: "saved" | "converted" | "used";
  ref?: unknown;     // MediaRef or ConvertResult, as the library's onSaved gets them
  edited?: { name: string; mime: string; data: string }; // used
}
export interface ImageEditorBridge {
  open(payload: EditorPayload): Promise<void>;
  take(): Promise<EditorPayload>;
  finish(result: EditorResult): Promise<void>;
  close(): Promise<void>;
  setDirty(dirty: boolean): Promise<void>;
  onResult(callback: (result: EditorResult) => void): () => void;
}
```

- [ ] **Step 1: Write the failing test** in `ui/app/test/media/imageEditorBridge.test.ts`: the bridge type is optional on `Bridge`, so an app built without it still type-checks. Assert `createFakeBridge(sampleSeed()).imageEditor` is `undefined`.

- [ ] **Step 2: Run it, confirm it fails**

Run: `pnpm exec vitest run ui/app/test/media/imageEditorBridge.test.ts`
Expected: FAIL (module `../../src/...` or the type does not exist yet) — if the file imports nothing new, the test passes trivially; add an import of `EditorPayload` from `@omasiv/bridge` so the missing type fails it.

- [ ] **Step 3: Add the types and the optional field** in `ui/bridge/src/types/imageEditor.ts` and `ui/bridge/src/bridge.ts`; export the types from the bridge index the same way `CaptureBridge` is exported.

- [ ] **Step 4: Implement the adapter** in `desktop/frontend/src/bridge/wails.ts`:
  - `open: (p) => ImageEditorPage.Open(p)`, `take: () => ImageEditorPage.Take()`, `finish: (r) => ImageEditorPage.Finish(r)`, `close: () => ImageEditorPage.Close()`, `setDirty: (d) => ImageEditorPage.SetDirty(d)`,
  - `onResult: (cb) => Events.On("image-editor-result", (e) => cb(e.data))`.
  - Import `Page as ImageEditorPage` from the generated binding, as `CapturePage` is imported at line 112.

- [ ] **Step 5: Run the test and typecheck**

Run: `pnpm exec vitest run ui/app/test/media/imageEditorBridge.test.ts` → PASS.
Run: `pnpm typecheck` → exit 0.

- [ ] **Step 6: Commit**

```bash
git add ui/bridge desktop/frontend/src/bridge/wails.ts ui/app/test/media/imageEditorBridge.test.ts
git commit -m "Add the image editor bridge (M7)"
```

---

### Task 3: Tool model and layout pieces (no tabs)

**Files:**
- Create: `ui/app/src/media/editor/tools.ts` (the tool list and its labels)
- Create: `ui/app/src/media/editor/EditorToolbar.tsx`
- Create: `ui/app/src/media/editor/ToolCard.tsx`
- Create: `ui/app/src/media/editor/EditorStage.tsx`
- Create: `ui/app/src/media/editor/index.ts`
- Create: `ui/app/src/styles/image-editor.css` (new rules for the stage, bar and card; add to the `@import` index in `ui/app/src/styles/app.css` in cascade order, not inline in app.css)
- Test: `ui/app/test/media/EditorToolbar.test.tsx`

**Interfaces:**
- Consumes: nothing from earlier tasks.
- Produces:
  - `export type ToolId = "crop" | "size" | "frame" | "background" | "output";`
  - `export const TOOLS: { id: ToolId; label: string }[]` in that order: Crop, Size, Frame, Background, Output.
  - `EditorToolbar(props: { value: ToolId | null; onChange(t: ToolId | null): void })`: renders one toggle per tool as `role="radio"` inside `role="radiogroup" aria-label="Tools"`; choosing the selected tool calls `onChange(null)`.
  - `ToolCard(props: { title: string; children: ReactNode; onClose(): void })`: a floating panel with the title and a Close button (`aria-label="Close {title}"`).
  - `EditorStage(props: { children: ReactNode; top: ReactNode; bottom: ReactNode })`: the full-window layout: top bar, the picture area (`children`), the floating bottom slot.

- [ ] **Step 1: Write the failing test** `ui/app/test/media/EditorToolbar.test.tsx`:

```tsx
test("choosing a tool selects it; choosing the selected tool clears it", async () => {
  const onChange = vi.fn();
  render(<EditorToolbar value="crop" onChange={onChange} />);
  const user = userEvent.setup();
  expect(screen.getByRole("radiogroup", { name: "Tools" })).toBeTruthy();
  expect(screen.getAllByRole("radio").map((r) => r.textContent)).toEqual([
    "Crop", "Size", "Frame", "Background", "Output",
  ]);
  await user.click(screen.getByRole("radio", { name: "Crop" }));
  expect(onChange).toHaveBeenLastCalledWith(null);
  await user.click(screen.getByRole("radio", { name: "Frame" }));
  expect(onChange).toHaveBeenLastCalledWith("frame");
});
```

- [ ] **Step 2: Run, confirm FAIL**

Run: `pnpm exec vitest run ui/app/test/media/EditorToolbar.test.tsx` → FAIL (module missing).

- [ ] **Step 3: Implement** `tools.ts`, `EditorToolbar.tsx` (use the `Segmented` or `Chip` from `@omasiv/components` with `role="radio"`, so it matches the rest of the app; do not hand-roll a control, per the AGENTS.md design rule), `ToolCard.tsx`, `EditorStage.tsx` and `index.ts`. Add `image-editor.css` rules: the stage fills its parent (`position: relative; height: 100%`), the picture area is centred, the bottom slot is absolutely positioned at bottom centre with `z-index` above the picture, and the card is positioned above the bar. Use existing tokens (`var(--hair)`, `var(--glass)`), not new colours.

- [ ] **Step 4: Run the test, confirm PASS**, then `pnpm exec prettier --check ui/app/src/media/editor ui/app/src/styles/image-editor.css`.

- [ ] **Step 5: Commit**

```bash
git add ui/app/src/media/editor ui/app/src/styles/image-editor.css ui/app/src/styles/app.css ui/app/test/media/EditorToolbar.test.tsx
git commit -m "Add the image editor's tool bar, tool card and stage (M7)"
```

---

### Task 4: Move the existing controls into tools and rewire ImageEditor

**Files:**
- Create: `ui/app/src/media/editor/tools/CropTool.tsx`, `SizeTool.tsx`, `FrameTool.tsx`, `BackgroundTool.tsx`, `OutputTool.tsx`
- Modify: `ui/app/src/media/ImageEditor.tsx` — remove the `tab` state (line ~150, `useState<"adjust" | "size" | "background" | "output">`) and the four `tab === ...` blocks (the Adjust block starts at line ~473, Size ~525, Background ~596, Output ~690); render `EditorStage`, `EditorToolbar` and the selected `ToolCard` with its tool component instead.
- Modify: `ui/app/src/media/ImageEditor.tsx` — keep all operations, `ops`, `save`, `convert`, `onUse`, `onSaved`, `onClose`, the live preview and the Edited/Original toggle exactly as they are.
- Test: `ui/app/test/media/ImageEditor.test.tsx` (update the tab names to the tool names).

**Interfaces:**
- Consumes: Task 3's `EditorStage`, `EditorToolbar`, `ToolCard`, `ToolId`.
- Produces: each tool component takes the state it needs as props and calls the same setters `ImageEditor` has today:
  - `CropTool({ rotate, setRotate, flipH, setFlipH, flipV, setFlipV, crop, setCrop, ratio, setRatio })`
  - `SizeTool({ baseW, baseH, width, setWidth, curW, curH, pct, setScale, sizeNote })`
  - `FrameTool({ canvas, setCanvasSize, nat })`
  - `BackgroundTool({ fill, onChange })` — wraps `BackgroundControl` unchanged, including the first-background rule from the last change (the canvas is added there, not in the tool).
  - `OutputTool({ keep, setKeep, keepable, sourceFormat, format, setFormat, quality, setQuality, lossless, setLossless })`
- The "Adjust" controls (rotate, flip, crop, ratio) move to `CropTool`; there is no separate Adjust tool.

- [ ] **Step 1: Update the failing tests** in `ui/app/test/media/ImageEditor.test.tsx`: replace `radio "Canvas"` with `radio "Frame"`, keep the `Linear`, `Solid`, `None` assertions, and make the Background choice go through the `Background` tool (`radio "Background"`) first. Run them: they must fail because the tool radios do not exist yet.

Run: `pnpm exec vitest run ui/app/test/media/ImageEditor.test.tsx`
Expected: FAIL (no radio named "Frame").

- [ ] **Step 2: Create the five tool components** as thin wrappers: each returns the same JSX that today sits inside its `tab === ...` block, with the setters passed as props. Do not change the wording of existing controls.

- [ ] **Step 3: Rewire `ImageEditor.tsx`**: replace the tab state with `const [tool, setTool] = useState<ToolId | null>("crop")`; render `<EditorStage top={…} bottom={<EditorToolbar value={tool} onChange={setTool} />}>` with the picture (the existing `LiveCanvas`) as children, and `{tool && <ToolCard title={label} onClose={() => setTool(null)}><Tool .../></ToolCard>}`. Keep the top actions (Cancel, Save…, Use edited image, Reset) where they are today, moved into the `top` slot.

- [ ] **Step 4: Run the tests, confirm PASS**

Run: `pnpm exec vitest run ui/app/test/media/ImageEditor.test.tsx ui/app/test/media/LiveCanvas.test.ts` → PASS.

- [ ] **Step 5: Typecheck and format**

Run: `pnpm typecheck` → exit 0.
Run: `pnpm exec prettier --check ui/app/src/media/ImageEditor.tsx ui/app/src/media/editor`.

- [ ] **Step 6: Commit**

```bash
git add ui/app/src/media/ImageEditor.tsx ui/app/src/media/editor ui/app/test/media/ImageEditor.test.tsx
git commit -m "Replace the image editor's tabs with a tool bar and tool cards (M7)"
```

---

### Task 5: The editor window (`?window=image-editor`)

**Files:**
- Create: `ui/app/src/media/EditorWindow.tsx` — the window's root component.
- Modify: `desktop/frontend/src/App.tsx` (add the `?window=image-editor` branch next to the `capture` branch, lines ~51–53), importing `EditorWindow` from `@omasiv/app` (add it to `ui/app/src/media/index.ts` exports).
- Test: `ui/app/test/media/EditorWindow.test.tsx`

**Interfaces:**
- Consumes: Task 2's `ImageEditorBridge` (`bridge.imageEditor.take`, `finish`, `close`, `setDirty`), Task 4's `ImageEditor`.
- Produces: `EditorWindow(props: { bridge: Bridge })`. On mount it calls `take()`; it renders `ImageEditor` with the payload: for `kind: "file"` it passes a `File` built from the base64 `data` (`new File([bytes], name, { type: mime })`); for `kind: "stored"` it passes the `item` the library would pass (the bridge call to fetch the item is the same one `MediaLibrary` uses, through `bridge.listMedia` filtered to `itemId`). `onUse(file)` sends `finish({ kind: "used", edited: { name, mime, data } })`; `onSaved(ref, result)` sends `finish({ kind: "saved" | "converted", ref })` (`kind` is `"converted"` when the result has a conversion, `"saved"` otherwise). `onClose()` calls `close()` after the dirty check. An unsaved-edits change calls `setDirty(true)`.

- [ ] **Step 1: Write the failing test** `ui/app/test/media/EditorWindow.test.tsx`: with a fake `imageEditor` bridge whose `take()` returns a `file` payload of 3 bytes, assert that `finish` is called with `kind: "used"` and the same bytes after clicking "Use edited image" (use the fake bridge's `previewImageData` the same way `ImageEditor.test.tsx` does).

- [ ] **Step 2: Run it, confirm FAIL** (`EditorWindow` does not exist).

- [ ] **Step 3: Implement `EditorWindow.tsx`** and the `App.tsx` branch. Show a loading line until `take()` resolves; if `take()` rejects, show the error text and a Close button.

- [ ] **Step 4: Run the test, confirm PASS.** Then `pnpm typecheck` → exit 0.

- [ ] **Step 5: Commit**

```bash
git add ui/app/src/media/EditorWindow.tsx ui/app/src/media/index.ts desktop/frontend/src/App.tsx ui/app/test/media/EditorWindow.test.tsx
git commit -m "Add the image editor window (M7)"
```

---

### Task 6: Callers open the window, and fall back to the dialog

**Files:**
- Modify: `ui/app/src/media/MediaLibrary.tsx` (the `<ImageEditor>` at ~line 751): when `bridge.imageEditor` exists, call `bridge.imageEditor.open({ kind: "stored", siteId, itemId, target, key, name, mime })` and subscribe to `onResult` to run the existing `onSaved` logic (`setReload`, `onChanged`, `setSelectedId`, `say(...)`); otherwise keep rendering `<ImageEditor>` as the dialog.
- Modify: `ui/app/src/media/UploadFlow.tsx` (the `<ImageEditor file={files[editing]} onUse=…>` at ~line 223): when `bridge.imageEditor` exists, open with `{ kind: "file", data: base64, … }` and run the existing `onUse` logic from the result (`setFiles`, `setOriginals`, `setEditing(null)`) on `kind: "used"`; otherwise keep the dialog.
- Test: `ui/app/test/media/MediaLibrary.test.tsx` and `UploadFlow` coverage (in `MediaLibrary.test.tsx`, which covers the upload flow): assert the dialog path still works (no `imageEditor` in the fake bridge), and add one test that a fake `imageEditor` bridge receives `open` with `kind: "file"` and, on a fake `onResult` with `kind: "used"`, the file list updates.

- [ ] **Step 1: Write the failing test** for the window path in `ui/app/test/media/MediaLibrary.test.tsx`: a bridge wrapper that adds an `imageEditor` with `open` (records payload), `onResult` (stores the callback), `take`, `finish`, `close`, `setDirty` (no-ops). Trigger an upload-edit and assert `open` was called with `kind: "file"` and a non-empty `data`.

- [ ] **Step 2: Run it, confirm FAIL**

Run: `pnpm exec vitest run ui/app/test/media/MediaLibrary.test.tsx -t "image editor window"` → FAIL.

- [ ] **Step 3: Implement both callers.** Subscribe with `useEffect` and unsubscribe on unmount (the callback returned by `onResult`). Use the same `base64` helper `toBase64` already in `UploadFlow.tsx`.

- [ ] **Step 4: Run the test, confirm PASS.** Then run the whole media folder: `pnpm exec vitest run ui/app/test/media` → all pass.

- [ ] **Step 5: Commit**

```bash
git add ui/app/src/media/MediaLibrary.tsx ui/app/src/media/UploadFlow.tsx ui/app/test/media/MediaLibrary.test.tsx
git commit -m "Open the image editor in its own window from the library and uploads (M7)"
```

---

### Task 7: Verification

**Files:** none changed unless a check fails.

- [ ] **Step 1: Go checks**

Run: `go test ./desktop/... -v` → PASS (the new `imageeditor` tests and the existing capture tests).
Run: `go vet ./core/... ./desktop/...` → no output.
Run: `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` → exits 0.

- [ ] **Step 2: UI checks**

Run: `pnpm typecheck` → exit 0.
Run: `pnpm exec vitest run` → all pass (the full suite; a load-time timeout in `sitecopy/fields` is a known flake: rerun that file alone if it fails).
Run: `pnpm exec prettier --check ui/app/src/media ui/app/src/styles ui/bridge/src desktop/frontend/src` → clean.

- [ ] **Step 3: Manual check in `pnpm dev`** (the editor window only exists in the desktop app):
  1. Media page → an image → Edit image: a new window opens at 1200 × 800 with the picture filling it, the tool bar at the bottom, the Crop card open.
  2. Choose Background → Linear: a canvas appears in the Frame tool, the picture shrinks to 80%.
  3. Open a second image's Edit while the window is open: the same window is focused and comes forward.
  4. Upload → Add files → Edit a file → Use edited image: the editor window closes and the file list shows the edited file.
  5. Make an edit, close the editor: it asks; Cancel keeps it open.
  6. Resize the editor to 900 × 600: the bar and card do not overlap, and Save stays visible.
  7. Quit the app with an unsaved editor open: the quit asks.

- [ ] **Step 4: Report** the result of each check above. Anything not run is listed as not run.

---

## Self-review

- **Spec coverage:** window (Tasks 1, 5), handoff (Tasks 1, 2), results (Tasks 1, 5, 6), layout and tool bar/card (Task 3), tools and reused controls (Task 4), keyboard (Task 3 covers Escape ordering in `ToolCard`/window close; ⌘S is wired with the existing save action in Task 4 — add it there if not already present), one-window rule (Task 1 `Window`), unsaved checks (Tasks 1 and 7). Covered.
- **Type consistency:** `Payload`/`Result` in Go match `EditorPayload`/`EditorResult` in TypeScript (`kind`, `siteId`, `itemId`, `target`, `key`, `name`, `mime`, `data`); `ToolId` values match the tool list; `ImageEditorBridge` methods match the adapter in Task 2 and the calls in Tasks 5 and 6.
- **Review Focus:** 1 → Task 1 test "focuses the existing window" and Task 7 step 3.3; 2 → Task 1 `Finish` after close (add a test that `Finish` on a closed window returns an error and emits nothing); 3 → Task 1 step 6 (dirty into the quit check) and Task 7 step 3.5 and 3.7; 4 → Task 5 test (bytes round-trip); 5 → Task 7 step 3.6 (manual).
- **Gap to close while executing:** the "Finish after close" test in Task 1 is not written in Step 1 above; add it when writing Step 1.
- **Length:** this plan lists signatures, files, and test assertions, not the bodies; the implementer writes the bodies.

**Plan complete and saved to `docs/superpowers/plans/2026-12-02-image-editor-redesign.md`.** Please review the plan. Which execution approach would you prefer?

- **Subagent-driven** — a fresh subagent implements each task and a fresh reviewer checks it before the next one starts, then a whole-branch review at the end. Most thorough; costs a fresh context per task and per review.
- **Native** — I implement every task myself in this session, then one fresh reviewer checks the whole branch. Cheapest and fastest; no independent review until the end.

For this plan I recommend **Native**, because the seven tasks share one set of types and files, and a mistake that reaches the window handoff would surface only in the desktop app. Does the plan capture what you want, and which approach should we use?

