# 0024: One command registry for shortcuts and the palette

- Status: accepted (2026-11-18)

## Context

Shortcuts were three separate `keydown` listeners (App: back, forward, sidebar; entry and file screens: save), each with its own modifier check. The command palette coming next needs the same actions with their shortcuts, and screens and dialogs need to add actions only while they're open.

## Decision

- `ui/commands` (`@pressroom/commands`) holds a **command registry**: a command is `{ id, title, keys?, run, group?, enabled?, allowInInputs? }`. Shortcuts and the palette read the same list, so a shortcut is declared once.
- Components register commands with `useCommands` while mounted; each call is a **context**. The context registered later wins a shared shortcut or id (a dialog over a screen); a disabled command steps aside for an older one. Effects run children-first, so "later" is React's effect order.
- One `keydown` listener, through **tinykeys** 4.0.1 (MIT), in `src/web/`. `$mod` is resolved by us (⌘ on macOS, Ctrl elsewhere) so matching and `formatKeys` hints agree.
- A shortcut does nothing while focus is in a text field (input, textarea, select, contenteditable, so CodeMirror too) unless the command sets `allowInInputs`; events already handled (`defaultPrevented`, e.g. CodeMirror's own keys) are left alone; matched shortcuts prevent the browser default.
- Editor-local keys (the Reference picker's `Mod-Shift-k`) stay in CodeMirror's keymap.

Options weighed: react-hotkeys-hook (no list of bindings, so the palette would need a second registry) and writing the key matching ourselves (we'd own modifier and layout quirks).

## Consequences

- Back and Forward no longer fire while typing in a field; on Windows and Linux the Windows key no longer acts as the save modifier.
- Screens rendered on their own (tests) need a `CommandProvider` (`renderScreen` in `ui/app/test/support`).
- The palette reads `useCommandList()`; shortcut hints come from `formatKeys(keys, usePlatform())`.
