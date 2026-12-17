# 0055: Uploading, replacing and converting media

- Status: accepted (tested on repositories and a fake object store, through the bridge)
- Date: 2026-12-17
- Related: ADR 0054 (the library this adds to), ADR 0015 (object storage: conditional creates, device-held keys), ADR 0030
  (post images), ADR 0011 (secrets in the shell's store). In pressroom: ADR 0080 (uploads read from the shell's upload
  folder), `core/media` (process, name, attachment, lfs, exif), `core/api/media_upload.go`, `media_convert.go`.

## Context

The library lists media (ADR 0054). Authors also need to add files, replace them, and change an image's format. Pressroom
does this with a processing pipeline (decode, orient, shrink, re-encode, dropping metadata), a naming rule, and a commit
to the publish branch or to object storage. Converting a format changes the file's address, so the entries that use it
must follow it.

## Decision

1. **Bytes do not cross the bridge.** The shell copies the chosen file into its upload folder, and passes the file's path.
   The bridge reads the file only when its real path (symbolic links followed) is inside that folder. A file outside it,
   a link out of it, a missing folder, or a path that is not a regular file is refused as `invalid`. Files over 20 MB are
   refused before they are read. This is pressroom's ADR 0080 rule.
2. **Images are processed on upload.** JPEG and PNG are turned upright from their EXIF orientation, shrunk to the target's
   maximum width (default 2,000 pixels), and re-encoded, which drops EXIF, XMP, GPS and text. GIF, WebP, AVIF and SVG are
   stored unchanged. Formats are sniffed from the bytes, never the file name. Attachments (PDF, TXT, CSV, ZIP) are
   checked against their extension and stored as they are.
3. **Names do not overwrite.** A file's name is a slug of its original name with the processed extension, and `-2`, `-3`
   and so on when the name is taken on the publish branch or in any draft.
4. **A repository upload is a publish-branch commit,** with the base check every publish write has (`CommitPublished`). A
   file tracked by Git LFS is refused (`lfsRefused`), because the app does not write LFS objects. The `.gitattributes` at
   the root is read after its contents are fetched (a blob-free clone holds them only once fetched).
5. **An object upload is a conditional create.** It is written only if no object has its key (`If-None-Match: *`, ADR 0015).
   When the key exists, the next numbered name is tried, up to 50. The device's endpoint, region and keys come from the
   shell (`MediaS3Identity`); the bucket and public address come from the site. A target in storage with no identity on
   this device is `noStorage`.
6. **Replacement keeps the format.** A repository file is replaced on the publish branch by a file of the same format. A
   different format is `invalid`: the user converts instead. An object in storage is not replaced in place (it is refused
   with a message to upload under a new name); replacing objects is left for a later decision.
7. **Conversion writes a copy and drafts the entries.** Images convert to JPEG (on white, since JPEG has no transparency)
   or PNG. WebP is not writable, and an image already in the target format is refused. The copy is named from the
   original, and the original is kept. Each entry that refers to the image, in a field (at any depth) or in a Markdown
   link or image, gets a draft that refers to the copy. Entries on the publish branch are not changed. The drafts are saved
   through the content layer, with its base check. An entry that already has a draft is not changed: it is reported in
   `Skipped`, so the author can see which entries still refer to the original (as in pressroom).

## Consequences

- The library (ADR 0054) lists the new file, and each draft that converts an entry shows as a usage in the draft.
- Conversion adds one draft per entry that uses the image: the author reviews and publishes them as any other draft.
- Image processing needs `golang.org/x/image` (pure Go, pinned at v0.48.0 as in pressroom). The core stays cgo-free.

## Not included

- **Replacing an object in storage** (refused, see 6).
- **Converting to WebP, AVIF or other formats**: the app cannot write them.
- **Per-target maximum widths beyond the schema's** and the edit operations (crop, resize, frame, gradient), which are the
  next slice (0056).
- **Metadata** (alt text, title) per asset, also 0056.
- **Upload-time renames of an existing file.** The file's name is chosen at upload.

## Verification

- `go test ./media -run "Upload|Replace|Convert|Transcode"`: a shrunk image on the publish branch under a slug name; a free
  name when one is taken; a valid and an invalid PDF, a text file refused as an image, an unknown target, and a folder that
  leaves the media folder; an LFS-tracked folder refused with nothing written; an upload from a stale snapshot refused by the
  base check; a replacement that keeps the format, a different format refused, and a path outside the media folder
  refused; an object upload that creates the object, then a second one that takes the next name, with no device storage
  refused; conversion that keeps the original, drafts the entries with the copy's address, leaves the branch's entries
  unchanged, and refuses WebP and the same format.
- `go test ./bridge -run "MediaUpload|MediaReplace|MediaConvert"`: an upload from the upload folder, a path outside it and a
  link out of it refused, a replacement, a format change refused, and a conversion through a cloned site.
