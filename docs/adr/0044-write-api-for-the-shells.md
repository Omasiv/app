# 0044: The write API for the shells: edits, drafts and discard

- Status: accepted (tested against a real partial clone over the in-process git server)
- Date: 2026-12-17
- Related: ADR 0043 (read API; corrected here), ADR 0024 (entries in drafts), ADR 0037 and 0039 (restore, moves,
  duplicates), ADR 0040 (moves between collections), ADR 0010 (typed errors), ADR 0045 (publish and sync, next)

## Context

The shells can now read a site, but cannot change it. Every change an author makes is a draft: a local commit on a
draft branch (ADR 0008). The content layer already does the work (`content.Save`, `New`, `Delete`, `Move`, `MoveTo`,
`Duplicate`, `Restore`) and checks each change against the publish branch and other drafts. What is missing is the
bridge surface and the typed errors the shell needs to handle a refused change.

## Decision

1. **Writes are local.** Each write operation makes a commit on a draft branch and returns. None of them pushes.
   Publishing and syncing push, and need conflict choices, so they are the next slice (ADR 0045).
2. **Operations:** `SaveEntry`, `NewEntry`, `DeleteEntry`, `MoveEntry` (same collection), `MoveEntryTo` (another
   collection), `DuplicateEntry`, `RestoreEntry` and `DiscardDraft`. Each returns a `wire.Saved` (draft name, new tip,
   whether anything changed) as JSON, except discard, which returns no value.
3. **Edits come as JSON.** Fields are a JSON object, deletions a JSON array of names, and a body is changed only when
   `bodySet` is true. A malformed JSON argument is `invalid`, not a panic or a silent no-op.
4. **Authorship is the shell's.** The shell passes the author's name and email. The core stamps the time. It does not
   store them.
5. **Two new typed codes** (in `wire`, so the Swift models carry them):
   - `entryConflict`, with `path` set and `DetailJSON` `{"kind": ...}`. The kinds are `stale` (the entry changed since
     it was opened: reload it), `path` (it changed on the publish branch), `hasDraft` (a draft already changes it:
     publish or discard first) and `pending` (a draft deletes or moves it, so it cannot be edited here).
   - `readOnly`, for an entry that can be read but not edited here (JSON front matter, MDX).
6. **Credentials on every operation (corrects ADR 0043).** ADR 0043 opened the clone without credentials. A blob-free
   clone fetches the files it reads from origin, so reads of a private site failed with `auth`. Every read and write
   now takes a username and a token, as Clone and Fetch do. A public site passes empty strings.
7. **Discard fetches first** (as `site.Discard` does), so it needs credentials too. It removes the origin's draft
   branch as well as the local one.

## Consequences

- A refused change is a value the shell can act on: a stale editor reloads, a conflict with a draft offers publish or
  discard. Nothing is written when a change is refused.
- Every write opens the repository again, as reads do. A shell that writes many fields at once should send one save.
- Drafts stay on this device until the publish slice pushes them. A draft saved here is not on another device until
  sync (ADR 0045).
- Restore needs a revision the shell has from the history of the entry; a history operation is not in this slice.

## Not included

- **Publish, sync, and conflict resolution** with per-path choices (ADR 0045).
- **Entry history** as a bridge operation. `content.History` and `OpenAt` exist; their bridge wrappers come with the
  history screen.
- **Held work** (ADR 0038): Bluesky replies and reactions, and auto posting on publish stay out.

## Verification

`go test ./bridge` (22 tests across the read and write operations), including:

- a saved change reads back as the draft, is listed as a draft, and carries a tip and a base;
- a save on an old base is `entryConflict` with the entry's path and a kind;
- a new entry takes its name from the pattern, a duplicate copies the body, and a delete shows as pending;
- a move renames the entry in its draft;
- a restore brings back an older body after the site moved on and the clone fetched it;
- discard removes the draft, and discarding it again is `noDraft`;
- malformed field JSON is `invalid`;
- a private site refuses a read with no credentials (`auth`) and serves it with them;
- the new codes map from the content errors, and the Swift models still generate and parse.
