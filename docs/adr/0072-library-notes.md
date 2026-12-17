# 0072: Notes in the library

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0071 (the library repository), ADR 0002 (git is the sync layer), `docs/philosophy.md` (File over App). In
  pressroom: `core/notes/document.go` and `tags.go` (the document format), `core/api/notes.go` (the operations),
  `core/frontmatter` (YAML frontmatter, identical in Omasiv).

## Context

A note is a short piece of writing kept with the account rather than with a site: a title, tags and a Markdown body. Notes
live in the library repository (ADR 0071), so a note is one file any editor can open, and the library's sync (a later
slice) carries it to the account's other devices.

Pressroom keeps notes as YAML-frontmatter Markdown under `notes/`, named by a random id. That format is what File over App
asks for, so it is carried over unchanged.

## Decision

1. **The format is pressroom's version 1 document**, in `core/notes`: YAML frontmatter with `version`, `id`, `title`, `tags`,
   `created` and `updated` (UTC RFC3339), then the Markdown body. The format's scratchpad fields and extraction fields are
   read and kept, so a document written by another part of the library round-trips, but no operation here writes them.
2. **A note's file is `notes/<id>.md`.** The id is 32 lowercase hex characters from 16 random bytes, and it never changes. A
   file whose `id` differs from its name is a diagnostic, not a note.
3. **Listing shows every file.** Valid notes come newest first; each file that is not a note is a diagnostic with its path
   and the reason. Nothing is hidden.
4. **A note's revision is the SHA-256 of its bytes.** An edit or a delete names the revision it was made against. A different
   revision is `stale`: the note changed since the shell read it.
5. **An unsupported version is read-only.** A note with a later version is shown with `readOnly`, and an edit or delete of it
   is refused. This keeps an older app from rewriting a format it does not understand.
6. **Edits change only the fields given.** The frontmatter bytes that are not changed are left as they were, and `updated` moves
   only when a field actually changes. An edit that changes nothing commits nothing.
7. **Writes are local commits on the library branch.** Each create, edit or delete is one commit on `main` of the library's
   clone. Commits are serialised on the process, so two writes cannot read the same tip. Nothing is pushed here; that is sync.
8. **Reads fetch the note's bytes** when the clone left them out (a partial clone, ADR 0003), so a note reads the same whether
   or not its blob was downloaded.

## Consequences

- Notes are plain Markdown in the library repository, readable without the app, as File over App asks.
- A note written by a later version of the app is visible but not editable here, instead of being corrupted.
- The revision is a content hash, so two devices that made the same change agree on it, and a stale edit is caught without a
  server.

## Not in this slice

- **The scratchpad.** Its operations (`GetScratchpad`, `SaveScratchpad`) and its id are the next slice; the format already
  accepts them.
- **Extracting text from the scratchpad into notes or saved items** (pressroom's `extract.go` and `selection.go`). They belong
  with the scratchpad.
- **Sync** and conflict handling. Two devices that edit the same note will both commit it locally; sync decides how that
  reaches the remote.
- **Notes in the user interface.** UI is last.

## Verification

- `go test ./notes`: pressroom's document tests, including the golden preservation of an existing document.
- `go test ./library`: create, list and get a note; an edit with a stale revision is refused and a matching one changes only
  its fields; an edit that changes nothing leaves the revision; a delete needs the current revision; a file that is not a note
  is a diagnostic; a note with a later version is read-only; ids that are not 32 lowercase hex are refused.
- `go test ./bridge -run Notes`: the same through the bridge, with the reply codes (`notFound`, `stale`, `invalid`).
