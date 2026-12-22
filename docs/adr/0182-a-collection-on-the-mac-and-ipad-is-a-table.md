# 0182: A collection on the Mac and the iPad is a table, with Pressroom's filter bar

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: 0178 (the list rows, sort menu and search on the Mac and the iPad only)
- Related: 0178, 0181, 0183; Pressroom `ui/app/src/content/EntryList.tsx`, `content/list/query.ts`,
  `content/list/FilterBar.tsx`

## Context

Pressroom's desktop entry list is a table: a column for the title (with the file name under it), the state, one column
for each field the collection's view lists (by default its tags), and when it was saved. A header click sorts by that
column and a second click turns it round. Above it a filter bar matches text, states, a date range and field values,
and the header shows the count and New entry. Our core already read each entry's listed field values
(`content.Summary.Fields`) and each collection's view (`schema.ListView`), but the bridge dropped both.

## Decision

1. **The wire carries them.** `EntrySummary.Fields` is a list of `FieldValue{Name, Values}` (values as text, a list
   field's items one each, in the schema's order; wire types hold no maps). `Collection.View` is a `ListView` with
   `Fields`, `Sort`, `Search`, `DefaultSort` and `DefaultOrder`; empty means the default.
2. **The columns follow the collection's settings:** a view that lists columns gets exactly those, in its order, with
   `date` as the post's date. Without one, the `tags` field (else the first list field), then the date when the
   collection has a date or datetime field. Never the title or the state, which have their own columns. A true value
   shows as "yes", false shows nothing.
3. **On the Mac and the iPad the list is a SwiftUI `Table`**: a checkbox, Title (file name under it), State, the columns
   above, and Saved. **A click on a row opens the post; the checkbox selects it**, and a shift-click selects a range from
   the box clicked last, as in Pressroom. Clicking a header sorts by it; the view's `sort` limits which columns may be sorted. The list opens in the
   view's default order, else by title, A to Z.
4. **The filters are the app's header filter menu (ADR 0123), with Pressroom's filters in it.** The window's search
   field matches the title, the slug and the view's search fields. The menu has the states (New, Draft, Published, any
   number of them), a submenu per field with the values the rows use, most used first, and, only for a collection that
   shows a Date column, Any Time, Last 7 Days, Last 30 Days or This Year. There is no standard date field to range over
   otherwise, and a menu can't hold Pressroom's From and To pickers. The icon fills in while a filter is on, and the line
   under the table names the filters with Clear; otherwise it says the order and the folder, and how many posts show.
5. The header shows the collection's name and how many posts it has.

The phone and the open Duo keep their list (ADR 0178), and read the same columns' values when they need them.

## Consequences

- The table is the system's, so column resizing comes with it; its own row selection is not used, so clicks open.
- Pressroom's "Show more" paging and loading skeleton are left out: the table scrolls the whole list, and loading shows
  a spinner.
- `TableColumnForEach` needs macOS 14.4 and iOS 17.4; the app runs on OS 27, and the packages' older floor falls back to
  the list.
- The filtering and sorting rules are shell code mirroring Pressroom's `query.ts`, tested in `EntryQueryTests`.
- Revisit trigger: a site wants to choose its columns in the app (Pressroom's collection settings page).

## Alternatives considered

- **Keep the core's full-text search as the filter**: Pressroom's text filter matches the title, slug and search fields
  at once as you type; the core search stays on the phone and the Duo.

## Verification

`TestEntriesCarryListedFieldsAndCollectionsTheirView`, `TestCollectionsWithoutAViewSendEmptyLists` (core/bridge);
`EntryQueryTests` (OmasivUI).
