# Image editor redesign: its own window, canvas-first with floating controls

Status: draft for approval. Date: 2026-12-02. Milestone: M7.

## Intent

The image editor is a dialog with four tabs (Adjust, Size, Background, Output). The picture is small and the controls are split across tabs, so a change to the background means switching tabs and losing sight of the result. This redesign makes the picture the centre of the screen, moves the controls into a floating bar and a floating card, and opens the editor in its own window so it has the whole screen.

## Goals

- The picture fills the window. Every edit shows on it at once.
- One floating tool bar (Crop, Size, Frame, Background, Output). Choosing a tool opens its controls in a floating card beside the picture. No tabs.
- The editor opens in its own app window, for both stored images (media library) and files about to be uploaded.
- Everything the editor does today still works, with the same saved results.

## Non-goals

- New editing operations: no brightness, contrast, filters, text, or annotation.
- Changing the core. No new API, no change to how an edit is saved or converted.
- Batch editing of several images at once.
- A new undo history. Reset stays as it is.

## Anti-goals

- A second copy of the controls. The tool cards reuse the existing controls (the background control and its presets, the canvas size fields, the format and quality controls).
- A window that loses an edit silently. Closing with unsaved edits asks first.
- Two windows editing one image at once.

## Constraints

- The app already opens a second window for capture (`desktop/capture/window.go`). It loads the same app at `/?window=capture` and the frontend chooses its view from the query. The editor window follows the same pattern. `ui/*` does not import Wails, so the UI reaches the shell only through the bridge, as the capture window does (`CaptureBridge` in `ui/bridge/src/bridge.ts`).
- Cross-window messages use app-wide events (`app.Event.Emit` / `app.Event.On`, already used in `desktop/main.go`).
- Core stays cgo-free and OS-free (AGENTS.md hard rule 1). The window is a shell concern.
- Current callers: `ui/app/src/media/MediaLibrary.tsx` (stored items, Save copy / Save and update) and `ui/app/src/media/UploadFlow.tsx` (a file about to be added, Use edited image). The entry screen's image fields do not open the editor.

## Approaches considered

- **A. Floating bar and floating card on a full-window canvas. Chosen.** The picture is largest. The bar and card float over it, as in ScreenSnap's canvas-first layout.
- **B. Fixed right-hand panel, as in Screen Studio.** Simpler to build, but the picture gets smaller and the panel is always on screen.
- **C. Direct manipulation on the canvas (drag crop and padding handles), with a small numbers panel.** The most direct, but the hardest to build and to make accurate at small sizes. Can come later on top of A.

References: [CleanShot features](https://cleanshot.com/features), [Screen Studio background guide](https://screen.studio/guide/background), [ScreenSnap interface overview](https://www.screensnap.pro/documentation/interface-overview).

## Design

### Window

- The editor is an app window, not a dialog in the main window.
- Title: "Edit <file name>". Standard window: traffic lights, resizable, not always on top. Default 1200 × 800, minimum 900 × 600.
- One editor window at a time. Opening an image while one is open focuses the existing window. If it has unsaved edits, the request waits for the person to Save, Discard, or Cancel in that window, the same choices the dialog offers now.
- The window URL is `/?window=image-editor`. The frontend reads the image from a handshake (below), so the URL carries no image data.

### Handing the image to the window

- The main window emits the request (site, item or file, format, the media target). The editor window emits `image-editor-ready` when it has loaded. The main window answers with the payload on an event addressed to it.
- A file about to be uploaded travels in that payload as base64, the same as the current `toBase64` path. No file is written to disk.
- Stored items send their identifiers only, and the editor fetches the picture through the bridge as the dialog does now.
- No core change. The handshake lives in the frontend and the desktop shell.

### Results

- Save copy, Save and update, and Use edited image each emit one result event (`image-editor-result`) carrying what the dialog's callbacks carry today: the saved reference, the conversion result, or the edited File.
- The main window runs the same code it runs now (`onSaved` in the library, `onUse` in the upload flow) when that event arrives.
- Saving closes the editor window. Cancel closes it after the unsaved-changes check.

### Layout

- **Top bar:** file name and size, the Edited / Original toggle, Reset, Cancel, and the save actions (Save…, and Use edited image for a file about to upload). These are the actions that exist today.
- **Canvas:** the picture, centred, scaled to fit the window. Edits show on it as they are made (the existing live preview, `LiveCanvas`). Background and canvas padding show around it. A checkerboard shows through transparent areas, as now.
- **Tool bar:** a floating pill at the bottom centre with five tools: Crop, Size, Frame, Background, Output. The selected tool is highlighted. Clicking the selected tool again closes its card.
- **Tool card:** a floating panel above the tool bar, about 320 px wide. It shows only the selected tool's controls. Moving between tools swaps the card; the picture stays put.

### What each tool holds

- **Crop:** aspect presets (Free, 1:1, 16:9, 4:3, 4:5), rotate left and right, flip horizontal and vertical. Dragging the crop frame on the picture is a later step (approach C).
- **Size:** the width slider with a number field and a percentage. Shows the resulting size. Never scales up, as now.
- **Frame:** the canvas presets and custom width and height. Shows that the picture is centred on the frame. The rule from the last change still applies: the first background adds a frame the size of the picture, and the picture shrinks to 80% inside it.
- **Background:** the existing background control, unchanged: type (none, solid, gradient, radial, mesh), presets, colour stops, angle, and centre.
- **Output:** keep the original format and quality, or choose a format and quality. Quality is hidden while the original format is kept.

### Keyboard

- Escape closes the open card first. A second Escape closes the window, through the unsaved-changes check.
- ⌘S runs Save…. Cmd-Z is not added.
- Arrow keys nudge the crop frame later (approach C); not part of this change.

## Calls I made (for you to check)

- Window size 1200 × 800, minimum 900 × 600.
- One editor window at a time.
- The payload goes over events, not a file or a core call.
- The Frame rule from the last change (80% inside a picture-sized frame) is kept.
- The Escape order above.
- Closing the main window while the editor has unsaved edits asks in the editor first, using the existing close-requested flow.

## Left to the builder

- Exact card placement and how it avoids the picture's important area.
- Scaling of the picture in the window (fit, zoom later).
- Transitions between tools.
- Which current controls can be reused unchanged and which need small props changes.

## Open items for you

- None that change what gets built. Say if you want approach C's drag handles in this change or later.

## Review (done by me as the builder, no separate reviewer)

- Each goal maps to a section above. The saved output and the core are unchanged, so existing behaviour holds.
- The window handoff depends on the app-wide event path, which the capture window already relies on, so the handshake has a precedent in this codebase.
- Risk: a window closed by the OS while a result event is in flight. Mitigation: the result is only applied when the main window is still open; otherwise nothing is saved.
