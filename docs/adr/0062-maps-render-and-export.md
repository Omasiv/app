# 0062: Rendering and exporting a map

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0059 (the map file), ADR 0060 (layout, discovery and the drawn graph), ADR 0061 (editing).
  In pressroom: `core/maps/index.go`, `export_svg.go`, `export_mermaid.go`, `export_label.go`, `core/api/maps_export.go`.

## Context

A map is useful outside the app: as a picture to share, a Mermaid diagram for a README, and an index page that lists its
notes. Pressroom renders these from the drawn graph and stores them with the map.

## Decision

1. **Renders are pure.** `RenderSVG` and `RenderMermaid` take the drawn graph and return the bytes and their warnings. The
   output depends only on the input, so the same map renders the same bytes. The renderers and their golden files are ported
   unchanged except for the import path.
2. **`index.md` is written with the map.** Create, refresh and scope update each write `index.md` in the same commit as
   the map files they change. It holds the title, purpose, the scope in words, and a list of the map's note nodes. This
   changes ADR 0059: a new map now has four files, not three, and ADR 0059's test expectation that `index.md` is absent is
   withdrawn.
3. **Export stores two renders.** `Export` writes `renders/map.svg` and `renders/map.mmd` in one commit, "Export map". It
   writes only the files whose bytes changed, and makes no commit when both match. It never touches `map.yml`,
   `layout.yml` or `discovered.yml`, so the map's revision does not change.
4. **Render without writing.** `RenderOf` draws a map for a copy outside the site. It writes nothing.
5. **Renders from kinds Omasiv does not create yet.** The renderers draw note, saved and reader nodes and the note-link edge
   kind, because a map made elsewhere may hold them. The model reads them, and the renders draw them. Only the add-node op
   refuses them (ADR 0061).
6. **Scope wording.** The index describes the scope as collections and tags: "This map draws from collections posts; tags
   go." An empty scope reads "every collection". Sites, library notes and saved items are not in Omasiv's scope.

## Consequences

- An author can export a map as a diagram and an index page, and the renders stay in step with the map.
- A map that is exported and then edited has stale renders until it is exported again. The export is explicit, so this is
  deliberate.

## Verification

- `go test ./maps`: the SVG and Mermaid goldens match byte for byte; the index is deterministic and links notes; the empty
  map renders; create writes `index.md`.
- `go test ./bridge -run MapRenderAndExport`: a render returns both diagrams without writing; the first export commits
  both files; the second export, with nothing changed, makes no commit.
