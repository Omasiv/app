# 0039: Entry gaps: duplicate, page bundles in moves and restores, and a shared draft check

- Status: accepted (tested against real sites with multi-commit histories)
- Date: 2026-12-17
- Related: ADR 0037 (history, restore, new entries and moves), ADR 0024 (drafts), pressroom ADR 0020 (`entry_ops.go`),
  pressroom's links feature (`links_entry.go`)

## Context

ADR 0037 left these open: duplicating an entry, moving and restoring page bundles, and rewriting links to a moved
entry. The user has decided that new entries in formats other than YAML are not needed: YAML front matter is the
standard, and other formats stay refused.

Checking pressroom for the link item: pressroom does **not** rewrite links when an entry moves. Its `EntryLinks` lists
the links in and to an entry for the editor's side panel, and that is a separate feature (link scanning and external
link checks). So rewriting is not a gap to port, and the listing is recorded as a new gap below.

## Decision

1. **Duplicate** (`content.Duplicate`). The copy starts from the entry's draft if it has one, and from the publish
   branch otherwise. A pending delete is refused. The copy drops the keys that link the original to its documents and
   posts (`CrossKeys`, as pressroom's `withoutLinks` does), so it becomes a document and posts of its own. A page
   bundle is copied as a folder under the slug. A copy of MDX is refused, as in pressroom. If the schema cannot be
   loaded, the copy is refused rather than copied with its links, since a copy with links would post as the original.
2. **Moves of page bundles** (`content.Move`). The whole folder moves to a new folder under the new slug, with its
   index file keeping its name. A bundle can't move to a plain page path, or a page to a bundle path. Every file in the
   folder is checked for drafts first.
3. **Restores of page bundles** (`content.Restore`). The restore covers the entry's whole folder: files at the revision
   are written back, and files the bundle has since gained are removed. Pressroom restores only the index file; the
   core restores the folder so the bundle is consistent with the revision. A file another draft changes is refused.
4. **Shared helpers.** `content.Snapshot.Touched(p)` replaces the copy of the draft check in the Micropub, dev.to and
   fediverse posting code. `content.CollectionNamed` replaces the collection lookup copied in five packages
   (fediverse, Micropub, dev.to, Bluesky, publish), and `content.LinkField` reads a link's field from an entry, in place
   of the copies in Micropub, dev.to and fediverse.

## Consequences

- Duplicate, bundle moves and bundle restores are available to the shells with the same draft and conflict rules as the
  other entry operations.
- A restore that removes bundle files is a deletion in the draft; publishing makes it live, as for any other draft.

## Not included

- **Link rewriting on move.** Pressroom doesn't do it, and the core doesn't either.
- **Backlinks and outgoing link checks** (pressroom's `EntryLinks`): the list of links into and out of an entry, and
  the external link checks behind it. This is a feature in its own right. It is recorded as a new gap, not built here.
- **Moving an entry to another collection.** Pressroom allows it (`MoveEntry.Collection`); the core's move keeps the
  collection. Recorded as a gap.
- **Non-YAML new entries.** Decided: YAML is the standard.

## Verification

`go test ./content`:
- duplicating an entry with a Micropub link gives a draft copy without the link, body kept, and the original keeps its
  link; a taken slug is a conflict;
- duplicating a bundle copies its folder, photo included;
- moving a bundle moves its folder and shows the old one as pending deletion; a bundle moved to a page path is refused
  (on a fresh clone, since the first move leaves a draft);
- restoring a bundle brings back its photo and its earlier index file, in a draft.

The Micropub, dev.to, fediverse, Bluesky, publish and atproto tests pass after the shared helpers replaced their copies.
