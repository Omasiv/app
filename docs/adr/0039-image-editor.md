# 0039: An image editor in core, with WebAssembly encoders

Status: accepted

Updated by [ADR 0065](0065-live-canvas-image-editor.md): the browser now renders interactive edits and the core encodes on Save or Use. The live rendering is approximate; it no longer guarantees an encoded preview identical to the saved file.

## Context

People want to convert (JPEG to WebP), crop, resize and put a background behind an image without leaving the app. Go's standard library and `golang.org/x/image` encode JPEG and PNG, and `x/image` decodes WebP, but nothing in pure Go encodes lossy WebP or AVIF. The core must stay cgo-free and OS-free so it builds for mobile (`tools/gomobile-smoke`). Converting a file changes its path, so every entry pointing at it would break.

## Decision

- **Editing lives in `core/media` (`edit.go`)**: `Apply(data, Edit)` runs rotate, flip, crop, resize (never up), canvas padding, background fill, then encodes to JPEG, PNG, WebP or AVIF. It never changes its input. Input is capped at 40 million pixels, and a canvas at 8000 pixels a side. JPEG has no alpha, so what is left goes onto white.
- **WebP and AVIF encode and decode through WebAssembly**: `github.com/gen2brain/webp` v0.6.4 and `github.com/gen2brain/avif` v0.6.0 (both MIT), which run libwebp, libaom and libavif under `github.com/tetratelabs/wazero` v1.12.0 (Apache-2.0). No cgo. The modules compile on first use (`sync.OnceFunc`), not at start-up: WebP costs about 10 ms, AVIF about 1 s, once per run (the AVIF module is 3.4 MB).
- **The API stays small** (`core/api/media_edit.go`, `media_convert.go`): `PreviewImageEdit` returns the result and both sizes without saving; `SaveImageEdit` saves a copy next to the original; `ConvertImage` saves the copy and then starts a draft for each published entry that uses the original, pointing it at the copy.
- **Originals are kept.** A copy takes the original's name with the new extension, or `-edited` when the extension is the same, plus a number if the name is taken. Copies go straight to the publish branch like uploads (ADR 0014); only the entry rewrites are drafts, so nothing changes on the live site until they are published.
- **Rewriting changes only reference text.** References come from image fields, Markdown body images and links, and are matched to the file with `mediaPaths`. Text is replaced only where the reference is not part of a longer path or file name. Entries that already have a draft are skipped and reported, never overwritten.
- **The original is not deleted by converting**, because the live site still uses it until the drafts are published. It can be removed afterwards (`DeleteMedia`).

## Consequences

- The desktop binary grows by about 6.9 MB (22.9 to 29.8 MB, stripped `go build -ldflags "-s -w"` of `desktop`, same frontend, measured 2026-11-20): the two modules and `wazero`.
- The editor works on any platform the core builds for, so the mobile app can reuse it.
- Converting an image used in many entries makes one draft per entry; a combined draft would need a change to how drafts are named.
- Animated GIF and SVG are not editable. GIF keeps only its first frame if decoded, so the UI doesn't offer them.
- Lossy WebP and AVIF output differs from the browser's encoders; previews are made by the core, so what is shown is what is saved.
