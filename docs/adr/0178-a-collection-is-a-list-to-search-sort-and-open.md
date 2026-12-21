# 0178: A site's collection is a list to search, sort, filter and open

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0043, 0172

## Context

A site's collection page listed titles and slugs, and nothing opened. The core already gives each entry its title, date,
last edit and draft state (`Entries`), searches titles, text and tags with drafts applied (`Search`), and reads one entry
(`Entry`). Site pages come in rounds; the user chose better lists first, and editing after.

## Decision

1. **A row is the title (else the slug), the date, and the last edit when it is another day**, with a badge: **Draft**
   for a post with an unpublished change, **New** for one that is only a draft, **Deleting** for one a draft deletes.
2. **A row opens the post**, read-only, in the page of ADR 0172: beside the list where the Library splits (the Mac and
   the iPad), else pushed.
3. **Search** uses the core's `Search` for entries, kept to this collection, so it finds words in the text too.
4. **One menu in the bar sorts and filters**: Newest first (by date, the default), Recently edited, Title A–Z; and All,
   Drafts (any unpublished change), Published (not only a draft).
5. **On the open Duo a site's content goes one step at a time, sliding to the left.** The sites list is on the left
   while a site is open; its Collections tab shows the collections on the right. Opening a collection slides them to the
   left panel and puts its posts on the right, with the title and search at the top of the page and the sort menu in
   the rail. A post opens as a page of its own over both panes. **There is only ever one back button**, at the top of
   the rail, and it undoes the last step: the post, then the collection, then the site. Every collection list is plain rows on the page's
   colour.
6. **A list the core cut short says so** at its foot; search still covers the whole collection.
7. **A post's page has no header.** Its title is the first `#` heading of the text (unless the text starts with one),
   so that editing can change it in place; the bar shows no title, so it is not said twice.
8. **Next round, editing**: a post's text in the app's Markdown editor, and its schema's fields in an inspector (a sheet
   on the phone, beside the text on the Mac and the iPad), as the user chose.

## Consequences

- Posts are reachable from their collection, not only from a map.
- No core change.
- Revisit trigger: the schema's list view (`ListView`) is wanted in the app, or sorting needs to live in the core.

## Alternatives considered

- **Filter as segments under the search field**: one more control on the phone; the user chose the menu.

## Verification

`EntryRowTests` (OmasivUI): rows, badges, sort and filter.
