# 0056: Editing images, and their alt text and focal point

- Status: accepted. The codec decision below is superseded by ADR 0058.
- Date: 2026-12-17
- Related: ADR 0054 (the library the metadata is shown in), ADR 0055 (upload, replace and convert), ADR 0015 (object storage,
  device-held keys), ADR 0011 (secrets in the shell's store). In pressroom: `core/media/edit.go`, `gradient.go`,
  `frame.go` (the edit), `core/api/media_edit.go`, `media_metadata.go` (the metadata).

## Context

Authors crop, rotate, resize, pad and round images, and set each image's alt text and focal point. Pressroom does both in
the core. The edit is pure image work; the metadata is a small record per asset, shown in the library and used when an
image is inserted.

## Decision

1. **The edit is the pressroom edit, ported as it is** (`core/media/edit.go`, `gradient.go`, `frame.go`, with their tests).
   Its steps run in order: rotate, flip, crop, resize (keeping the aspect, never larger than the original), canvas with
   an inset, rounded corners, a background or gradient, then the encode. JPEG, PNG, WebP and AVIF can be written; the limits
   on each option are checked.
2. **A preview saves nothing.** `MediaEditPreview` returns the result as base64 with its size and dimensions.
3. **A saved edit is a new file beside the original,** which is kept. The name is the original's with the new extension; in
   the same format it takes `-edited` before the extension, and a number while the name is taken. A repository edit is a
   publish-branch commit with the base check and the LFS refusal (ADR 0055). An object edit reads the object through the
   device's storage and creates the copy with a conditional create, as an upload does (ADR 0015).
4. **The metadata is kept in a sidecar file** at `.omasiv/media/<sha256 of the asset's ID>.json`, holding the asset's ID,
   its alt text (set or not set; an empty alt is set) and its focal point (set or not set). It is saved in a draft named
   `media/<hash>`, so it is published with the site's other drafts. A save names the base it was read at (the hash of the
   record); a save from an older base is refused as `stale`, and the shell reloads and tries again. A save that changes
   nothing writes nothing.
5. **The library shows the metadata** of the assets on the page (not of the whole library, because a blob-free clone fetches
   each record it reads). A record that cannot be read marks the page incomplete and leaves that asset's metadata empty.
6. **Shapes:** the edit crosses the bridge as `wire.MediaEdit` in JSON, generated into Swift; the preview and the metadata
   have their own shapes in `core/wire`.

## Codec back end (superseded by ADR 0058)

WebP and AVIF are written by `github.com/gen2brain/webp` and `github.com/gen2brain/avif` (the versions pressroom pins). Each
has two back ends. By default each one **first tries a shared library** on the machine (`libwebp`, `libavif`, loaded
with `purego`), and falls back to the WebAssembly build on `wazero`. The shared library is used whenever it is installed.

- On this machine both libraries are installed, so the default build and the tests used the system libraries. Output then
  depends on the codec version the machine has.
- Built with `-tags nodynamic`, both use the WebAssembly build only. The output is the same on every machine, and the
  build loads no system library. The media and bridge tests pass on both paths.

Both are cgo-free. The `purego` package is in the dependency graph, and the core's cgo-free build (`CGO_ENABLED=0 go build
./...`) passes. The WebAssembly modules are large: about 20 MB of AVIF and 4 MB of WebP sources, and `wazero`, about 80 MB of
source. They add to the size of any binary that includes the core.

**Resolved in ADR 0058:** the core is built with `-tags nodynamic,wasm2go`.

## Consequences

- Editing and metadata are available through the bridge; the shell has the editor's inputs and the library's metadata.
- The codecs are built as WebAssembly converted to Go (ADR 0058). This is the main size cost of the media features: the
  iOS device library is 105 MB with it, against 51 MB with wazero. It is kept for now, to avoid run-time code
  generation on iOS; the interpreter alternative is recorded in ADR 0058.

## Not included

- **Editing an object in place** (an edit is always a new object; the original is kept).
- **The image insertion defaults** (which alt and focal the editor inserts into a post): the shell reads them from the
  library; the post-side insertion is not part of this slice.
- **Converting between formats** (ADR 0055) and **replacing** a file (ADR 0055).

## Verification

- `go test ./media` (default and with `-tags nodynamic`): the ported edit, gradient and frame tests, which cover the
  steps, the limits and the encodes; the preview saves nothing; a saved edit keeps the original and takes the `-edited`
  name, then a number; a JPEG copy of an object is a new object beside the original; an edit of a post is refused; metadata
  is saved in a draft and read back, shown in the library with its owner, refused from a stale base, and writes nothing
  when unchanged.
- `go test ./bridge -run "MediaEdit|MediaSave"`: the preview returns a decodable result and saves nothing; a saved edit is
  named `logo-edited.png`; metadata saves to a draft and appears in the library; a save from the empty base after a record
  exists is `stale`.
- `go test ./cmd/gen-swift` passes against the regenerated models, which also parse.
