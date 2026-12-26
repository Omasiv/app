# 0251: A post starts from an idea on a map

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose the Map view in the post's sidebar)
- Supersedes: in 0060, that a post missing from what a map read is always "missing"
- Related: 0060, 0142, 0143, 0179, 0185, 0214

## Context

An idea on a map could be connected to notes, links and posts, but writing it meant starting a post elsewhere, and the
idea stayed an idea. Pressroom starts a draft from an idea and keeps the research beside it.

## Decision

1. **An idea's card has "Start post"** when there is a site. A sheet asks for the site and the collection.
2. **The new post opens over the map on every device**, with the idea's title, so Back is the map.
3. **The idea becomes the post when the post's file is made**, at the first thing typed or the first picture. Leaving
   without either makes nothing. The map edit is `draftPlan`: the item gets the post's key and title, and keeps its note,
   lines and place.
4. **The post is saved first.** If the map can't be changed, or the idea is gone from it, the page says so and the post
   stays.
5. **Nothing from the map goes into the post's file**, and nothing in the file refers to the map.
6. **The post's sidebar, and its sheet on the phone and the Duo, have a "Map" view** while the post is on a map: for each
   map, the post's note there, and what it is connected to and why. A note, a saved link or a post opens in a sheet over
   the post, to read; a web address opens in the browser.
7. **A post is "missing" on a map only when the map reads its whole site and did not find it.** A map can now have a post
   of a site outside its scope, or of a collection it does not read, and not finding it there says nothing.

## Consequences

- Opening a post reads every map in the Library, and again when the Library changes. It uses no network. A map that can't
  be read is left out of the view.
- A post of a site outside the map's scope is not found gone when it is deleted.
- Renaming a post does not change its key on a map, as before.

## Alternatives considered

- **Copying the note and the links into the post**: they would be published by mistake.
- **A pane beside the text**: another layout for what the sidebar already does.

## Verification

`core/maps`: the edit and the missing rule. `MapTests`, `PostDraftTests`, `PostPanelTests`: the idea becomes the post, an
idea's title alone makes nothing, and when Map shows. How it looks on each device is the user's check.
