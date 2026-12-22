# 0202: The Media settings page

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("start on media"), with the layout of ADR 0201 (rows with drag handles, a sheet per row, Save
  publishes)
- Supersedes: none
- Related: 0014 and 0015 (media targets, object storage), 0192 (the settings pages), 0201 (Collections);
  Pressroom `ui/app/src/settings/MediaSettings.tsx`

## Context

A site's media targets say where pictures and uploads go: a folder in the repository, or an object storage bucket. The
first is the default for new pictures. `schema.WriteMedia` writes them to `omasiv.yml`, changing only its media key,
but no bridge call read or saved them, and the app had no page for them.

## Decision

1. `MediaSettings` returns the schema's source, the targets (those guessed from the site's folders included) as JSON,
   and the default largest width. `SaveMediaSettings(opened, media)` refuses a page the site changed under (stale),
   writes the targets with `WriteMedia` to the `site-files/media` draft, and writes nothing when they are unchanged.
   A target a collection's field names cannot be removed or renamed away: the schema check refuses it.
2. Settings › Media lists the targets: name, where they are stored, and the folder or bucket. The first is marked as
   the default. Rows are reordered with drag handles, added and removed. A row opens a form sheet: name, stored in
   (the repository or object storage), and for the repository its folder and public address; for object storage its
   bucket, public address, endpoint and folder in the bucket (which can use {year} and {month}); and the largest
   width pictures are made at.
3. Save saves and publishes, as the other settings pages do. When the targets come from another config or were guessed,
   the page says that saving writes them to `omasiv.yml`.
4. Which saved storage account an object storage target uses is not chosen here: the core matches an account to a
   target by its endpoint when uploading.

## Consequences

- A site's media is set up on the device.

## Verification

`TestMediaSettingsSaveChangesOnlyTheMediaKey` (core/bridge); `SchemaMediaTests` (OmasivKit); `MediaEditorTests`
(OmasivUI).
