# 0014: Media

- Status: accepted (2026-11-17)

## Decision

**Where images go comes from the site's config.** `schema.Media` is read from `.pages.yml` `media` (a folder, `{input, output}`, or the first of a list), Decap/Sveltia `media_folder`/`public_folder`, or `pressroom.yml` `media` (repo or S3, `maxWidth`). With none, an existing `static|public|assets/images` (or `img`) folder is guessed, and the interface says the folder was guessed.

**Repository images ride in the entry's draft.** `AddMedia` commits the image to the entry's draft, starting one if needed, under the same base rules as `SaveDraft` (stale and path conflicts). Publish ships the entry and its images together; Discard removes both, so no orphan files reach the publish branch.

**A draft can claim a path without changing it.** `gitsync.Change.Touch` adds paths to `Draft-Touched`. An image-only draft claims its entry, so the entry's next save continues that draft instead of starting a second one, and Publish checks the entry for conflicts.

**Images are cleaned in pure Go.** JPEG and PNG are turned upright from EXIF orientation, shrunk to `maxWidth` (default 2400 px, never enlarged) and re-encoded (JPEG quality 85), which drops EXIF, GPS, XMP and text chunks. GIF (animation), SVG, WebP and AVIF are stored unchanged: there is no pure-Go encoder for the last two. Formats are sniffed from bytes, never trusted from names. Inputs over 20 MB are refused. Uses `golang.org/x/image` (BSD-3) for resampling and WebP decoding.

**S3-compatible storage with a hand-written SigV4 PUT.** One signed request, checked against AWS's published example; path-style URLs except on `amazonaws.com`. No AWS SDK: smaller and mobile-safe. Keys are per device, in the keychain (`media-s3:<siteID>`), entered the first time an S3 site uploads; errors never contain keys or signatures. Uploads are immediate and not undone by Discard (an unreferenced object is harmless; deleting needs more permissions). Object names get a full UTC time stamp and random bytes, since objects are never checked for existence (every pasted screenshot is "image.png"). Keys a bucket refuses (403) are asked for again.

**LFS paths are refused.** If `.gitattributes` sends the media folder through Git LFS, `AddMedia` refuses rather than commit raw bytes into an LFS path. LFS upload is later.

**Previews read images through the core.** `GetMedia` maps a page's `src` (under the media output, site-root, or relative to the entry) to a repository path, reads it from the entry's draft or the publish branch, fetching a blob the partial clone left out, and returns images only. External URLs load directly in the interface.

**One write at a time per entry.** Saves and uploads that carry the entry's base run in order and read the base when they start, so several images dropped at once, or a save during an upload, never send a stale base. Publish and discard wait for uploads. A background sync never flags revisions the screen wrote itself.

**Bytes cross the bridge as base64.** Fine for desktop at these sizes; mobile may need a file-path transport.

## Consequences

- An image added to a published entry turns it into a draft; the user publishes as usual.
- The fake bridge mirrors repo media (draft claim, discard removes images) and S3 key prompting.
- Later: LFS upload, WebP/AVIF re-encoding, a media library, S3 cleanup.
