# 0205: The phone's post sheet

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (all four views; a toolbar button)
- Supersedes: none
- Related: 0185 (the post's sidebar), 0200 (the Posted view), 0204 (skip and unlink);
  Pressroom `mobile/src/editor/EntryPane.tsx`

## Context

On the Mac and the iPad a post's sidebar switches between its outline, checklist, links and the services it is posted
to. The phone has no sidebar, so none of these could be reached there, the Posted cards included.

## Decision

1. On the phone the post's panel is built and kept up to date as on the other two; only its place differs.
2. A button in the post's bar, beside Fields, opens it in a sheet: the sidebar's own view, with the same switch
   between Outline, Checklist, Links and Posted, as Pressroom's phone opens its entry pane over the editor.
3. Leaving for something else closes the sheet first: choosing a heading (the text moves to it), opening Fields from
   the checklist, opening a linked post, or posting to a service.

## Consequences

- The phone can see a post's outline, checklist and links, and post, skip or unlink from its Posted cards.

## Verification

The iOS and Mac builds; the OmasivUI tests.
