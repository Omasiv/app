# 0057: Exporting and deleting library files

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0054 (the library and the usage it shows), ADR 0055 (upload, the size limit), ADR 0056 (edit and metadata).
  In pressroom: `core/api/media_export.go`, `media_s3_delete.go`, and `DeleteMedia` in `media_upload.go`.

## Context

The lifecycle ends with two things: a copy of a library file saved to the phone, and removing files that are no longer
wanted. Removing a file another entry still uses leaves that entry with a broken image, so deletion needs the usage the
library already computes (ADR 0054).

## Decision

1. **Export returns the whole bytes** of one library file, base64, with its name and type (the type its extension gives,
   else what its bytes sniff as). A repository file is read from the publish branch; an object is read through the
   device's storage for its target. Both are bounded by the upload limit, so anything that can be uploaded can be saved
   back. A path that is not in a media folder, or a key outside the target's folder, is refused.
2. **Repository deletion is one publish-branch commit** that removes the named files. Each path must be in a media folder
   and exist there. Object-storage deletion removes the named keys one at a time, and each key must be inside the target's
   configured folder, with no `..`. A bucket shared with other things cannot lose files the site does not own.
3. **A file that entries use is refused, unless the caller forces the delete.** This goes beyond pressroom, which deletes
   and leaves the warning to the shell. The core computes the uses from the site as it stands, drafts included. A refused
   delete removes nothing and returns code `inUse` with a `MediaInUseDetail` listing each file and its entries, so the shell
   shows what would break. A forced delete goes ahead and leaves those entries as they are, as pressroom does.
4. **If an entry cannot be read, the uses are not known**, so the delete is refused with `usageUnknown` unless forced. A
   silent pass would delete a file that may still be in use.
5. **Both deletes can run in one call** (the repository paths and the object keys); the usage check covers both before
   anything is removed.

## Consequences

- The phone can save a copy of any file the library lists, and remove files with the uses in front of the user.
- A forced delete can leave broken images in entries. That is the user's explicit choice, and the shell shows it.
- Restoring a deleted repository file is a normal revert on the publish branch; a deleted object cannot be restored
  from the app, so the shell's confirmation is the only guard for objects.

## Not included

- **Deleting in a draft.** Removing a file is a publish-branch change, as in pressroom.
- **Undeleting objects**, and any versioning on the bucket.

## Verification

- `go test ./media -run "Delete|Export"`: a refused delete names the entries and removes nothing; a forced delete removes the
  file; an unused pair is removed in one commit; a post is refused as a media file; object keys outside the folder are
  refused; an object in use is `ErrInUse`, an unused one is deleted from the fake store; export returns the whole bytes and
  the type, and refuses a post.
- `go test ./bridge -run "MediaExport|MediaDelete"`: export returns a decodable PNG named `logo.png`; a used file is refused
  with code `inUse` and a detail naming its uses; an unused file is removed from the library.
