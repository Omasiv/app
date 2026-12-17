# 0023: The content layer: listing and reading entries over a file system view

- Status: accepted (ported from pressroom's listing and entry reading; tests cover the rules)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0012 (the repo error model), ADR 0020 (the config readers that name the collections),
  ADR 0021 (the schema the listing uses), pressroom ADR 0007 and its content rules

## Context

The app shows a collection as a list of entries and opens one to edit it. Both read the site's files. Pressroom
reads them through an `fs.FS` view of a git revision, so the same code serves the published branch, a draft, and
tests. Core has no such view yet, and it has no code that lists entries or opens one.

Pressroom's content code is also tied to drafts and the sync lock, which live in `core/site` here. Those parts
(draft rows, pending deletes and moves, saves and publishing) need the site layer and come next.

## Decision

1. **`core/repo` gets `FS(rev)`**, a read-only `fs.FS` over a revision, ported from pressroom's gitsync view.
   Listing needs no blobs, so it works on a `blob:none` clone. Opening a file whose blob is missing fails with
   `CodeBlobNotLocal`, and `FetchFile` fetches it. Symlinks and submodules are listed and never opened. Names that
   are not one path part are left out of listings.
2. **`core/content` works on any `fs.FS`.** It has no git or network code. It exposes `CheckPath`, `Slug`,
   `Entries` (listing), `Open` (reading one entry), and `FindCollection` (the schema lookup). Each takes the
   collection's own rules from the schema.
3. **Entry paths are checked before anything is read.** A path must be a Markdown file in the collection's folder,
   or an index file in a folder one level down (a page bundle). Traversal, backslashes, control characters, dotfiles
   and underscore-prefixed names are refused with `CodeNotFound`.
4. **Listings are bounded and sorted.** At most 5,000 entries are read (the last names, which are the newest for
   dated file names), and `Truncated` says when entries were left out. Rows sort by date, newest first, then by
   title. A missing folder is an empty list.
5. **Summaries are cheap.** A row holds the title, date, slug, word count and the listable fields (scalars and
   lists of scalars, cut at 200 characters and 20 items). A file that cannot be parsed is still listed, titled by its
   slug.
6. **Read-only entries say so.** JSON frontmatter and MDX files are opened read-only, with a reason.

## Not in this slice

- Draft rows (`HasDraft`, `EditedAt`), pending deletes and moves, and draft-only entries. They need `core/site`.
- Saving and deleting entries, and the draft names for them (`draftNames`).
- The history of an entry.
- A test that lists a real clone through `repo.FS` inside `core/content`. The repo package tests cover the view.

## Consequences

- Any caller can list and read a collection from a revision or a folder, with the same rules the publish path will use.
- The summary's fields and the list order are the contract the UI will rely on.
- Once `core/site` exposes drafts as `fs.FS`, the draft rows are added by the same listing code, not a second one.

## Verification

- `go test ./repo -run TestFS`: listing before any blob is fetched, the sorted order, `CodeBlobNotLocal` before a
  fetch, symlinks listed but refused, missing paths, unknown revisions, and `fstest.TestFS` over the view.
- `go test ./content`: path rules (pressroom's test), slugs (pressroom's test), listing order and skipped files,
  summary fields and cuts, the newest-kept limit, missing folders, opening entries and their read-only flags, and
  the collection lookup.
