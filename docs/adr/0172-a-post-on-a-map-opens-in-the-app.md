# 0172: A post on a map opens in the app, to read

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0043, 0141, 0145

## Context

A map shows a site's posts as items with the key `entry:<site>:<path>`. Open went to the post's web address, or did
nothing when it had none, because the app had no page for one post. The core's `Entry` reads a post, but needs its
collection, and a map knows only the path.

## Decision

1. **`content.CollectionOf(collections, path)`** finds the collection whose folder holds a path, the deepest when
   folders nest. **The bridge's `Entry` with an empty collection uses it.** No wire type changes.
2. **A post on a map opens in the app.** `LibraryPlace.post(site, path, address)` opens `SitePostView` where a note or a
   link would open: the post's title (its title field, else the slug), the site's name and the date field, Draft when
   the post has a draft, and its text shown as a note's preview is. "Open on the Web" is in the bar when the post has
   an address.
3. **It is read-only for now.** Editing a post in the app is a later decision.

## Consequences

- Posts open on every device, with no network: the site's clone is read.
- Pictures with paths in the site, and links between posts, do not resolve in the page yet.
- A post whose site was removed from the device shows that it can't be opened.
- Revisit trigger: the user wants to edit a post from here, or site pictures to show.

## Alternatives considered

- **Keep opening the web address**: needs a deployed site, and shows nothing for a draft.
- **Find the collection in Swift**: logic belongs in the core (AGENTS.md section 3).

## Verification

`TestCollectionOfFindsTheFolderThatHoldsAPath` (core/content), `TestEntryReadsTheBodyAndFieldsAsJSON` (core/bridge),
`aPostOpensInTheApp` (OmasivUI `MapTests`).
