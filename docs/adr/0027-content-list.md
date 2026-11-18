# 0027: The content list: richer rows, UI-side query, repeated single-entry bulk actions

- Status: accepted (2026-11-18)

## Context

The redesign (board S2) wants to find and act on many entries at once: filter by state, tag or date, sort, inspect, select, then tag, move, set a field, delete or publish them.

## Decision

- **Rows carry their data.** `EntrySummary` gains `fields` (the collection's scalar and list values, strings cut at 200 characters, lists at 20 items; never markdown, objects or raw), `words` and `editedAt` (the draft's last save; none for a published entry). `summarise` already parsed every file, so no extra reads. A row with a draft shows the draft's version (what the editor opens), unless the draft deletes or moves the entry.
- **Query in the UI.** `applyQuery` filters (text, state, field, date range) and sorts (date, title, state) the rows in memory; a core query call was left out (nobody needs a query language yet; it comes with all-sites search). 5,000 rows filter in under 100 ms. Filters are remembered per collection while the app is open. Rows are paged ("Show 200 more").
- **Bulk actions repeat the single-entry calls** (`saveDraft`, `renameEntry`, `deleteEntry`), one at a time, in order. Each entry stays its own draft (ADR 0002); nothing is atomic. Every outcome is shown (done, skipped with a reason, failed with the error); entries that failed stay selected. Read-only entries and entries waiting on a delete or move are skipped.
- **Publish N** reviews each draft with the same cards as the publish review (ADR 0026) and publishes them one after the other; a draft behind the published file stops alone, with its reason.
- Selection is cleared when a filter, sort or collection changes. `Esc` clears it; `⌘A` selects the filtered rows (not while a text field or checkbox has focus).

## Left out

- "Last edited" for published entries (per-file git history is too slow for a list), links to / linked from and the description-length rule (S7), single-file drafts in Publish N.
- The board's chrome (sidebar, toolbar): the UI sprint.

## Consequences

- The details panel opens from a per-row Details button; clicking a row still opens the entry.
- The core moves an entry only from the publish branch, so Move on an entry that has a draft is reported as failed with the core's message (publish or discard the draft first). Delete on an entry with a draft is likewise left to the core's answer.
