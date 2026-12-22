# 0201: The Collections settings page

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (chose a pushed page per collection, a sheet per field, and Save on each page that publishes)
- Supersedes: none
- Related: 0090 and 0094 (saving collections), 0033 (field rules), 0192 (the settings pages), 0196 (saves that publish);
  Pressroom `ui/app/src/settings/Collections.tsx`, `CollectionPage.tsx`, `FieldRules.tsx`

## Context

The core reads a site's collections (`CollectionDefinitions`) and saves an edited list as the `site-files/collections`
draft (`SaveCollections`), checking renames against the settings files that name a collection. The app had no screen
for it. The save compares the list the editor opened with the site's, so the app must hand back every key it read.

## Decision

1. **The page.** Settings › Collections lists the collections: label, folder and number of fields. They can be
   reordered, added and removed (removing keeps the entries' files; only the schema forgets the folder). When the
   collections come from `.pages.yml`, a Decap config or the site's files, the page says that saving writes a new
   `omasiv.yml`, which then takes precedence, and leaves the other file as it is.
2. **A collection's page** is pushed in the content area, with Details (label, name, folder, new file names, page
   address, format), List page (the columns of the entry list) and Fields.
3. **Fields** are rows (label, name, type) that can be reordered, added and removed. A row opens a form sheet with the
   field's name, label, type, required, the type's options (a list's item type, a select's options, an image or
   Markdown field's media folder, a relation's collection, a reference's data file and key, an object's own fields,
   which open the same way) and its rules (at least, at most, pattern, unique, message).
4. **Saving.** The list and each collection's page have Save, which saves the whole list and publishes it at once, as
   the Feed and SEO pages do; a draft that fails to publish waits with Publish and Discard.
5. **The model.** The app keeps every key of a collection and its fields (`SchemaCollection`, `SchemaField` in Kit), and
   sends the reply it opened with back as it came. `CollectionSchema` returns that reply with the schema's source and
   the site's media folder names, and writes nothing.

## Consequences

- Collections are edited on the device, with the core's checks.
- The sidebar icon of a collection, which Pressroom also chose here, is not on the page yet.
- Fixed on the way: `collections.Check` now checks fields against the site's media targets (it had none, so a site
  whose fields name one could never save); an empty list, or a list view with nothing set, counts as none when the
  written `omasiv.yml` is read back; and a write that reads back differently says where (`schema.difference`). The
  app logs each save it sends, and a refused one whole (`com.omasiv`, category `collections`).

## Verification

`TestCollectionSchemaSaysWhereTheCollectionsComeFrom` (core/bridge); `TestCheckKnowsTheSitesMediaTargets`,
`TestCheckDropsAnEmptyListView` (core/collections); `TestWriteOmasivTakesEmptyListsInAViewAsNone`,
`TestDifferenceNamesWhereAWriteReadsBackDifferently` (core/schema); `SchemaCollectionTests` (OmasivKit: every key
survives a decode and encode); `CollectionEditorTests` (OmasivUI).
