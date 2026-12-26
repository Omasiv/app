# 0228: A post's fields point at posts and data records, and its text takes saved items

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose the sheets, the page for several, and the saved item's own page)
- Supersedes: nothing; answers the revisit trigger of 0179 about relations
- Related: 0132, 0179, 0187, 0227

## Context

A `relation` field stores another post's path, and a `ref` field the key of a record in a data file. The app showed both
but could not edit them. Links saved in the Library could not be put in a post, as they could in Pressroom.

## Decision

1. **A sheet chooses the post or record**: a list with a search, posts with their date. A tap uses it and closes the sheet.
   The post itself, and what a list already has, are left out.
2. **A field with one shows its name** with Change and Remove. **A list opens on its own page**, as pictures do (ADR 0227).
3. **A post that is not on the site yet can be chosen, and is marked Draft**; one waiting to be deleted is marked Deleting.
4. **A value that matches nothing stays as written and is marked Missing**, but only when every choice was read.
5. **`DataRecords(file, key)`** reads the records from the publish branch: a mapping, whose keys are the records, or a list
   of strings and of mappings with an `id`, `slug` or `key`. The label is the `name`, `title` or `label`, else the key.
6. **"Saved item…" in the `/` menu, and a bookmark in the phone's writing bar**, open the Library's saved items with a
   search. An item opens its own page: Insert Link, Insert Discussion Link when it has one, and its highlights.
7. **A link goes in the line at the cursor; a highlight goes in as a quote** that ends with the link to its source. Both
   are plain Markdown, with characters that would break them escaped. "Copy as Quote" gets the same escaping.

## Consequences

- Moving or renaming a post does not change the relations that point at it; they show as Missing.
- A data file whose top level is a list, with no key, is not read: the core's data files are mappings.
- A record whose `id` is a number is not offered, since the field stores text.
- Quotes come from highlights only, and notes do not have the saved items yet.

## Alternatives considered

- **A menu in the field**: quicker for a few records, unusable for hundreds of posts.
- **A tap on a saved item inserts its link at once**: one tap less, but the quotes are easy to miss.

## Verification

`TestRecordsOfADataFile`, `TestDataRecordsAreListedAndAMissingFileIsNamed`, `PostChoicesTests`, `SavedCopyTests` and the
editor's `BlockTests`. Not yet checked on a device.
