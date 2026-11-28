# Map export (M7 phase 4) plan

Spec: `docs/superpowers/specs/2026-11-27-mind-maps-design.md` (Rendering and export), ADR 0068.

Export is an explicit action. It writes `maps/<id>/renders/map.svg` and `maps/<id>/renders/map.mmd`
in one local Library commit, "Export map", and writes nothing when both outputs match what is stored.
It never touches map.yml, layout.yml or discovered.yml, and renders are never read back.

## Tasks

1. `core/maps/export_svg.go`: `RenderSVG(title string, g Graph) (svg []byte, warnings []string)`.
   Static, self-contained, deterministic. Positions from `GraphNode.X/Y`; unplaced nodes get a shelf
   below the placed ones; with no placed node, a grid. `NodeLabel(GraphNode) string` mirrors
   `ui/app/src/maps/nodeLabel.ts`. Goldens in `core/maps/testdata/`.
2. `core/maps/export_mermaid.go`: `RenderMermaid(title string, g Graph) (mmd []byte, warnings []string)`.
   `flowchart LR`, ids `n1..` by sorted key with `%% n1 = key` comments, escaped labels, classDefs.
   Warning above 300 nodes. Goldens.
3. `core/api/maps_export.go`: `ExportMap(id) (MapExport, error)`; one `libraryWrite`, no commit when
   unchanged; `ErrMapReadOnly` for an unsupported map. Tests: first export commits both files, second
   is a no-op, source files and revision unchanged, unsupported refused, malformed untouched, delete
   removes renders. `RenderIndex` does not link the renders (skipped: it would make refresh depend
   on the renders and churn index.md).
4. Bridge: `pnpm bindings`, `ui/bridge` type `MapExport` and `exportMap`, `wails.ts`, fake bridge.
5. UI: toolbox Export menu (SVG, Mermaid, Copy Mermaid), palette commands, toast. Tests via the
   fake bridge. The shell has no save-file dialog, so there is no "Save as".
6. Docs: ADR 0068 Export section, `docs/m7.md`, `docs/foundation.md`, AGENTS.md section 7.
