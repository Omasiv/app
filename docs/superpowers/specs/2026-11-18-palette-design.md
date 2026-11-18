# Command palette (design)

- Date: 2026-11-18
- Milestone: M6 (UI foundations, step 4; on the command registry, ADR 0024, and the components)
- Branch: `m6/palette` (on main)

## Intent

A Spotlight-style palette (canvas board `Palette.dc.html`) to find and do anything from the keyboard. Any context can add result groups the same way it adds commands, without re-implementing the palette.

## Goals

- New package `ui/palette` (`@pressroom/palette`), on `@pressroom/commands` and `@pressroom/components`.
- **`PaletteProvider`** (inside `CommandProvider`): holds the palette's sources, renders the palette, and registers the command **Open command palette** (`$mod+k`, allowInInputs).
- **Sources**: `usePaletteSource(source)` registers a result group while mounted (same lifetime and ranking rules as `useCommands`).
  - `PaletteSource = { id, title, prefix?: "@" | ">", items: PaletteItem[] | ((query: string) => Promise<PaletteItem[]>), limit?: number (default 5), emptyQuery?: boolean }`. `emptyQuery`: shown before anything is typed.
  - `PaletteItem = { id, title, subtitle?, badge?: { state: StateName | "neutral"; label: string }, keys?: string, run(): void }`.
- **Built-in Actions source**: every command from `useCommandList()` except the palette's own, with its shortcut shown through `formatKeys`.
- **Query and prefixes**:
  - Plain text searches every source; groups in order Entries, Actions, Go to (source order), each capped at its `limit`.
  - `>` shows only actions; `@` only sources with prefix `@` (sites).
  - Matching is fuzzy (`fuzzysort` 4.0.2, MIT) on the item title; matched characters are highlighted.
  - Empty query: sources with `emptyQuery` (Actions, Go to), no entries.
  - Async sources: the latest query wins (a slow earlier answer is dropped); a failing source shows nothing, the others still show.
- **Look** (from the board): wide floating panel near the top, big input with a search icon and a scope chip (current site), groups with small headings, rows with icon slot, title with highlights, subtitle, badge and shortcut; selected row filled with the accent; footer hints (`↑↓ move`, `↵ open`, `> actions`, `@ sites`).
- **Keyboard and a11y**: input is a `combobox` controlling a `listbox` of `option`s (`aria-activedescendant`); ↑/↓ move (wrapping), ↵ runs, Escape closes, mouse hover selects, click runs. Running an item closes the palette first, then runs. Focus returns where it was.
- **Wire into the app** (App.tsx):
  - `PaletteProvider` around the shell.
  - **Go to** source: sites (`@`, emptyQuery), and screens (Drafts, Library, Settings) for the current site.
  - **Entries** source for the current site: titles from `listEntries` across its collections, loaded when the palette first opens and cached until sync or site change; badge Draft/Published.
  - Scope chip shows the current site.

## Non-goals

- Body-text search, `#` tags, all-sites search (⌘⇧F): need a core search index; its own piece of work.
- Recent items, ranking by use, nested pages (sub-menus).
- New commands beyond the palette's own.

## Anti-goals

- A second overlay system: the palette uses our Dialog.
- A palette that blocks on a slow source: results appear as sources answer.
- Shortcuts that fire behind the open palette (its context wins; text-field rule applies to its input).

## Constraints

- `fuzzysort` pinned `4.0.2`; `.npmrc` minimum-release-age.
- AGENTS.md rules (no Wails in `ui/*`, no default exports, `src/` by feature, tests in `test/`, DOM only in `src/web/` if needed).
- Tokens only for colours and sizes.

## Approaches (picked: A)

- **A. Own palette on our Dialog + fuzzysort.** One overlay system, themed, mobile-capable; we own the list navigation and combobox ARIA. **Picked by the user.**
- B. cmdk: ready filtering and keyboard nav, but brings a Radix dialog next to Tamagui's, web-only, styled outside the theme.
- C. Own matching too: no package, weaker ranking and highlights.

## Left to the builder

- Icons (none yet: an initial-letter tile for sites, empty slot otherwise).
- Debounce for async sources (short, e.g. 80 ms).
- Exact limits per group.
