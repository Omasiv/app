# 0079: Importing an OPML file into the Reader repository

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0077 (subscriptions live in the Reader repository, whose gap this closes), ADR 0078 (Reader repository sync,
  whose sync wire shapes this renames), ADR 0066 (the Reader's first slice), ADR 0067 (adding sources, whose address rule
  applies), ADR 0011 (the core takes no OS input; the shell owns files).

## Context

A person who already follows feeds has a `subscriptions.opml` from another reader or from an earlier folder. Until now
nothing brings it into the Reader repository, so those feeds are lost to the Reader.

The core never opens files (ADR 0011). The shell lets the person pick a file and passes its contents across the bridge.

## Decision

1. **A one-off import, started by the shell.** The shell reads the picked file and calls `ReaderImportOPML` with its text.
   The core parses it and merges it into the Reader repository. Nothing watches a folder and nothing runs again on its own.
2. **Merge, not replace.** A source whose address is already subscribed is skipped, and the subscription already in the
   repository is kept with its options, title and folder. The import adds only what is new. A second import of the same file
   adds nothing and commits nothing.
3. **One commit.** All the new sources are written as one local commit (ADR 0077). Nothing is pushed here; the sync is ADR 0078.
4. **An invalid address refuses the whole import.** Each address is checked with the address rule for its kind (ADR 0067), and
   one that fails stops the import with `invalid`, naming the address, before anything is written. A file is imported whole or
   not at all.
5. **A file that is not OPML is refused** as `invalid`, before anything is written.
6. **Replies.** The import returns how many sources were added and how many were skipped, as `ReaderImport`.
7. **Sync wire names.** The sync shapes that ADR 0078 reused from the library are renamed to neutral names: `LibrarySyncState`
   becomes `SyncState`, and `LibraryConflict` becomes `SyncConflict`. Their fields are unchanged. This supersedes ADR 0078,
   decision 5, in part: the shapes are shared by the library and the Reader, and no shell calls them yet.

## Consequences

- A person's existing feeds reach the Reader repository with one action, and the result is one commit they can sync later.
- The import keeps the file's folders, titles and options for the sources it adds.
- A shell that imports a file it has already imported gets zero added and no new commit.
- A file with one bad address is refused whole, so the person fixes the file and imports again.

## Not in this slice

- **Choosing which sources to import.** The whole file is imported, minus duplicates.
- **Replacing the Reader's list from a file.** Import merges only.
- **Export.** The repository's file is already an OPML file; export is a copy, not a decision here.
- **Size limits on the file.** A file is taken as the person picked it.
- **Interface.** Picking the file is the shell's work; UI is last.

## Verification

- `go test ./reader -run Merge`: new sources are added; a duplicate of an existing or earlier source is skipped and keeps
  the existing one; an invalid address refuses the merge and leaves the sources unchanged.
- `go test ./subscriptions -run Import`: an import is one commit; a second import of the same file makes none; an invalid
  address and a non-OPML file write nothing.
- `go test ./bridge -run ReaderImport`: the counts come back through the bridge, and the reply codes are `invalid` for a
  bad file and a bad address.
