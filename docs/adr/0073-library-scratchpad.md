# 0073: The library scratchpad and extraction

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0072 (notes, whose format and write rules the scratchpad shares), ADR 0071 (the library repository), ADR 0002
  (git is the sync layer). In pressroom: `core/api/scratchpad.go` (the operations), `core/notes/extract.go` and
  `selection.go` (the extraction rules), `api/scratchpad_test.go` (the behaviour the port keeps).

## Context

The scratchpad is one ongoing note, `scratchpad.md` at the root of the library, for thinking as it happens. Its text can be
turned into a note: the author selects a passage, and it becomes a note of its own, linked from the scratchpad. That
extraction must be all-or-nothing, and a retry after a lost reply must not make a second note.

## Decision

1. **The scratchpad is a version 1 note document** (ADR 0072) at `scratchpad.md`, with the reserved id `scratchpad` and title
   `Scratchpad`. A library with no scratchpad yet shows an empty one with no revision; the first save names no revision.
2. **Saving checks the revision.** A save names the revision the editor last read. A different revision is `stale`. A save
   that does not change the body commits nothing.
3. **Extraction is one commit.** It writes the new note and the scratchpad with the link appended, together. The note's
   title defaults to "Untitled note". The link is `- [title](notes/<id>.md)`, appended under an "Extracted notes" section
   at the end of the body, which is added when it is missing.
4. **The selection is UTF-16.** Start and end are JavaScript UTF-16 offsets, and a range that splits a surrogate pair is
   `invalid`. The selected text must match the body at that range, so an editor that is out of date is refused, not guessed
   at.
5. **An unclosed code fence is refused.** Extracting from a body whose fence is open would change what the link points into,
   so it is `invalid` and nothing is committed.
6. **An operation id makes extraction retry-safe.** The caller sends a 32-character lowercase hex id. Its digest covers the whole
   request. A retry with the same id and the same request returns the note the first call made. The same id with a different
   request is `conflict`. The new note carries the id and digest, and the scratchpad keeps an HTML-comment marker with them, so
   a replay still conflicts after the note has been deleted.
7. **A rejection is data, not an error, where the caller needs to carry on.** `TryExtract` returns a stale revision, an
   unclosed fence or a bad selection as a rejected attempt with the current scratchpad, because nothing was committed. Any other
   failure is an error, because the commit may or may not have happened, and the caller retries with the same id.
8. **Every write holds the library's write lock** from reading the revision to making the commit, so two writes from this process
   cannot both pass the same check. This extends ADR 0072's note writes, which took the lock only around the commit.

## Consequences

- Extraction either happens completely or not at all, so the scratchpad never links to a note that was not made.
- A retry after a crash or lost reply is safe, and the same id can always be told apart from a new request.
- The markers are visible in the scratchpad's Markdown. They are HTML comments, so they do not render, but they do sit in the file.

## Not in this slice

- **Sync.** The scratchpad and extracted notes are committed locally; sync sends them to the remote and resolves conflicts.
- **Saved items** from the selection. They come with saved items.
- **Interface.** The editor's pause and release on rejection belongs to the shells; UI is last.

## Verification

- `go test ./library -run "Scratchpad|Extraction|Rejected"`: a missing scratchpad reads as empty, and a first save needs no
  revision; a stale save is refused and an unchanged save commits nothing; an extraction makes the note and the link together,
  with the marker; a retry returns the same note; the same id with another request conflicts; a replay after deleting the note
  still conflicts; an unclosed fence commits nothing and returns the current scratchpad; a bad id is refused.
- `go test ./notes`: the UTF-16 selection and the fence and link rules, pressroom's tests ported.
- `go test ./bridge -run Scratchpad`: the same through the bridge, with the reply codes (`stale`, `invalid`).
