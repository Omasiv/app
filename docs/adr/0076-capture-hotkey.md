# 0076: Capture hotkey

- Status: accepted (2026-11-30). Manual checks on a Mac are pending; see Verified.

## Context

A quick thought reaches the Library Scratchpad only from inside the app: the palette's "capture scratchpad" and "capture note" commands. Switching to omasiv to jot something down breaks the flow. The app keeps running with no window open (ADR 0073), so a system-wide shortcut can still work.

## Decision

- A **global shortcut** (Wails v3 `GlobalShortcut`, Carbon `RegisterEventHotKey` on macOS, which needs no Accessibility permission) opens **a second, small window** on the root page of the same frontend bundle, selected by `?window=capture`. A path such as `/capture` is a 404 in the release build, which serves files only. The page shows only the capture editor; it saves by appending to the end of the Scratchpad through the existing path.
- **No default key.** The person records one in Settings › Preferences › Capture. A key another app holds is refused and the previous key kept.
- The window floats above other windows and can show over a full-screen app. It is a non-activating floating panel (`WindowClass` panel, `PanelPreferences` non-activating and floating, `WindowLevel` floating) with `CollectionBehavior` can-join-all-spaces and full-screen-auxiliary. Non-activating matters: a plain window is activated when shown, and macOS then moves to omasiv's own Space, which is what kept the first version off full-screen apps (Wails `focus()` activates the app when it is inactive).
- Saves close the window, and it is destroyed, not hidden. A hidden window is still shown by Wails' Dock-icon reopen handler, which shows every window that is not visible, so a hidden capture window reappeared with the main window (amended 2026-12-01). The cost: the next press loads the page again. Dismiss (the button or Escape) is one action: with unsaved text it asks "Discard this draft?" first, and with none it closes at once. A saved capture refreshes the Scratchpad. Unsaved capture text counts as unsaved work for quit and close.
- The shortcut is stored as `capture-shortcut` in the config dir, like `update-automatic`. Core is unchanged.

## Consequences

- The feature is macOS-first. Windows and Linux compile through Wails but are not tested. (The Wails Linux portal may need the person's approval for a global shortcut.)
- Full-screen behaviour depends on macOS honouring those window options. The first build showed over full-screen apps only if omasiv was active; the panel change is the fix, and it still needs the manual check. If it does not work, the next fallback is a native NSPanel (the ADR 0075 route), which is a new request.
- The Scratchpad editor takes its text once, so a capture from another window remounts it. A view with unsaved edits is not replaced; it shows a notice instead.

## Verified

- Automated: `go test -race ./capture/` (desktop); `go vet`; `vitest` for the capture page, the bridge fake, the Scratchpad refresh, the settings row and the accelerator helper; `pnpm typecheck`; `tsc` and `vite build` for the desktop frontend; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`.
- **Not verified (needs a Mac and the running app):** the key works with the main window closed; the capture window appears over a full-screen app and does not switch Spaces; a key held by another app shows the refusal in Settings; quit asks about an unsaved capture.

## Related

- [Design](../superpowers/specs/2026-11-30-capture-hotkey-design.md) and [plan](../superpowers/plans/2026-11-30-capture-hotkey.md).
- ADR 0073 (no window at start; the app keeps running), ADR 0075 (the menu bar item, withdrawn; the native-panel fallback).
