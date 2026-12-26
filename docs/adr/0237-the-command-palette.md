# 0237: ⌘K opens a palette of commands, places and the user's content

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (what it finds, ⌘K and ⇧⌘K, the Mac and the iPad); the details are proposed with the build, for review
- Related: 0213, 0230, 0233, 0236; Pressroom ADR 0025

## Context

Pressroom had a palette for commands, the entries of the open site, places and sites. The menus now have one list of
commands (ADR 0236), the core searches all sites (ADR 0233), and the Library's titles are on the device.

## Decision

1. **The palette finds commands, places, posts on all sites, notes, saved links and maps.** Before anything is typed it shows
   what the page on screen can do, then the other commands and places. A command that can't run now is left out.
2. **Matching.** Commands, places and sites match loosely: "nn" finds New Note. Posts are found by the core's search, in
   titles, text and tags, eight at most. Notes, links and maps have to have every word in their title. What the search for posts
   left out is said at the foot.
3. **`>` shows only commands and `@` only sites**, as in Pressroom. ↑ and ↓ move, Return opens, Escape or a click outside closes.
4. **⌘K is Link while the cursor is in the text, and the palette elsewhere. ⇧⌘K is the palette everywhere.** The menu item
   shows the one that works now. The other place's ⇧⌘K is a hidden button, as a menu item has one key; it is the one exception to
   ADR 0236's rule that keys are only in the list.
5. **It floats near the top of the window on the Mac and the iPad**, also from "Command Palette…" in the Go menu. The iPhone and
   the Duo's phone layout don't have it.
6. **The cursor goes back to the text** when the palette closes, and a format chosen in it applies to what was selected.
7. **Opening something asks first** when the page has unsaved edits (ADR 0213). A post is saved to its draft before
   another opens in its place.

## Consequences

- A new command is in the palette as soon as it is in the list.
- Going to a site's page always closes what was open over it.
- The scratchpad's text, pictures and the Reader's posts are not found.
- Revisit if the titles of notes are not enough: the Library's own search looks in their text.

## Alternatives considered

- **Commands and places only**: opening a post or a note would still mean going to its page first.
- **⌘K always the palette, Link on ⇧⌘K**: ⌘K for a link is the habit from other writing apps.
- **A sheet with a button on the iPhone**: the Sites page has the search, and its bars are full.

## Verification

`CommandPaletteTests` (groups, matching, signs, arrows, the cursor's return, the two keys) and `MenuBoardTests` (no key
twice). Not yet checked on a Mac or an iPad.
