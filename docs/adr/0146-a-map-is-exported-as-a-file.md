# 0146: A map is exported as a file

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0062, 0141, 0142, 0145. In pressroom: `useMapExport.ts`

## Context

The core renders a map as an SVG and as a Mermaid diagram (0062), and no screen used it. Most people want a picture. The SVG has colours of its
own, and many apps cannot show one. A map that was never dragged came out as a grid, because the render did not arrange it as the screen does.

## Decision

1. **The map's menu has Export**: a picture, an SVG drawing, a Mermaid diagram, and Copy as Mermaid.
2. **The picture is drawn by the app**, with the code that draws the map on the screen. It is a PNG of the whole map in the palette and scheme
   that show, without the dotted grid and the selection. Its longest side is at most 3000 points, at two pixels a point.
3. **The core's render puts items where the screen shows them**, with `Arrange`, also when they have no saved position.
4. **The file goes where the user says.** The iPhone and iPad show the share sheet, and the Mac asks where to save. The file has the map's name.
5. **Nothing is written to the Library.** `ExportMap`, which commits the renders, stays in the core and is not on the screen: stored renders are
   out of date after the next edit.
6. **The menu is a spinner while the file is made.** The picture is encoded off the main thread, which takes most of the time.

## Consequences

- On a large map the picture leaves out names that have no room, as the screen does. The SVG and the diagram have them.
- The share sheet can save the picture to Photos, so the app says why in `NSPhotoLibraryAddUsageDescription`.
- The App Store build for the Mac may write the files that the user chooses: `files.user-selected.read-write`.

## Verification

`go test ./maps`: the render is the arranged map. `MapTests` in OmasivKit: both renders through the bridge. `MapTests` in OmasivUI: file names, the
size and the colours of the picture, the limit for a large map, and a refusal.
