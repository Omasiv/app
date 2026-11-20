# 0040: Media dates, bucket deletes and dimensions

Status: accepted

## Context

The Media page wanted "Newest first", removing objects from object storage, and image dimensions. Clones are shallow (ADR 0002, 0003), so git can't say when a repository file was added, and listing every image's header would fetch blobs from the partial clone.

## Decision

- **Dates (`MediaItem.Modified`)**: object storage reports `LastModified` in its listing. A repository file has a date only if this device uploaded, replaced or edited it; the time is kept in `media-times.json` in the data directory (`core/api/media_times.go`). Older files have none and sort last in either direction. Asking the host's API per file was rejected: one request per file, rate limits, GitHub only.
- **Deleting objects**: `DeleteStorageMedia` (`media.S3.Delete`). Keys must match the target's configured prefix pattern and contain no `..`, and the whole batch is checked before anything is deleted. A bucket keeps no history, so the dialog says the delete is permanent. Entries that use the objects are not changed, as with `DeleteMedia`.
- **Dimensions** are read in the interface from the loaded picture, not stored on `MediaItem`.
- **Clone progress**: adding a site uses `AddSiteTracked`. The ring shows the step (validating, cloning, checking, registering) because git reports no byte counts; Cancel aborts the call.

## Consequences

- "Newest" is only partly informative on a repository that was not uploaded through the app; the Modified row is absent for those files.
- Dates are per device and are not synced.
