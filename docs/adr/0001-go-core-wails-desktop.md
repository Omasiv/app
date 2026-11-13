# 0001: Go core, Wails desktop, Expo mobile later

- Status: accepted (2026-11-13)

## Context
One codebase for logic across desktop and mobile; Sid works in Go; mobile is a later phase. Native toolkits (SwiftUI, GTK, React Native macOS, Qt, egui/Flutter) were reviewed: real native widgets cost 2-3 UIs or drop Linux; self-drawing toolkits lose the OS text system too. Rust's git libraries can't push (gitoxide) or partial-clone (libgit2) today.

## Decision
All logic in a Go module (`core/`). Desktop shell is Wails v3 (system webview + native menus). Mobile later is Expo, reaching `core` through gomobile. UI is React + TypeScript, shared via `ui/*`.

## Consequences
- Webview UI on desktop: spend polish effort on the editor (spellcheck, system fonts, native menus/context menus).
- `core` must stay cgo-free and OS-free (CI enforces with `tools/gomobile-smoke`).
- A native SwiftUI shell over the same core remains possible later.
