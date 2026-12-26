# 0224: A site's media library is a page of the site, and adds and deletes on the published site

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose the place, the look and when changes go live, and that object storage is included)
- Supersedes: none
- Related: 0055, 0133, 0167, 0189, 0202, 0212, 0217, 0220, 0223

## Context

The core lists a site's media with the posts that use each file, and adds, deletes and describes files (ADR 0055). The app
showed none of it: a picture could only be added to a post. Pressroom has a media library. Media targets are set up in
Settings › Media, and the keys of buckets are the storage accounts under Settings › Services (ADR 0202).

## Decision

1. **Media is a row in the site's sidebar** on the Mac and the iPad, and **a fourth tab** on the iPhone and the Duo.
2. **It is the Library's picture grid, with folders.** With one target the page opens in its folder; with several, the
   targets are the first level. A file opens beside the grid on the Mac and a wide iPad page, and as a page of its own
   elsewhere. A post that uses the file opens over the page.
3. **A filter** (images, documents, unused) lists every file below the open folder as one list. Files whose name starts
   with a dot are not shown.
4. **Adding and deleting change the published site at once, after asking.** Both fetch the site first. Deleting names the
   posts that lose the file; when the core refuses because posts use it, or because that is not known, the person is asked
   again with what the core found.
5. **Alt text is saved as a draft** when its field is left, and is published with the site's other changes, where it is
   called "Alt text".
6. **Buckets are listed, shown, added to and deleted from** with the storage account whose endpoint has the target's host
   and port. The keys go to the account's endpoint, never to the one in the site's settings. With several such accounts, the
   first that has keys on this device is used. A bucket without one says so on the page.
7. **Pictures are read through the core**, three at a time, and kept in this device's cache. `media.Export` also reads a
   file that only a draft has, which is where a post's new pictures are.
8. **A page of the core's list holds up to 5000 files.** Each page lists the whole library again, buckets included.

## Consequences

- A picture's thumbnail is made from the whole file, so the first visit to a large folder downloads its pictures.
- A file that only a draft has can't be deleted here. It can once it is published.
- "Unused" means that no post uses the file. A page or the theme might, and the question before deleting says so.
- An object deleted from a bucket can't be brought back; a repository file stays in the site's history.
- Two storage accounts on one endpoint with different rights can pick the wrong keys. Revisit if someone has that.
- SVG files show a symbol, because the system has no reader for them.

## Alternatives considered

- **Add and delete as drafts**: the core writes media to the publish branch (ADR 0055), and a bucket has no drafts.
- **Thumbnails from the live site**: a file is not there until the site is built, and a private site refuses.

Left for later: replacing, converting and cropping a file, its focal point, and choosing a file from here for a post.

## Verification

`core/media` (`TestExportReadsAFileThatOnlyADraftHas`), `MediaShelfTests` (folders, filters, where a file goes, what the
questions say), `StorageModelTests` (which keys a bucket gets) and `SchemaMediaTests` (a refused deletion's posts). Not yet
checked against a real bucket.
