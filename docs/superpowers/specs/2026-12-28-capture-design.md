# Capture shortcut: design

- Date: 2026-12-28
- ADR: 0261
- Scope: a system-wide key on the Mac that opens a small window for the Scratchpad
- Status: approved by the user (2026-12-28)

## Why

A quick thought reaches the Scratchpad only from inside the app, so writing one down means leaving what one is doing.

## Decided by the user (2026-12-28)

- The Mac's window writes to the Scratchpad only. Links go through the share extension.
- On iPhone and iPad the share extension is the way in, as in the React Native app.
- No key until the user records one.
- Closing the window keeps the text for the next time.

## Approaches

| Approach | Trade-off |
|---|---|
| **A. A floating panel and the system's hotkey call (chosen)** | Shows over any app and leaves it in front; some AppKit code |
| B. A SwiftUI window | Less code; it brings Omasiv forward, which leaves an app that fills the screen (Pressroom ADR 0076) |
| C. An action for the Shortcuts app | No key handling; the user has to set the key up outside Omasiv |

## What the user sees

- **The window**: Cancel, "Scratchpad" and Add above the Scratchpad's editor with its bar. ⌘Return adds and closes, Escape closes.
- **Settings, Capture** (Mac only, under App): the key, with Record or Change, and Clear. A key needs ⌘ or ⌃. A key that can't be had
  is refused with the reason, and the old one stays.
- **No Library yet**: the text waits, as shared items do, and the settings page says so.

## Not in this slice

- Photos and files shared to a site, and a "Save to Omasiv" row in the Actions list. The React Native app has both.
- A Capture action for the Action button, Control Center, Siri and Shortcuts.
- Pictures in the capture window.
