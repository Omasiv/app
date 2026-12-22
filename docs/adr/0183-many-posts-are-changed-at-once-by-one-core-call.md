# 0183: Many posts are changed at once by one core call, each in its own draft

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0044, 0182; Pressroom `ui/app/src/content/list/bulk.ts`, `list/BulkFlow.tsx`, `list/SelectionBar.tsx`

## Context

Pressroom's entry list selects rows (checkboxes, shift-click, ⌘A, Esc) and then tags them, moves them, sets a field or
deletes them. Its `runBulk` did this in the UI, one single-entry call per row, skipping a row that could not take the
action and failing only that row on an error. In this app logic belongs in the core.

## Decision

1. **The core has `BulkEntries(action, refs)`.** The action is `tag` (add a value to a list field), `set` (a field to a
   value, read as the field's type: a number, true or false, else text), `move` (into another collection) or `delete`.
2. It works **one entry at a time, in order, each with the single-entry write**, so each entry gets its own draft, and
   it reads the site again before each, so every write starts from the last. Nothing is undone when a later one fails.
3. **An entry that cannot take the action is skipped with a reason** (waiting on a delete or move, read-only, already in
   that collection, already has the tag, not a list, not a number). An error fails that entry only. The reply lists one
   outcome per entry: done, skipped or failed, with the reason or the failure's message and code.
4. **On the Mac and the iPad the table's checkboxes select rows**, and a pill floating at the foot of the table offers
   Select All, Tag, Set Field, Move and Delete for the selection, as Pressroom's selection bar did. It floats so the table
   does not move when it appears. Each opens a short sheet; when it is done the sheet lists what
   was skipped or failed.

Publishing the selection waits for the publishing round, and there is no cross-posting in this app.

## Consequences

- The rules are tested in Go, once, for every shell.
- A bulk change is several drafts, as in Pressroom; publishing them is per draft.
- Revisit trigger: a bulk change of hundreds of posts is slow, since the site is read again for each.

## Alternatives considered

- **Loop in Swift over `saveEntry`, as Pressroom's UI did**: puts write rules in the shell.
- **One draft for the whole bulk change**: the core's drafts are one per entry (ADR 0044).

## Verification

`TestBulkTagAddsToListsAndSkipsTheRest`, `TestBulkSetReadsTheFieldsType`, `TestBulkMoveAndDelete`,
`TestBulkFailsOneEntryNotTheCall`, `TestBulkRefusesABadAction` (core/bridge).
