# Keymap and command registry (design)

- Date: 2026-11-18
- Milestone: M6 (UI foundations, step 3; the command palette builds on it next)
- Branch: `m6/keymap` (on `m6/components`)

## Intent

One place where every keyboard shortcut is registered and handled. Screens and contexts add their own commands while mounted and lose them on unmount. The command palette (next step) lists the same commands, so a shortcut is declared once and its hint is always right.

## Goals

- New package `ui/commands` (`@pressroom/commands`).
- A **command**: `{ id, title, keys?, run, group?, enabled?, allowInInputs? }`. `keys` uses tinykeys syntax (`"$mod+s"`, `"$mod+Shift+k"`; `$mod` = ⌘ on macOS, Ctrl elsewhere).
- **`CommandProvider`**: holds the registry and attaches one `keydown` listener (in `src/web/`).
- **`useCommands(commands, deps?)`**: registers a context's commands for as long as the calling component is mounted. Each call is a context; later-mounted contexts win when two claim the same keys (a dialog over a screen).
- **`useCommandList()`**: the current commands, de-duplicated by id with the winning context's version, for the palette.
- **`formatKeys(keys, platform)`**: `"$mod+Shift+k"` → `⌘⇧K` on macOS, `Ctrl+Shift+K` elsewhere, for hints.
- Rules:
  - A shortcut does nothing while focus is in a text field (`input`, `textarea`, `select`, `contenteditable`, including CodeMirror) unless the command sets `allowInInputs`.
  - A key press already handled (`defaultPrevented`, e.g. by CodeMirror) is left alone.
  - A matched shortcut calls `preventDefault()`.
  - A disabled command (`enabled: false`) doesn't run and doesn't block a lower context's command for the same keys.
- **Migrate** the existing shortcuts:
  - App: Back `$mod+[`, Forward `$mod+]`, Toggle sidebar `$mod+\` (allowInInputs, as today).
  - EntryScreen and FileScreen: Save `$mod+s` (allowInInputs).
  - The editor's `Mod-Shift-k` stays in CodeMirror (editor-local); it is not a global command.

## Non-goals

- The command palette UI (next step).
- User-customisable bindings, chords/sequences beyond what tinykeys gives, a shortcuts help screen.
- New shortcuts beyond the migrated ones.

## Anti-goals

- Two listeners for the same key, or a shortcut defined in two places.
- Shortcuts firing while typing (except ones that must, like save).
- DOM code outside `src/web/`.

## Constraints

- `tinykeys` 4.0.1 (MIT, no dependencies), pinned; respects `.npmrc` minimum-release-age.
- AGENTS.md: no Wails in `ui/*`, no default exports, `src/` by feature, tests in `test/`.
- Behaviour of the migrated shortcuts stays the same; existing tests keep passing.

## Approaches (picked: A)

- **A. Own registry + tinykeys for key matching.** Small registry the palette reads; tinykeys handles `$mod` and layouts. **Picked by the user.**
- B. react-hotkeys-hook: per-component hooks and scopes, but no list of registered keys, so the palette needs a second registry.
- C. Own key matching too: no dependency, but we own modifier and layout quirks.

## Left to the builder

- How contexts are ordered (mount counter is fine).
- Whether `run` may be async (yes; errors are the command's own).
- Where the platform for `formatKeys` comes from (`navigator.platform` in `web/`, passed in elsewhere).
