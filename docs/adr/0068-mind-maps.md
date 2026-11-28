# 0068: Mind maps

- Status: accepted (2026-11-27)
- Builds on Library notes (ADR 0067) and the entry link index (ADR 0030).

## Context

M7 adds mind maps: saved, editable graphs over entries from several sites and Library items (notes, saved and Reader items, plain URLs). Connections the app can prove (explicit links, shared tags, relation fields) appear automatically with a stated reason. The author's own nodes, edges, exclusions, annotations and layout must survive every refresh, and a map must stay useful as a plain folder without the app.

## Decision

- Maps live in the Library repository under `maps/<map-id>/`, beside `notes/`. `<map-id>` is random and immutable like note IDs; the title is editable.
- Each map folder holds:
  - `index.md`: readable context (title, purpose, scope in words, links to included notes).
  - `map.yml`: version, id, title, scope, and the author's layer (manual nodes and edges, exclusions, annotations). Edited with the datafile facilities so unrelated bytes survive.
  - `layout.yml`: node positions and view, written by the canvas.
  - `discovered.yml`: generated nodes and edges from the scope, each edge with its reason. Rewritten whole on refresh and never hand-edited.
  - `renders/`: generated SVG and Mermaid on export. Never read back.
- The model is hybrid: the author's layer and discovered state are separate files, merged at read time. Read-time graph is scope nodes plus manual nodes; edges are (discovered minus exclusions) plus manual edges.
- Map YAML keys use camelCase, matching the JSON tags (for example `siteId`), so one name serves both formats.
- Node keys are stable and typed by prefix: `entry:<siteId>:<path>`, `note:<id>`, `saved:<id>`, `reader:<sourceId>:<itemId>`, `url:<normalized>`, `tag:<lowercase>`, `plan:<random id>`. Titles are labels only; each stored node also keeps its last known title so a missing node stays readable.
- Edge identity is `(from, to, kind)`. Kinds are `link`, `note-link`, `relation`, `tag` (discovered) and `manual`. Every discovered edge carries a reason. Tags are one node per tag, not pairwise edges, to avoid dense tangles.
- Refresh recomputes `discovered.yml` only. An annotated edge that discovery no longer finds is kept and shown as "no longer found" until dismissed; unannotated vanished edges disappear. Excluding a discovered edge records its key in `map.yml` so it stays hidden across refreshes.
- Refresh runs on explicit request and when a map opens after a sync or source change. It is local only, and a no-op refresh makes no commit.
- Maps never edit source content. The only content a map owns is its own annotations and `plan:` nodes. Deleting a map never deletes a note, entry or saved item.
- Malformed or unsupported-version maps show a diagnostic and stay unmodified.
- Limitation: Reader items are identified by feed and GUID, so a feed that rewrites GUIDs produces new nodes; the old ones show as missing.

## Consequences

- A map folder is readable and diffable without the app; SVG and Mermaid exports are generated from the merged graph.
- Refresh cannot drop the author's edits, because discovered state lives in its own file.
- Node identity does not depend on titles, so renames of notes and saved items do not break edges. Entries have no stable ID (ADR 0030), so an entry that moves appears as missing and can be re-linked.
- Node count is capped per map (500) with a visible warning, keeping layout and merge bounded.
- The model is pure Go in `core/maps` (no cgo, no OS code), reusable by the mobile core later.
- Patching a list rewrites that list: keys are written alphabetically and comments inside the list are not kept.
- `SaveMapLayout` merges incoming positions over the stored ones, so the positions of nodes that leave the scope persist.
- An annotated edge the author excluded is never shown as "no longer found".

## Export

- Export is an explicit action (`ExportMap`; the toolbox Export menu and two palette commands). It writes `maps/<id>/renders/map.svg` and `map.mmd` in one local Library commit, "Export map". When both outputs equal the stored bytes nothing is committed.
- It never touches `map.yml`, `layout.yml` or `discovered.yml`, so the map revision does not change. Renders are never read back; `DeleteMap` removes them with the folder.
- Rendering is pure Go in `core/maps` (`RenderSVG`, `RenderMermaid`) and deterministic: sorted nodes and edges, fixed number formatting, golden tests. The SVG is static and self-contained (no scripts or external references), draws the app's kind shapes in the light-mode map colours, and labels nodes as the app does (`NodeLabel`, cut at 28 characters).
- Node positions come from `layout.yml`. Core has no force layout, so a node without a saved position is packed into a grid below the placed nodes (sorted by key), and a map with no saved positions is a grid; a warning says so. Mermaid cannot represent positions at all and says so in a header comment; node ids are `n1..` by key order with a `%% n1 = key` comment, so a label can never break the syntax.
- The index.md of a map does not link to the renders.
- Save as: the Export menu also saves a render to any folder through the system save dialog ("Save SVG as…", "Save Mermaid as…"; the two palette commands do the same). `RenderMap` returns the same renders as `ExportMap` and writes nothing, with each format's warnings apart (`svgWarnings`, `mermaidWarnings`). The shell owns the dialog and the path: the desktop-only `platform.ExportSaver.SaveExportAs(suggestedName, kind, data)` opens the native dialog in Go, forces the kind's extension (`.svg`, `.mmd`), refuses other kinds and content over 8 MiB, and replaces the file atomically (a new file is 0644, a replaced one keeps its mode). The webview supplies bytes only and never a path; core has no file-writing call for this. "Export to Library" is the menu item that writes `renders/` into the repository.
- Sync: `renders/` are derived files. If two devices export the same map, the Library conflict screen asks for a whole-file choice and either side is fine; exporting again regenerates them.
- Stacked nodes (several at one saved position) are reported as a warning, and an edge between two of them is drawn as a small loop above the stack instead of being dropped.
