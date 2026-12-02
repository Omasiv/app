# 0077: Image editor window

- Status: accepted (2026-12-02). Manual checks on a Mac are pending; see Verified.

## Context

The image editor opened as a dialog over the main window and split its controls into four tabs (Crop, Size, Canvas, Output). The picture was small beside a side panel, and the tabs hid the tools from one another. The editor needs the room of a window of its own, and its controls should float over the picture rather than sit in tabs.

## Decision

- The editor opens in **its own window** (`desktop/imageeditor`), on the root page with `?window=image-editor`, the same way the capture window is opened (ADR 0076). The window is 1200 × 800, with a minimum of 900 × 600.
- **One editor window at a time.** While an image is open, a second request brings the window forward and is refused with `ErrBusy`, so the open edit is never replaced.
- **The image is handed over by a pull, not an event.** The main window calls `Open(payload)`, which stores the payload; the editor window calls `Take()` when it mounts. An event sent before the window listens could be lost. A stored image is found by its id in the Library; a file about to be uploaded is sent as base64.
- **The result goes back as an app event** (`image-editor-result`) that the library and the upload flow each act on. `Finish` clears the unsaved flag and closes the window. A result that arrives after the window is gone is refused with `ErrNoSession` and nothing is sent.
- **The layout is canvas-first.** The picture fills the window. A floating tool bar (Crop, Size, Frame, Background, Output) sits at the bottom, and the open tool's card floats above it. Escape closes the open card first, then the editor, through the unsaved check. ⌘S runs Save…, and only when there is something to save.
- The editor's controls and its save and convert operations are unchanged. **Core is unchanged.** The window is a desktop shell service; `ui/*` reaches it only through the bridge (`imageEditor`), and the dialog stays as the fallback where the shell has no window.
- A window closed with its own close button still counts as closed: its close hook clears the unsaved flag, so a later quit does not ask about edits that are gone.

## Consequences

- The editor's tool bodies stay in one file (`ImageEditor.tsx`) rather than one file per tool. Splitting them is a refactor with no behaviour change, and is left for later.
- The side panel's CSS (`md-ed-side`) is no longer used. It is left in place for a tidy-up.
- The unsaved flag is set by the editor while it has edits. A quit that comes while the editor is open asks once, as the main window's unsaved text does.

## Verified

- Automated: `go test ./desktop/...` (the window, the page's handover, the busy refusal, the dirty flag and reopening after a user close); `go vet ./core/... ./desktop/...`; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`; `pnpm typecheck`; `pnpm exec vitest run` (267 files, 1887 tests, all passing); prettier check.
- **Not verified (needs a Mac and the running app):** the window opens at the stated size and fills with the picture; the tool bar and card do not overlap at the 900 × 600 minimum; a file handed back from the window reaches the upload list; quit asks about an unsaved editor; the close hook clears the flag after the red close button.

## Related

- [Design](../superpowers/specs/2026-12-02-image-editor-redesign-design.md) and [plan](../superpowers/plans/2026-12-02-image-editor-redesign.md).
- ADR 0076 (the capture window, which this follows).
