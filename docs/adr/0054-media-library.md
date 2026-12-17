# 0054: The media library

- Status: accepted (tested on in-memory sites, a fake S3 listing server, and cloned repositories through the bridge)
- Date: 2026-12-17
- Related: ADR 0015 (the S3 client; storage identities are the device's), ADR 0030 (post images), ADR 0040 to 0042
  (links), ADR 0043 (the read API), ADR 0044 (credentials on reads). In pressroom: `core/api/media_library*.go`,
  `media_usage.go`. This is the first of four media slices: library (this), upload and convert (0055), edit and metadata
  (0056), export and delete (0057).

## Context

A site's media lives in two places: files in a repository folder, and objects in an S3 bucket (ADR 0015). The library
lists both, with the drafts that touch them, and the entries that use each one. Authors need that before they can
safely replace or delete a file, so the library is the first slice of the media lifecycle.

## Decision

1. **`core/media` holds the library.** `Library(ctx, snap, identities, query)` returns a page of assets. A repository
   asset is a file under a media target's folder on the publish branch, plus a file a draft touches (added, or deleted
   by the draft). An S3 asset is an object under the target's prefix. Each asset carries its URL as a page refers to it.
2. **Usage is what the site shows now.** An entry's references are its image fields (through objects and lists) and
   the destination of every Markdown link or image in its body. Each reference resolves to the repository file or
   object it names: a public path, a path relative to a bundle's entry, or an S3 public address. A draft's version of an
   entry is used when the draft touches it, and the usage names that draft. This is the basis for deleting safely: a
   file a draft now uses is shown as used.
3. **S3 targets are listed with the device's identity.** The shell passes, for each target it has storage for, the
   endpoint, region and keys (`MediaS3Identity`). The core combines them with the bucket and public address the site's
   configuration names, lists under the target's prefix (up to 50 pages), and keeps nothing. A target with no identity on
   the device is listed as incomplete, with its reason; so is a listing that fails. A failure reason never carries a key.
4. **Two kinds of incompleteness are kept apart.** `incomplete` on the page means usage may be short: an entry could not
   be read, or the entries were truncated. A target's status says whether its listing is complete. A target with no
   storage on this device is a listing gap, not short usage.
5. **Paging is by cursor.** Assets are ordered by ID, and the cursor is the last ID of the previous page. A page holds
   at most 500 (100 by default). Filters: a target, and a kind (image, pdf or file, by the file name's extension).
6. **Sizes are known only when local.** A blob-free clone lists a file before its contents are fetched, so a repository
   file's size is reported only when it is local (`sizeKnown`). The library does not fetch files to measure them.

## Consequences

- A shell can show the library with its usage, the drafts that touch each file, and each S3 target's state, all through
  the bridge (`MediaLibrary`).
- Usage costs a read of every entry in the site, as pressroom's does. Large sites are bounded by the entry listing's
  limit (5,000 entries); a site past it is reported incomplete.
- The S3 keys cross the bridge with each library call, as the S3 client takes them. The core never stores them.

## Not included (later slices, or not at all)

- **Upload, replace and image conversion** (0055).
- **Edit (crop, resize) and per-asset metadata** such as alt text (0056).
- **Export, and deletion** of repository files and S3 objects (0057).
- **Modified times per device** (pressroom keeps them per device), and the PDF thumbnail (0055/0056).
- **Usage from older versions** of an entry. Usage reflects the version the site shows now, not the history.

## Verification

- `go test ./media`: a repository asset with its usage in a field, a body and a list; drafts that add and delete files; a
  draft that changes an entry's usage, with the draft named; cursor paging with no repeats; kind and target filters; an
  S3 listing with its usage through the public address; a target with no identity marked incomplete without short usage;
  refused S3 keys marked incomplete with a reason that carries no key; reference resolution (public paths, query and
  fragment, percent-encoding, external and protocol-relative addresses, bundle-relative files).
- `go test ./bridge -run MediaLibrary`: the library of a cloned site through the bridge, paging, the kind filter, and a
  malformed identity list refused as invalid.
- `go test ./cmd/gen-swift` passes against the regenerated models, which also parse.
