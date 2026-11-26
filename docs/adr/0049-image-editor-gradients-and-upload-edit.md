# 0049: Image editor: gradient backgrounds and editing before upload

- Status: accepted (2026-11-21)
- Updated by [ADR 0065](0065-live-canvas-image-editor.md): interactive rendering now stays in the page, with core encoding on Save or Use. This supersedes the per-change preview calls and Original/Result layout described below; the editor now has live editing tabs and a save sheet.

## Context
The image editor redesign (design canvas `IE_*` boards) adds gradient backgrounds, explicit canvas sizes, and the user asked to edit an image before uploading it, so the file that reaches the site is already compressed or converted. Until now the core edited only images already stored (ADR 0039, 0048), and a background was one `#rrggbb`.

## Decision
- **Gradients are rendered by the core** (`core/media/gradient.go`), so the preview is exactly the file that is saved, and AVIF/WebP/JPEG/PNG all work. `media.Edit.Gradient` (kind `linear`, `radial` or `mesh`) replaces `Background`; setting both is an error. Linear takes an angle (CSS convention) and 2 to 8 stops; radial takes stops and a centre (middle, top, corner), reaching the farthest corner; mesh takes four corner colours blended smoothly. It fills transparent areas and canvas padding, like the flat colour.
- **Canvas** is an explicit pixel size (presets: Square, Link card, Wide, Portrait, Story, Banner, or custom up to 8000) instead of a ratio. The core already supported `CanvasW`/`CanvasH`.
- **Edit before upload:** `PreviewImageData(data, edit)` edits bytes that are not stored (no site involved, nothing saved). The Add media dialog shows Edit on each image; "Use edited image" replaces the file in the list (renamed with the new extension), shows "before → after" sizes, and Undo restores the original. Upload then runs unchanged, so the edited file still goes through the normal resize and metadata stripping.
- The editor component serves both cases: a stored image (save a copy, optionally update entries) or a file (replace it in the upload list).

## Consequences
- The in-editor preview calls the core for every change (as before); in file mode the file is sent as base64 each time (limited by the existing upload size cap).
- Mesh uses smoothed bilinear blending, close to but not pixel-identical with the CSS radial-blob swatches in the design.
- Not built from the design yet: the before/after compare slider (the editor still has Original/Result tabs), and the Save sheet (the footer still has Save as a copy / Save and update N entries directly).
