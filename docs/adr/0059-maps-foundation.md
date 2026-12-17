# 0059: Maps, first slice: the map file, and list, get, create and delete

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0054 (the media library and its listing pattern), ADR 0055 (publish-branch commits with a base check).
  In pressroom: `core/maps/mapfile.go`, `core/api/maps.go`.

## Context

A map is a mind map of an author's content: nodes (entries, tags, links, plans) joined by edges, with a scope that says
which content feeds it. In pressroom a map is a folder `maps/<id>/` holding four files: `map.yml` (the author's layer),
`layout.yml` (node positions), `discovered.yml` (edges found by refresh) and `index.md` (a rendered index). A map is drawn
from all four, merged by `maps.Merge`, with node titles read live from the site's content and library.

Most of that depends on layers that do not exist in Omasiv yet: discovery needs the link index (which exists, `links`),
but titles and edges from notes, saved items and the reader do not. The work is therefore split into slices. This ADR
covers the first.

## Decision

1. **The map file is ported as it is** (`core/maps/mapfile.go`): `ParseMap`, `EncodeMap`, `PatchMap`, with the same
   checks (version first, UTC timestamps, 4 MB limit) and the same comment-preserving edits through `datafile` and
   `frontmatter.Plain`.
2. **The scope is narrowed to what Omasiv has:** `Collections`, `Tags` and `Seeds`. Pressroom's per-site scope and its
   notes/saved library scope come with the multi-site and reader slices.
3. **Node and edge kinds are narrowed to what Omasiv has:** nodes `entry`, `tag`, `url`, `plan`; edges `link`, `relation`,
   `tag`, `manual`. `note`, `saved`, `reader` and `note-link` come with the notes and reader slices.
4. **Storage:** a map is `maps/<id>/map.yml` on the publish branch. A create or delete is one `CommitPublished` with the
   caller's base revision, as media writes are (ADR 0055).
5. **The revision is the SHA-256 of `map.yml`.** Pressroom also hashes `layout.yml`; it joins the revision in the layout
   slice.
6. **Operations:**
   - `List` returns valid maps, newest first, and a diagnostic for each folder it cannot read (not an id, missing
     `map.yml`, unsupported version, id not matching the folder). Unsupported maps are listed as diagnostics, not
     maps, so the list is never a read-only view that looks editable.
   - `Get` returns the file's fields. An unsupported version is `readOnly`.
   - `Create` makes `map.yml` only. It refuses an existing folder with `conflict`. The id is 16 random bytes in hex.
   - `Delete` removes the folder's files, and refuses a stale revision (`stale`). It works on maps this build cannot read,
     because it needs only the raw bytes.
7. **Not in this slice:** `layout.yml`, `discovered.yml`, `index.md`, the merged graph, live titles, refresh, the edit
   operations, and export or rendering. Each comes with its slice, and `Create` will write the files that slice defines.

## Consequences

- A map can be created, listed, opened and deleted from the shell. It cannot yet be drawn: `Get` returns the map's own
  fields and nodes, not a merged graph.
- The file format matches pressroom's `map.yml` version 1, so a map made in pressroom reads here, within the narrowed
  scope and kinds. A map with a scope or kind outside Omasiv's is read as-is and shown, not dropped.

## Verification

- `go test ./maps`: the ported map file tests (parse, encode, patch, unsupported version, comments kept); create writes
  `map.yml` in one commit and the list shows it; list diagnoses a malformed folder and an unsupported version; get returns
  the fields and refuses an unsupported version; a delete with a stale revision is refused and removes nothing; a delete
  with the current revision removes the folder; an id with traversal is refused.
- `go test ./bridge -run Maps`: the same through the bridge's JSON shapes.
