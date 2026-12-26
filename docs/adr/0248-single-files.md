# 0248: Single files of a site are edited in the app

- Status: accepted
- Date: 2026-12-26
- Deciders: the user
- Supersedes: nothing. Adds to ADR 0179 (fields), 0186 (the post's bar) and 0189 (pictures in a draft)
- Related: 0221, 0227, 0228; Pressroom's ADR 0021

## Context

A site has files that are in no collection: an About page, the site's title in its config, the menu's links in a data
file. The core's schema already names them, from `files:` in `omasiv.yml` or from what the generator has, but the app
could not open them.

## Decision

1. **A "Files" section below the collections**: in the sidebar on the Mac and the iPad, and in the Collections tab on the
   phone and the Duo. A site with none has no section. The site's sidebar stays while a file is open.
2. **A page opens as a post does**, with its text and fields. **A data file's fields fill the page**, in the same form. It
   has no text, so it has no details sheet and no text tools.
3. **It saves as a post does**: to a draft as it is typed, `_files/<name>`, live only after Publish. Files that share a path,
   such as two sections of a config, share a draft. History, rename, duplicate, copy, delete and cross-posting are not
   offered. Publishing does not check a file's fields against rules, as those belong to collections.
4. **The fields form edits lists of records**, in posts too. Each record is a row that opens its own fields; records are
   added, removed and moved. A record is called by its title or name, else by the first text in it.
5. **What can't be changed safely is shown and not edited, and says why.** `Entry.locked` names a file's lists and mappings
   that a change would damage. In a data file that is one with comments in it, or one laid out so that it can't be changed
   on its own, such as TOML tables. In a post only the second counts, as before this: a post's list with comments can be
   changed, and may lose them. A file the site does not have yet, or JSON whose formatting can't be kept, opens read-only.
6. **A rewritten value keeps its keys in the order the file has them**, and its dates as they were written. The editor sends
   mappings with no order, and they were written in alphabetical order before. A new JSON record takes the last one's order.
7. **An emptied text or list in a data file keeps its key**, as the site's templates may read it. A post still leaves it out.
8. **The files are fetched before they are listed.** Data files are read to see what is in them, and a clone may not hold
   them yet; without this they would be missing without a word.

## Limits

- A file that is a bare list at its top level is not listed.
- A list that is empty on the site has no records to learn fields from, unless `omasiv.yml` gives them.

## Alternatives considered

- **A tab or a page of its own for files**: one more place to go, for a few files.
- **Losing a data file's comments and saying so**: the rule is that a user's file is not damaged.
- **Making a file that does not exist yet**, as Pressroom does: left out until someone needs it.

## Verification

Core: `datafile`, `frontmatter`, `content/sitefile_test.go` and `bridge/sitefile_test.go`, with golden texts for the order
of keys, dates and records, and a clone without the files' contents. UI: `FieldRecordTests` and `SiteFileDraftTests`. Both
apps build. To be checked by eye on each device.
