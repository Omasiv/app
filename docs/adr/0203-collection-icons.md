# 0203: A collection's sidebar icon

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("start on the collection icon")
- Supersedes: none
- Related: 0201 (the Collections settings page); Pressroom `ui/app/src/shell/collectionIcon.ts`

## Context

`omasiv.yml` lets a collection name a sidebar icon (`icon:`), and the core reads and writes it, but the app drew every
collection with the same symbol, and nothing chose one.

## Decision

1. The core holds the icon names a collection can choose (`schema.Icons`, Pressroom's set: doc, pen, folder,
   briefcase, note, clock, library, link, person, calendar, book, media, code, quote, tag, feed, site) and the guess
   for one that names none: from the words in its name and label ("projects" is folder, "talks" is calendar), else
   from its fields (dated entries are pen, picture-led ones media, a url field link), else doc. An unknown name is
   ignored and guessed.
2. `Collections` gives each collection its resolved `icon`; `CollectionSchema` gives the names in the order a picker
   shows them. The shells draw each name in their own way (SF Symbols in the app).
3. A collection's page has an Icon picker in Details. Automatic leaves `icon` out of `omasiv.yml`; a chosen one is
   written, and saving publishes it as the page's other changes do.

## Consequences

- The sidebar tells collections apart at a glance, and a site's choice travels with it. The iPad and phone
  collection lists show the same icon beside each name.

## Verification

`TestSidebarIconIsTheNamedOneOrAGuess` (core/schema); `TestCollectionsCarryTheirSidebarIcon`,
`TestCollectionSchemaSaysWhereTheCollectionsComeFrom` (core/bridge); `CollectionIconTests` (OmasivUI).
