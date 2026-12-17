# 0040: Moving entries between collections, and file names from fields

- Status: accepted (tested against a real site with two collections)
- Date: 2026-12-17
- Related: ADR 0037 and 0039 (moves within a collection, bundles), pressroom ADR 0020 (`RenameEntry`, `newEntryPath`)

## Context

A move kept the entry in its collection. Pressroom's rename also takes a collection and a new slug, and names the new
file from the destination collection's pattern. The pattern can use the date and the entry's own fields
(`{fields.title}`), and the slug is made into a file name piece (lower case, dashes).

## Decision

1. **`content.MoveTo(store, snap, src, dst, from, slug, base, now, author)`** moves an entry into another collection, in
   one commit. The new file name comes from the destination's pattern. A bundle keeps its folder shape under the
   destination's folder. The two collections must use the same front matter format; a difference is refused, since a
   file would be written in a format its collection does not read. `content.Move` is the same-collection case and
   shares its checks (`relocate`).
2. **File names follow pressroom's token set:** `{slug}` (slugified), `{year}`, `{month}`, `{day}`, `{hour}`,
   `{minute}`, `{second}` from the current time, and `{fields.name}` or `{name}` from the entry's fields, slugified. A
   field with no value stops the name, with an error naming the field. New entries and moves both use this.
3. **The date is the current time**, as in pressroom's `newEntryPath`, not the entry's own date. A move that should keep
   the date keeps the file name instead, by moving within the collection.

## Consequences

- Links to the moved entry are not rewritten, as before (ADR 0039). The link index (ADR 0041) shows them as broken
  after the move, so they can be found.
- A new entry's name now also comes from fields, so a pattern that used to fail with an unknown token now works, and a
  name with a missing field fails with the field's name.

## Not included

- Moving a page bundle between collections where the destination uses a different file name pattern for bundles. The
  bundle's index file keeps its name and its folder is named from the slug.
- Keeping the entry's date when the destination's pattern uses dates: the current time is used, as pressroom does.

## Verification

`go test ./content -run 'MoveTo|NewEntryName'`: an entry moves from `posts` into `notes`, the new name is the pattern
filled with the year and the title, and the old path shows as pending deletion; a move to a collection with a different
format is refused; a new entry's name comes from its fields and year, and a missing field is refused.
