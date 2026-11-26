# 0065: Live canvas for image editing, core encoding on save

- Status: accepted (2026-11-26); built.
- Extends ADR 0039 and 0049. Supersedes their decision to encode a preview through the core after every edit.

## Context

Encoding a large picture after each crop, rotation or background change makes the editor wait on work that will be thrown away on the next change. AVIF and WebP encoding is particularly expensive. In upload mode, each request also carries the original file as base64. The person needs immediate feedback while adjusting the picture, while the saved file must still use the shared, cgo-free core pipeline.

## Decision

- **Render interactive edits in the page.** `ui/app/src/media/LiveCanvas.tsx` draws the decoded source image with the browser's canvas API. Backgrounds use `fillCss` from `fills.ts`. Changes are scheduled with `requestAnimationFrame`; drawing respects the device pixel ratio.
- **Keep the transformation order aligned with the core.** The pure `geometry()` function calculates rotation, fractional crop, width reduction and canvas fit. Width and canvas fitting never enlarge the picture. The displayed canvas may be larger than the picture, with the background filling the padding. Flip and rotation are applied while drawing.
- **Encode when producing the file.** Saving a stored image calls `SaveImageEdit`, or `ConvertImage` when entry references should be updated. Using an edited upload calls `PreviewImageData` to produce the replacement file. `ImageEditor` retains the existing preview APIs and caches an encoded result against the edit options, but routine control changes make no encoding requests. Loading an original from object storage may still call `PreviewImageEdit` with `original: true`; this retrieves source bytes rather than rendering edits.
- **The core owns the output.** `core/media.Apply` remains authoritative for transformations, gradients, format validation, size limits and encoding. The browser rendering is an interactive approximation, not an encoded preview or a guarantee of the output's byte size. Browser decoding, interpolation and background rendering can differ from the core, especially for mesh gradients and lossy formats.
- **Keep supported source formats by default.** The keep option selects the source format with high quality (92 for lossy output); it does not preserve the original compressed bytes or encoder settings. Unsupported source formats start with keep off. Explicit conversion exposes format, quality and lossless controls.
- **Preserve the existing save model.** Stored originals are kept; edits save a separate copy, optionally making drafts that rewrite entry references. Before-upload edits replace the selected file, with Undo restoring it. Upload processing and held publish-branch writes continue to follow ADR 0014, 0039, 0049 and 0062.

## Consequences

- Editing no longer waits for an encoder or sends a large base64 file on every adjustment. Actual encoding errors and output sizes are known when the file is produced.
- Geometry and rendering exist in both the UI and core. Transformation changes must keep them aligned; pure geometry tests cover crop, rotation, resizing and canvas fitting, while editor tests verify that encoding is deferred until Save or Use.
- The core stays portable and cgo-free. A future mobile editor can provide its own interactive renderer and reuse the same output pipeline.
- A live preview cannot establish compression artifacts or exact output size. Skipping re-encoding for an unchanged image remains separate work.
