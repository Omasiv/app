# Capture hotkey: design (approach B, draft)

Status: approved 2026-11-30 with two changes from the author: the window floats over full-screen apps, and there is no default shortcut (the user registers their own). Items marked **(my call)** were settled by the author and can be changed in review.

## Intent and why

Jot a thought from anywhere on the Mac without switching to omasiv. Today capture exists only inside the app (palette: "capture scratchpad", "capture note"). A global key opens a small capture window, the thought goes to the end of the Library Scratchpad, and the window goes away. The point is speed: one key, type, Esc or ⌘Return.

## Goals

- A system-wide shortcut opens a small capture window, even when the main window is closed and the app is running in the background.
- The window edits Markdown with the existing capture editor and appends to the Scratchpad through the existing path (`scratchpadCapture`, `saveScratchpad` with the current revision).
- The shortcut can be changed in Settings; a key that is already taken is reported, not silently ignored.

## Non-goals

- Capturing a new Library note from the hotkey (the scratchpad only; notes stay in the app). **(my call)**
- Windows and Linux. The shortcut is registered through Wails, which supports them, but the first version is tested on macOS only, matching the current release target.
- Voice, clipboard or screenshot capture.
- Any change to the Scratchpad's data format or to core/api.

## Anti-goals

- The capture window must never hold a thought that is not saved or kept as a visible draft. Closing it without saving must not lose text silently.
- It must not take focus from another app when the shortcut is registered but the window was not requested.

## Constraints

- `core/` stays cgo-free and OS-free. The shortcut and the window live in `desktop/` only.
- No new dependency: `application.GlobalShortcut` in Wails v3.1.0 (already pinned). On macOS it uses Carbon `RegisterEventHotKey`, which does not need Accessibility permission (verified in the Wails source, `pkg/application/global_shortcut_darwin.go`).
- Services are app-wide in Wails, so the capture window can use the same bridge services as the main window.
- The app keeps running with no windows open (ADR 0073, `ApplicationShouldTerminateAfterLastWindowClosed: false`). The key works in that state.

## Approach chosen

**B. A small second window.** The shortcut shows a separate window that loads a `/capture` page of the same frontend bundle. That page mounts only the capture editor, with no shell, nav or palette.

Rejected: A (bring the main window forward and open the capture panel). It reuses more code but switches to the whole app and feels heavy; the user chose B.

## Design

### Desktop shell (`desktop/capture/`, new package)

- `Window`: owns one capture window, created on first use with `app.Window.NewWithOptions`: about 420 × 300, no native title bar (hidden inset, as the main window), `URL: "/capture"`, not in the Dock/Window menu. **(my call)** Hidden, never destroyed, after save or Esc, so the next open is instant and the in-window draft survives.
- `Show()`: shows and focuses the window, creating it if needed.
- Hotkey: `app.GlobalShortcut.Register(accelerator, Show)` at startup. On change, `Unregister` the old key first and report the error from `Register` if the key is taken or unsupported.
- Stored accelerator: `capture-shortcut` in the config dir (same place as `update-automatic`). **No default key.** Until the user records one, no shortcut is registered and Settings says so. An invalid stored value is treated as unset and reported.
- Level and spaces (macOS): `Mac.WindowLevel` = floating, and `Mac.CollectionBehavior` = can join all spaces | full-screen auxiliary, so the window can show over a full-screen app. Wails v3.1.0 exposes both (`MacWindowLevelFloating`, `MacWindowCollectionBehaviorFullScreenAuxiliary`). Whether `Focus` then switches Spaces is unverified: it is a manual check (see Tests).

### Page (`ui/app`, new feature folder `capture/`)

- `CaptureWindow`: renders `CapturePanel` in scratchpad mode. The save path is `useScratchpadCapture().append` through the bridge, so the main window's Scratchpad view and the capture window use one code path.
- Keys: ⌘Return saves and hides the window; Esc hides it and keeps the draft in memory. **(my call)** ⌘Return is the save key so Return stays a newline in Markdown.
- Save failure (for example the Library is not set up) shows the error in the window and keeps the text. The existing `LibraryCaptureGate` covers the unset Library.
- The page is registered in `desktop/frontend/src/App.tsx` only when `location.pathname === "/capture"`, so the main app is unchanged.

### Settings

- A row in Settings › General (or the App group) that shows the current key, lets the user record a new one, and shows "Already used by another app" when `Register` fails. Backed by a small desktop page service, the same pattern as `updates.Page`. No core/api change.

### Freshness

- After a save, the main window's Scratchpad must show the new text. **(my call)** The shell emits `scratchpad-changed` after each capture save; the Scratchpad view reloads when it hears it and has no unsaved edits of its own. If it has unsaved edits, it shows a notice instead of overwriting.

### Unsaved work and quit

- A non-empty, unsaved capture draft counts as unsaved work: quit and close ask before quitting (the existing `unsaved` flag, set from the capture page via the same event).

### Tests

- Go: accelerator parse, and unset or invalid stored value; register, change and conflict handling (with a fake shortcut manager behind an interface); `Show` creates the window once.
- UI (vitest, fake bridge): ⌘Return appends and hides; Esc keeps the draft; save error keeps the text; the Scratchpad reload on `scratchpad-changed`.
- Manual (required before calling it done): the key works with the main window closed and the app in the background; it works with another app full screen (or the result is recorded as not working); no focus steal on start.

## What's left to the builder

- Exact window size and CSS (use the existing capture styles; no new design system pieces).
- The Settings row layout (use `ui/components`; add a missing primitive there if needed, never hand-roll).
- The `scratchpad-changed` event name and payload, if a better one exists in `desktop/`.

## Decisions from review

1. The window appears over full-screen apps (see Level and spaces). If that does not hold on a real full-screen app, the fallback is a native panel, as ADR 0075 describes, and that is a new request.
2. No default shortcut. The user records one in Settings.
