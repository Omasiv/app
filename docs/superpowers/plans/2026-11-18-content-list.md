# Content list with filters and bulk actions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A content list with richer rows, filter chips, sorting, a detail panel, multi-select and bulk Tag / Move / Set field / Delete / Publish N.

**Architecture:** The core adds `fields`, `words` and `editedAt` to each list row (no extra reads). The UI filters and sorts those rows in pure functions, renders the list with chips and a detail panel, and runs bulk actions by repeating the single-entry bridge calls one at a time with per-entry results. Publish N reuses the publish review's cards.

**Tech Stack:** Go (`core/api`), React + Tamagui (`ui/components`), vitest on the fake bridge.

**Spec:** `docs/superpowers/specs/2026-11-18-content-list-design.md`; board `Content.dc.html` (S2) in the Claude Design canvas.

## Global Constraints

- AGENTS.md hard rules apply: API change = `core/api` + `pnpm bindings` + `ui/bridge` + `desktop/frontend/src/bridge/wails.ts` + fake bridge in one change; no new dependencies; no Wails in `ui/*`; no default exports; tests only in `test/` mirroring `src/`.
- Tokens only for colour and size; space tokens are `1 2 2.5 3 4 5 6`.
- `maxEntries` stays 5,000. Row values are cut at 200 characters.
- No bulk action is atomic; each entry stays its own draft.

## Review Focus

- A filter that matches nothing, and a selection that outlives a filter change: the selection is cleared, the bar disappears.
- Bulk action where entry 3 of 10 fails: 1-2 done, 3 reported with its error, 4-10 still run, failed ones stay selected.
- Read-only, pending-delete and pending-move entries in a selection: skipped and listed, never written.
- 5,000 rows: filtering is instant and the list renders a window, not every row.
- Entries with no tags / no date / list fields holding numbers: chips and sort do not throw; the date sort puts missing dates last.
- Tag bulk action when some entries already have the value: no duplicate, reported "already had it".
- Publish N where one draft is behind the published file: that entry stops with the conflict message, the others publish.

---

### Task 1: Core: richer list rows

**Files:** Modify `core/api/content.go` (`EntrySummary`, `listEntries`, `summarise`); Test `core/api/content_test.go` (new cases); then `ui/bridge/src/types/content.ts`, `desktop/frontend/src/bridge/wails.ts` (the `listEntries` mapper), `ui/app/test/support/fakeBridge.ts` (`summary`), `desktop/frontend/bindings` (generated).

**Interfaces:** Produces, on `EntrySummary` (JSON / TS camelCase):
- `Fields map[string]any` (`fields: Record<string, unknown>`): only the collection's schema fields of type string, text, number, boolean, date, datetime, select, image, or list of those; strings cut at 200 characters, lists at 20 items; absent from the file = absent here. Never markdown, object or raw fields.
- `Words int` (`words: number`): `len(strings.Fields(body))`.
- `EditedAt string` (`editedAt?: string`): RFC 3339 time of the draft tip when `HasDraft`, else "".
- A row with a draft (not pending, not draft-only handled as today) reads its title, date, fields and words from the draft's file, so the list shows what the editor opens.

- [ ] **Step 1: Failing tests** in `content_test.go`: `TestListEntriesFields` (the fixture posts expose `tags: [a, b]` as `["a","b"]`, `date`, and no markdown field), `TestListEntriesWords` (body "Hello body." → 2), `TestListEntriesLongValueCut` (a 500-character title field value in `fields` is 200 characters), `TestListEntriesDraftRowReadsDraft` (after `SaveDraft` of a new title and a body change: `title`, `words`, `editedAt` non-empty and parseable, `fields["title"]` is the draft's), `TestListEntriesPublishedRowNoEditedAt`.
- [ ] **Step 2:** `go test ./core/api -run ListEntries` → FAIL.
- [ ] **Step 3:** Implement `summariseEntry(src fs.FS, p string, c schema.Collection) EntrySummary` (wraps `summarise`, adds fields/words) and pass the draft's `fs` when `HasDraft && Pending == ""`; set `EditedAt` from `d.info.When`.
- [ ] **Step 4:** `go test ./core/...`, `go vet ./core/...`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` → ok. Fix any existing test whose title expectation changes (ledger a ruling).
- [ ] **Step 5:** `pnpm bindings`; add the three fields to the TS type, the wails mapper and the fake bridge's `summary` (fields from the entry's schema-declared scalar/list values, words from the body, editedAt from the draft's `updatedAt`); a `fakeBridge.test.ts` case. `pnpm test` → exit 0.
- [ ] **Step 6: Commit** "List entries with their fields, word count and edit time (M6)".

### Task 2: Filter and sort (pure)

**Files:** Create `ui/app/src/content/list/query.ts`, `ui/app/src/content/list/index.ts`; Test `ui/app/test/content/list/query.test.ts`.

**Interfaces:** Produces:
- `type Filters = { text: string; states: Array<"published" | "draft" | "new">; fields: Array<{ name: string; value: string }>; from?: string; to?: string }` and `const noFilters: Filters`.
- `type SortKey = "date" | "title" | "state"`.
- `entryState(e: EntrySummary): "published" | "draft" | "new"` (`draftOnly` → new, `hasDraft` → draft).
- `applyQuery(rows: EntrySummary[], f: Filters, sort: SortKey): EntrySummary[]`: text matches title or slug, case-insensitive; states any-of; each field filter: a list value contains it (case-insensitive) or a scalar equals it; `from`/`to` compare the date's first 10 characters, entries without a date never match a date range; sort date = newest first with missing dates last then title, title = A-Z, state = new, draft, published then date.
- `fieldValues(rows, name): string[]`: distinct values with counts' order (most used first) for the chip picker.

- [ ] **Step 1: Failing tests:** `text matches title and slug`, `states any-of`, `tag chip matches inside a list`, `scalar field equals`, `date range excludes entries with no date`, `sort date puts missing dates last`, `sort state`, `numbers in a list field do not throw`, `5,000 rows filter in under 100 ms`, `fieldValues most used first`.
- [ ] **Step 2:** `pnpm exec vitest run ui/app/test/content/list` → FAIL. **Step 3:** implement. **Step 4:** PASS. **Step 5:** Commit "Filter and sort entry rows (M6)".

### Task 3: The list screen: rows, chips, sort, detail panel

**Files:** Modify `ui/app/src/content/EntryList.tsx`; Create `ui/app/src/content/list/FilterBar.tsx`, `ui/app/src/content/list/EntryRow.tsx`, `ui/app/src/content/list/DetailPanel.tsx`; Test extend `ui/app/test/content/EntryList.test.tsx`.

**Interfaces:** Consumes Task 2. Produces `EntryList` with the same props plus optional `onPublishReview`-free behaviour; filters and sort are kept per `siteId:collection` in a module-level `Map` (survive leaving and returning, not a reload). Rows: title, slug, state badge (`Badge`), date, up to 3 tags (the `tags` field or the first list field), "saved 4 min ago" from `editedAt` (reuse `timeAgo` from `drafts/Drafts`). Chips: State, one per active field filter (`Tag: writing`), Date, `+ Field` (picker of the collection's filterable fields, values from `fieldValues`), each removable; text filter box; sort select (Date, Title, State). Shows the first 200 matching rows with a "Show 200 more" button. The detail panel for the focused row shows its field values, "N words · M min read" (200 words/min), file path, **Open**, and **Review & publish** (opens the existing `PublishReview` for drafts, via a new optional `onReview(draft: DraftRef)` handled inside the list with `bridge.listDrafts` to find the draft).

- [ ] **Step 1: Failing tests:** `filters by a tag chip`, `chips can be removed`, `sort by title`, `remembers its filters when you come back to the collection`, `shows 200 rows and loads more`, `row shows tags and saved time for a draft`, `detail panel shows field values, words and path and Open opens the entry`, `Review & publish opens the review for a draft`, `no matches message`.
- [ ] **Step 2:** FAIL. **Step 3:** implement. **Step 4:** `pnpm test:ui` PASS. **Step 5:** Commit "Filter, sort and inspect entries in the list (M6)".

### Task 4: Selection and the selection bar

**Files:** Create `ui/app/src/content/list/useSelection.ts`, `ui/app/src/content/list/SelectionBar.tsx`; Modify `EntryList.tsx`, `EntryRow.tsx`; Test `ui/app/test/content/list/useSelection.test.ts`, extend `EntryList.test.tsx`.

**Interfaces:** Produces `useSelection(rows: EntrySummary[], resetKey: string): { selected: Set<string>; toggle(path: string, opts?: { range?: boolean }): void; selectAll(): void; clear(): void; has(path: string): boolean }` (paths; the range runs from the last toggled row to this one in `rows` order; `resetKey` changes clear it). `SelectionBar(props: { count: number; onTag(): void; onMove(): void; onSetField(): void; onDelete(): void; onPublish(): void; onClear(): void; busy: boolean })` with the board's buttons ("4 selected", Tag, Move, Set field, Delete, "Publish 4", `esc`). `⌘A` (while the list has focus) selects all filtered rows; `Esc` clears; changing any filter or sort resets the selection.

- [ ] **Step 1: Failing tests:** hook: `toggle adds and removes`, `range selects between`, `selectAll selects every row given`, `resetKey change clears`. List: `checkbox selects a row and the bar shows the count`, `shift-click selects a range`, `Esc clears`, `changing a filter clears the selection`, `bar is absent with nothing selected`, `the bar is a labelled toolbar and every button has a name`.
- [ ] **Step 2:** FAIL. **Step 3:** implement (the `⌘A` and `Esc` shortcuts through `useCommands` in `ui/commands`, not a new keydown listener). **Step 4:** PASS. **Step 5:** Commit "Select entries in the list (M6)".

### Task 5: Bulk actions

**Files:** Create `ui/app/src/content/list/bulk.ts`, `ui/app/src/content/list/BulkDialog.tsx`; Modify `EntryList.tsx`; Test `ui/app/test/content/list/bulk.test.ts`, extend `EntryList.test.tsx`.

**Interfaces:** Produces:
- `type BulkAction = { kind: "tag"; field: string; value: string } | { kind: "set"; field: string; value: string } | { kind: "move"; collection: string } | { kind: "delete" }`.
- `type BulkOutcome = { path: string; title: string; result: "done" | "skipped" | "failed"; detail?: string }`.
- `runBulk(bridge: Bridge, siteId: string, rows: EntrySummary[], action: BulkAction, onProgress: (done: number, total: number) => void): Promise<BulkOutcome[]>`: one entry at a time in the given order. Skips (with a detail) rows with `pending`, read-only entries (`getEntry().readOnly`), and for tag a field that is not a list. Tag adds the value only when absent ("already had it" → skipped); set sends `saveDraft` with the field coerced to the field's type (number, boolean as written; text otherwise); move calls `renameEntry` with the same slug in the target collection; delete calls `deleteEntry`. Each call uses the entry's current `base` from `getEntry`. A thrown error is `failed` with `errorText(e)` and the loop goes on.
- `BulkDialog(props: { rows; action; bridge; siteId; onClose(done: BulkOutcome[]): void })`: asks nothing more for tag/set/move; Delete asks "Delete N entries? Each becomes a draft you publish to delete." first; shows "3 of 10", then a result list (Done / Skipped / Failed with the detail); failed rows stay selected after close.
- The bar's Tag, Move and Set field open a small form dialog first (field picker from the collection's fields, value input, collection select for Move), then the `BulkDialog`.

- [ ] **Step 1: Failing tests** (fake bridge): `tag adds the value to each entry's list and reports done`, `tag skips an entry that already has it`, `set field writes a number as a number`, `move renames into the other collection keeping slugs`, `delete makes delete drafts`, `a failure on one entry is reported and the rest still run`, `read-only and pending entries are skipped, not written` (assert no `saveDraft` call for them), `progress is reported 1..N`; UI: `Tag from the bar updates the rows, and failed rows stay selected`, `Delete asks first`.
- [ ] **Step 2:** FAIL. **Step 3:** implement. **Step 4:** `pnpm test:ui` PASS. **Step 5:** Commit "Bulk tag, set field, move and delete (M6)".

### Task 6: Publish N

**Files:** Create `ui/app/src/content/PublishMany.tsx`; Modify `ui/app/src/content/PublishReview.tsx` (extract the per-entry loading and cards into `ui/app/src/content/review/EntryChange.tsx`: `useEntryChange(bridge, siteId, draft)` returning `{ view, error }` and `EntryChangeCards`), `EntryList.tsx`; Test `ui/app/test/content/PublishMany.test.tsx`; the existing `PublishReview.test.tsx` must keep passing unchanged.

**Interfaces:** Produces `PublishMany(props: { bridge: Bridge; siteId: string; drafts: DraftRef[]; onClose(): void; onPublished(): void })`: title "Publish N changes to {site}"; a collapsed card per draft (kind, title, path, summary); Publish runs `bridge.publish` one at a time, showing a ✓ or the error beside each card; a path conflict or stale draft stops only that entry ("changed on the published site: open it to choose a version"); Close at the end. `⌘↵` confirms. Offline: Publish disabled with the notice, as in `PublishReview`. The list's "Publish N" maps the selected rows with `hasDraft && !pending` to drafts through `bridge.listDrafts`; the others are listed as "no draft to publish" in the dialog.

- [ ] **Step 1: Failing tests:** `lists a card per draft`, `publishes each draft once, in order`, `a behind draft reports its conflict and the others publish`, `entries without a draft are listed as skipped`, `offline disables Publish`, `Cmd+Enter publishes`, `Close after publishing refreshes the list` (the list's `onPublished`).
- [ ] **Step 2:** FAIL. **Step 3:** implement (refactor first, `pnpm test:ui` green before adding `PublishMany`). **Step 4:** PASS. **Step 5:** Commit "Publish several drafts from the list (M6)".

### Task 7: Wire, record, verify

**Files:** Modify `ui/app/src/App.tsx` only if props change; Create `docs/adr/0027-content-list.md`; the next `.handoff/` file.

- [ ] **Step 1:** `pnpm test` → exit 0; `go vet ./core/... ./desktop/...`; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`; `cd desktop/frontend && pnpm exec tsc --noEmit && pnpm exec vite build`.
- [ ] **Step 2:** ADR 0027 (what the rows carry, UI-side query, non-atomic bulk, what waits for S7); handoff naming that the list was not tried by hand.
- [ ] **Step 3: Commit** "Record the content list (ADR 0027)".

## Not in this plan

Links to / linked from and the description-length rule (S7); sorting or showing "last edited" for published entries; a core query call; the board's chrome (UI sprint).

## Self-review

- Spec coverage: richer rows (T1), filters/sort/chips/panel (T2-T3), selection (T4), Tag/Move/Set/Delete (T5), Publish N (T6), ADR/handoff (T7). Detail panel's links and validation are in the spec's non-goals.
- Types: `EntrySummary.fields/words/editedAt`, `Filters`, `SortKey`, `applyQuery`, `useSelection`, `BulkAction`, `BulkOutcome`, `runBulk`, `PublishMany` are spelled the same wherever used.
- Proportion: about 120 lines of tasks for the spec's 70; signatures and test names only.
