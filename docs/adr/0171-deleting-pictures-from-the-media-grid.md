# 0171: Pictures are deleted from the grid, several at once, and leave no broken links

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: 0167, point 2 (a forced delete left the notes' links pointing at nothing)
- Related: 0166, 0167, 0170

## Context

ADR 0167 deletes one picture at a time, from its own page. A picture a note used could be deleted, and the note kept a
link to nothing. The grid marks unused pictures but offered no way to clear them, and deleting many meant one page and
one commit each.

## Decision

1. **`library.DeletePictures(links, unlink)` deletes any number of pictures in one commit**, "Delete picture" or
   "Delete N pictures". It replaces `DeletePicture`; the bridge's `NotePictureDelete` becomes `NotePicturesDelete(dataDir,
   linksJSON, unlink)`.
2. **Without `unlink`, a picture a note uses is `inUse` and nothing is deleted.** Clearing unused pictures uses this, so a
   picture that became used since the list was read is not lost.
3. **With `unlink`, the notes' picture lines go in the same commit.** Only Markdown pictures are taken out,
   `![alt](pictures/<name>)` (with `notes/` in the scratchpad, and an optional title). A line left blank goes, with one of
   the blank lines around it, so a paragraph of its own leaves no gap. Every other byte of the note stays as it was
   (rule 4); frontmatter, including `updated`, is not touched. A plain link to the file is not a picture and stays.
4. **In the app, selection follows Apple's apps.** On the Mac, as in Finder and Photos, there is no selection mode: a
   click picks a picture and opens it, Command-click adds or takes one away, Shift-click picks a run, Command-A picks
   all, and Escape or a click on the space around the pictures clears. The selection and the open picture are one:
   one picked picture is open, several show beside the list as a stack with "N Pictures" and Delete, as Finder's
   preview does, and none shows nothing. The Delete key or the context menu ("Delete N Pictures" on a picked one)
   deletes. On the
   iPhone and the iPad, as in Photos, Select in the bar starts selecting: a tap ticks a picture, the title says "N
   Selected", Done (a checkmark) is the only button at the top, and Delete is in the bottom bar. Both have a context
   menu with Delete and a "…" menu with "Delete Unused Pictures". One confirmation, shared with the picture's page, says
   how many of the pictures notes use and that their lines will be taken out.

## Consequences

- No more broken picture links from a delete in the app.
- Deleting a used picture edits notes. A note open in the editor on this device then shows its usual "changed somewhere
  else" choice.
- A picture linked by HTML or a plain link still breaks when deleted.
- Revisit trigger: people want a deleted picture's lines kept, or other link forms removed too.

## Alternatives considered

- **Keep leaving broken links (0167)**: a note would show nothing where a picture was, with no sign why.
- **One commit per picture**: a clean-up of many pictures would flood the history and sync.

## Verification

`TestListAndDeletePictures`, `TestUnlinkingAPictureChangesOnlyItsLines`, `TestDeletingSeveralPicturesIsOneCommit`
(core/library), `TestLibraryPicturesOverTheBridge` (core/bridge), `PicturesToDeleteTests` and
`addingAndDeletingAPictureKeepsTheListCurrent` (OmasivUI).
