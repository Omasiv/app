# 0034: Media library

- Status: accepted (2026-11-19); built.

## Context

M6 item 14 adds a site-level inventory and reusable media components. The image fix in item 5 needs a picker backed by this inventory. Repository uploads already follow the entry's draft. S3 uploads are immediate and use per-device credentials. Git LFS paths are recognised by the upload guard (ADR 0014 and ADR 0015).

## Approaches

- **Reference inventory.** Derive the library from content references. This works with the local clone and existing S3 permissions, but misses assets uploaded or committed before an entry references them.
- **Storage inventory with a reference scan.** Enumerate local Git trees and configured S3 prefixes, then attach usage from content. This finds unreferenced uploads and needs S3 list permission for complete S3 results. Use this approach and fall back to references when listing is unavailable.

## Decision

### Inventory

- `ListMedia` returns a bounded page of assets for a site, with stable identities, source, kind, size when known, and usage. The library supports images, video and other files. Inventory identity uses the site-relative Git path or the configured S3 target and object key. Public URLs and entry-relative URLs are presentation and insertion values.
- Enumerate configured repository media folders and include bundle assets identified by content references. Read the published tree and each draft's touched paths. Include draft-only assets and retain published assets while an unpublished draft deletes them. Carry draft revision context for looking up unpublished files. If different drafts supply different versions of the same path, expose the revision choices so the caller can preview the intended version.
- Use local Git tree entries for enumeration. File size is unknown when the underlying blob is absent. Identify LFS pointers from locally available pointer content and report the declared object size. If a path matches an LFS rule but its blob is missing, report that it is LFS-tracked with pointer status unknown. Inventory does not hydrate large blobs or fetch LFS objects.
- For an enabled S3 target with a bound storage identity, use signed, paginated bucket listing. Limit listing to the static directory prefix before the first templated segment, then match the configured key pattern so past months remain visible. An empty static prefix requires explicit opt-in to bucket-wide listing. The core uses the existing keychain and signing path. Each inventory request reads up to 20 storage pages of up to 100 objects per target. A target that exceeds this budget is marked incomplete.
- When a target is disabled, offline, unbound or denied list permission, return the assets identifiable from content under its configured public URL and prefix. Report the target's inventory as incomplete and give the reason. A target failure leaves other targets usable. A reference-only row records that object existence and size are unknown.

### Usage

Scan Markdown and supported HTML references using the existing extractor and resolver where applicable. Include schema-declared media fields, including those in lists or objects. Resolve references against the source revision and record each entry and whether the reference is published or in a draft. Use **No references found** when the scan completes with zero matches, and expose incomplete scans when content was unreadable or omitted. Templates, generator code and external sites can reference these assets outside the scan's scope. The library offers no deletion action based on usage.

### Metadata and drafts

- Store default alt text and an optional focal point in small per-asset files under `.pressroom/media/`. Name each file with a hash of its canonical asset identity and record the identity inside. Store the focal point as normalized horizontal and vertical coordinates in the range 0–1, measured from the top left. Distinguish an unset alt default from an explicitly empty one.
- Save metadata through a local draft. For a draft-only repository asset, add metadata to that asset's owning draft so the two publish or discard together. For a published repository asset or S3 object, use an asset-scoped metadata draft. Apply the existing stale-base and publish conflict rules. Per-asset files allow independent edits to different assets.
- Use the default alt text when inserting new references. Existing Markdown and frontmatter keep their per-use wording. The focal point is available to library previews and callers. Generators can adopt it through site-specific integration.

### Components and scope

`MediaGrid`, `MediaDetail`, `AltTextEditor` and `FocalPointPicker` provide the library and picker UI. The selector returns an asset identity and a usable reference for the destination entry. Draft-only assets are selectable only when available to that entry's draft, so the picker cannot create a dependency on a separate unpublished draft. The image repair flow and screen wiring are built.

The library covers browsing video and files alongside images. The existing image upload API stays in place. New video and attachment upload, LFS transfers, object deletion, and automatic generator changes remain outside this decision.

## Verification

Use local Git fixtures and an in-process S3 HTTP fixture. Cover partial clones, monorepo roots, LFS size reporting, draft visibility and reference resolution, S3 pagination and fallback, and metadata conflicts and discard. Verify the API through generated Wails bindings, the shared bridge and the fake bridge. Exercise the components for selection, incomplete inventory, editable metadata, and keyboard operation.
