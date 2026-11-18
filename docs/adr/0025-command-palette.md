# 0025: A command palette with pluggable sources

- Status: accepted (2026-11-18)

## Context

The redesign (canvas board "Palette") wants a Spotlight-style palette to find entries, run actions and move between places from the keyboard. Screens add their own actions already (ADR 0024); they need to add their own result groups the same way.

## Decision

- `ui/palette` (`@pressroom/palette`): `PaletteProvider` (inside `CommandProvider` and `ThemeProvider`) registers **Open command palette** (`$mod+k`, allowed in text fields) and renders the palette on our Dialog (ADR 0023); no second overlay system.
- A **source** is a result group: `{ id, title, prefix?, items, limit?, emptyQuery? }`, added with `usePaletteSource` while mounted, ranked like command contexts (a later-rendered context wins an id). `items` is a fixed list or an async search; async sources answer after 80 ms and only for the latest query, and a failing one shows nothing while the others still show.
- **Actions** are the registered commands (minus the palette's own), with shortcut hints from `formatKeys`.
- Group order: Entries, Actions, then the other sources by rank. Before typing, only sources with `emptyQuery`.
- Prefixes: `>` shows only actions, `@` only `@` sources (sites).
- Matching: **fuzzysort** 4.0.2 (MIT, no dependencies) on titles; matched letters are highlighted.
- Input is a combobox over a listbox (`aria-activedescendant`); ↑/↓ wrap, ↵ and click run. An item runs after the palette has closed and focus is back (Dialog `onClosed`), so a dialog it opens gets focus.
- The app adds Entries (titles across the current site's collections, read on first search, kept until a sync or site change), Go to (Drafts, Library, Settings) and Sites (`@`).

Options weighed: cmdk (brings a Radix dialog next to Tamagui's, web-only, styled outside the theme) and our own matching (weaker ranking and highlights).

## Consequences

- Shortcuts with `allowInInputs` (save, toggle sidebar) still fire while the palette is open; the others don't, since its input is a text field.
- Body-text search, `#` tags and searching all sites need a search index in core; that's later work.
- Dialog gained `titleHidden`, `width`, `padding` and `onClosed`.
