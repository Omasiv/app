# 0046: The history API: earlier versions of an entry

- Status: accepted (tested against a site with two versions of an entry)
- Date: 2026-12-17
- Related: ADR 0037 (entry history, restore), ADR 0044 (restore needs a revision; history was deferred there),
  ADR 0045 (fetch before publish or sync; the same rule applies here)

## Context

Restore (ADR 0044) takes a revision, and the shell gets one from an entry's history. The content layer has `History`
(the publish-branch commits that changed an entry) and `OpenAt` (the entry at one of them, read-only). The bridge did
not expose them, so no shell could list an entry's history or open an earlier version.

## Decision

1. **`EntryHistory(dir, branch, prefix, username, token, collection, path, limit)`** returns the commits that changed
   the entry on the publish branch, newest first, as `wire.History`: each revision's commit id, message, author and
   time, and `more`, which says older changes exist past `limit`. `limit` 0 means no cap.
2. **`EntryAt(dir, branch, prefix, username, token, collection, path, rev)`** opens the entry as it was at `rev`, as a
   read-only `wire.Entry` whose `readOnlyReason` is "an earlier version". `rev` must be the full 40-character commit id
   from a revision; anything else is `invalid`.
3. **The shell fetches before it reads history.** History walks the publish branch as this clone has it, so the shell
   calls `Fetch` first, as it does before publish. The history operations do not fetch the branch themselves.
   Opening an earlier version does fetch that file if this clone never had it, so it needs credentials.
4. **The history covers the publish branch only.** A draft's own changes appear when it is published.

## Consequences

- The shell can list an entry's history, open any revision, and restore one with `RestoreEntry` (ADR 0044).
- History walks the local commit graph, so it is as complete as the last fetch. A shell with a stale clone shows
  older history; it is not wrong, just behind.

## Not included

- **Restoring from a draft's version** and **comparing two revisions**: the editor needs both sides, so they wait for
  the history screen.

## Verification

`go test ./bridge -run 'History|EntryAt'`, against a site where a later commit rewrote an entry:

- history lists both changes newest first, the change first, with the original commit id second, and times and authors;
- a limit of 1 returns one revision and says more exist;
- an earlier version opens with its original body, read-only, from the publish branch, and the current entry is
  unchanged;
- a short revision is `invalid`.
