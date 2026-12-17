# 0037: Entry history, restore, new entries and moves

- Status: accepted (tested against a real site with a four-commit publish branch)
- Date: 2026-12-17
- Related: ADR 0023 (entries over a file system view), ADR 0024 (drafts, saves and deletes), ADR 0030 (the publish
  branch's partial clone), pressroom ADR 0020 (`entry_ops.go`, `history.go`)

## Context

ADR 0023 and 0024 left three things to come: moves, new entries and an entry's history. Pressroom also restores an
earlier version. Pressroom gets history from the hosting API, because its clones are shallow. The core clones
blob-free (ADR 0004): every commit and tree is local, and only file contents are fetched on demand. So history can
be read from the local commit graph.

## Decision

1. **History is a walk of the publish branch** (`repo.FileHistory`, `site.History`, `content.History`). A commit is
   listed when the file's blob differs from its first parent's, so commits that touch only other files are skipped,
   and the file's creation and removal count. It reads trees only, so it fetches no file content. The limit reports
   whether more exist.
2. **An earlier version is read read-only** (`content.OpenAt`). It takes a full commit id: short ids are refused, so
   the name the shell sends is the one that was read.
3. **Restore writes the old bytes into the entry's draft**, the same way an edit does (`content.Restore`): it uses the
   entry's base and the draft's conflict rules, and it writes nothing when the draft already holds those bytes.
   Publishing the draft makes the restore live.
4. **A new entry is a draft** (`content.New`). Its file name comes from the collection's filename pattern (`{slug}`,
   `{year}`, `{month}`, `{day}`) and must be a path the publish branch and the drafts do not hold. Only YAML
   front matter is written; the other formats are refused for now, rather than written wrong.
5. **A move is one draft** (`content.Move`): the file is written at the new path and removed from the old one in one
   commit. The entry's base must be the one opened, and a page bundle is refused. Links to the entry from other
   entries are not rewritten; the shell can list the entries that link to it later.

## Consequences

- Drafts are local until the site is synced or published. A fresh clone does not see another clone's drafts. The
  shell reads a draft from the site object that made it.
- The history is as long as the publish branch. A large site's history walk on a file that has changed rarely reads
  every commit; the limit bounds the output, not the walk. Measuring that on a real site is part of the clone-size
  check (ADR 0004).
- A draft that moves an entry is shown as a delete and a new file, not as a move (ADR 0024). The old path shows as
  pending deletion, as the tests check.

## Not included

- Duplicating an entry (pressroom's `DuplicateEntry`). It is a new entry from an existing one, and comes with the
  shell's flow for it.
- Moving or restoring a page bundle.
- Rewriting links to a moved entry.
- Formats other than YAML for new entries.
- The shell's history view and the restore button.

## Verification

`go test ./content -run 'History|OpenAt|Restore|NewEntry|Move'` and `go test ./repo`: the history of an entry lists
its three commits in order and skips the commit that touched another file; the limit reports more; an earlier version
opens read-only, and a short id is refused; a restore puts the old body in the draft; a new entry is a draft with its
fields and body, and a taken path is a conflict; a move makes the new path a draft entry and the old one pending
deletion, and a taken target and the same path are refused.
