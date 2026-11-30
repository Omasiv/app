# 0075: Menu bar item (withdrawn)

- Status: withdrawn (2026-11-30). Nothing of this is in the app.

## Context

With the window closed, the app keeps running on macOS. A menu bar item was meant to show that it was running, the number of cross-posts waiting, and any update ready to restart into.

## What was tried

1. **A native status-item menu** (Wails `SystemTray` with `SetMenu`). The menu opened, but macOS does not draw a status-item menu over a fullscreen window, so it was invisible there.
2. **A popover window** attached to the item, with the status-level window level and fullscreen-auxiliary collection behaviour that Crona's popup uses. It still did not show as wanted in use, so it was removed rather than tuned further.

## Decision

The item is removed. If it comes back, the plan is a small native Swift implementation for macOS (an `NSStatusItem` with an `NSPanel` popover, as Crona does), not Wails' tray. The desktop shell has no cgo today, so that would be a deliberate new build step.

The quit fix that came with this work is kept, since it is independent of the item: a confirmed ⌘Q now quits the app, and a confirmed window close only closes the window (ADR 0073 and the macOS window change).
