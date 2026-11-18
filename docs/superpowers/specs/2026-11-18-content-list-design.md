# Content list with filters and bulk actions (design)

- Date: 2026-11-18
- Milestone: M6 (design board S2 "Content list + bulk actions", `Content.dc.html`)
- Branch: `m6/content-list` (from main)
- Next, separately: S7 Health (cheap checks, then the link index); each gets its own design and plan.

## Intent

Writers with hundreds of entries need to find, compare and act on many at once: "everything tagged writing that is still a draft", then tag, move or publish those. Today the list is a title and slug filter with a state badge.

## Goals

- **Richer rows from the core.** `EntrySummary` gains `fields` (the entry's scalar and list front-matter values that the collection's schema declares, long text left out, each value cut at 200 characters), `words` (body word count) and `editedAt` (RFC 3339, only for entries with a draft: the draft tip's time). `summarise` already reads and parses every file, so this adds no reads.
- **Filtering and sorting in the UI** over those rows (no new core query). Chips as in the board: State (Published, Draft, New), and any field (`Tag: writing`: a list field contains the value, a scalar field equals it), Date (from / to), plus the title and slug text filter. "+ Field" picks from the collection's fields. Sort by Date (default, newest first), Title, or State (drafts first). Chips and sort persist per collection while the app is open.
- **Row and detail panel** as in the board: title, slug, state badge, date, tags, edited ("saved 4 min ago" for drafts). A detail panel for the focused entry: field values, word count and reading time, file path, Open, and Review & publish for a draft.
- **Selection and bulk actions.** Checkbox per row, Shift-click range, `⌘A` selects the filtered rows, `Esc` clears. A bar shows "N selected" with **Tag** (add a value to a list field, default `tags`), **Move** (to another collection, keeping slugs), **Set field** (field and value, for scalar fields), **Delete**, **Publish N**. Each action repeats the existing single-entry call for every selected entry (`saveDraft`, `renameEntry`, `deleteEntry`), one at a time, with progress ("3 of 10") and a per-entry result list; entries that fail stay selected so the user can retry. Nothing is atomic, and each entry stays its own draft (ADR 0002).
- **Publish N** opens the publish review (ADR 0026) with one card per draft, and publishes them one at a time; the review shows each result.
- Read-only entries and entries with a pending delete or move are skipped by Tag, Move and Set field, and listed as skipped.

## Non-goals

- Links to / linked from in the detail panel, the "description is 172 characters; limit 160" rule: both come with S7 (link index, validation rules).
- "Last edited" for published entries (needs per-file history from git, which is too slow for a list), and sorting by it.
- A core search or query language, searching body text, all-sites search.
- The board's new sidebar, toolbar and window chrome (the UI sprint).
- Bulk actions as one atomic commit.

## Anti-goals

- A bulk action that leaves the user unsure what happened: every outcome (done, failed, skipped) is shown.
- Reading every entry in full to build the list.
- A bulk action running on entries hidden by a filter the user forgot: the bar always shows the count selected, and changing a filter clears the selection.

## Constraints

AGENTS.md hard rules apply (API change = `core/api`, `pnpm bindings`, bridge, wails.ts, fake bridge in one change; no new dependencies; tests in `test/`; golden tests for any front-matter write, which here are the existing `saveDraft` paths). `ui/*` imports no Wails. Components from `ui/components`; the entry list must keep working on `maxEntries` (5,000) rows (render the visible window only above a few hundred rows).

## Approaches

- **Data:** richer rows with UI-side filtering (picked) over a core query call (more scale, a query language nobody needs yet) and fetching every entry (too slow).
- **Bulk:** the UI repeats the single-entry calls (picked) over one core batch call (atomic, but needs a batching layer in gitsync and a different publish rule).

## Left to the builder

Row component structure, column widths and truncation, the chip pickers' look, keyboard handling inside the list (↑/↓ moves focus, Space toggles selection), virtual list approach, copy of the progress and result messages, how persisted chips are stored in memory.
