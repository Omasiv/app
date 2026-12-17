# 0060: Maps, second slice: layout, discovery and the drawn graph

- Status: accepted
- Date: 2026-12-17
- Supersedes: the statement in ADR 0059 that `Get` returns only the map's own nodes and edges, and that `Create` writes
  only `map.yml`.
- Related: ADR 0059 (the map file and list, get, create, delete), ADR 0054 (the library's usage scan, which reads the same
  content). In pressroom: `core/maps/layout.go`, `discovered.go`, `discover.go`, `merge.go`; `core/api/maps_inputs.go`,
  `maps_refresh.go`, `maps_titles.go`, `maps_edit.go` (`SaveMapLayout`, `UpdateMapScope`).

## Context

A map is drawn from three layers: the author's `map.yml`, the `discovered.yml` that refresh builds from the site, and the
`layout.yml` of node positions. Merging them gives the graph a map shows, with each node's live title. Without these
layers a map is a list of its own nodes.

## Decision

1. **Layout** (`layout.yml`) is ported: `Layout{Version, Positions, View}`, `ParseLayout`, `EncodeLayout`. Positions are
   keyed by node key. `SaveLayout` merges positions (a key the caller does not send keeps its place, so a node out of scope
   or cut by the cap keeps it), replaces the view, requires finite numbers, and checks the revision. A save that changes
   nothing makes no commit. Only `layout.yml` changes.
2. **Discovered** (`discovered.yml`) is ported: `Discovered{Version, InputDigest, Nodes, Edges, Truncated}`, written whole,
   never patched. Nodes sort by key and edges by ID, and no timestamp is written, so the same content gives the same bytes.
3. **Discovery** is ported as a pure function `Discover(scope, inputs)`. The inputs are entries only:
   - An entry is in scope when its collection is in `scope.collections`. An empty list means every collection, as a site
     with no collections named meant in pressroom.
   - Tags and seeds filter as in pressroom. Seeds are always kept.
   - Links and relations come from the link index and the schema's relation fields. Cited external URLs become `url` nodes.
   - The 500-node cap keeps seeds first, then the rest by key, and sets `truncated`.
4. **Merge** is ported as a pure function. A manual node replaces a discovered node with the same key. An excluded edge is
   listed under `excluded`, not drawn. An annotated edge that discovery no longer finds is drawn as `vanished`.
5. **Inputs come from the snapshot,** not from a sync: `links.Scan` for links, `content.Entries` and `content.Open` for
   titles, tags and relations. Drafts are applied, as the site shows them. Every collection is read, so every entry title is
   known: an entry node whose key is absent is `missing`. Pressroom's "scanned site" rule is not needed for one site.
6. **Refresh** rebuilds `discovered.yml` and commits it only if it changed, with the snapshot's base. `index.md` is not
   written: it is rendered in the export slice.
7. **Scope update** writes the new scope to `map.yml` and rebuilds discovery in one commit. Pressroom makes two commits; one
   commit is kept because the scope and the discovery it produces belong together.
8. **Create** writes `map.yml`, an empty `layout.yml`, and the first `discovered.yml`, in one commit.
9. **Revision** is the SHA-256 of `map.yml` and `layout.yml` together, as in pressroom. A save or refresh of the layout
   changes it, so a stale edit is refused.
10. **Get** returns the drawn graph: nodes with their positions, `missing` and `manual` flags, edges with their
    `manual`, `annotated`, `vanished` and `excluded` flags, the excluded list, the view, and the warnings.

## Not in this slice

- `index.md` and export (the render slice).
- The edit operations: adding and removing nodes and edges, exclusions, dismissals, annotations, relinking (the edit slice).
- Notes, saved items and reader items as node sources (their slices), and the note and reader node kinds.

## Consequences

- A map can be drawn: the graph, its positions, and the live titles. Its layout can be saved and its discovery refreshed.
- A refresh reads every entry of the site. On a large site that is the cost of discovery; the cap bounds what is drawn, not
  what is read.

## Verification

- Ported pure tests: layout round trip and finite numbers; discovered sorting and bytes; discovery scope, tags, seeds, cap
  and digest; merge of manual and discovered nodes, exclusions, vanished annotations.
- Store tests: create writes three files in one commit; get draws the graph with live titles and a missing entry;
  save layout merges positions and makes no commit when unchanged; refresh commits only a change; scope update with a stale
  revision is refused; a stale layout save is refused.
