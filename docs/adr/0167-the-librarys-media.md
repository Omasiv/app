# 0167: The Library's media lists its pictures with the notes that use them

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0054, 0057, 0166

## Context

Pictures in notes are files in `notes/pictures/` (ADR 0166), and nothing listed them, said which notes use them, or let
one be removed. A site has a media library for this (ADR 0054); the Library had none.

Object storage for the Library, as sites have it (ADR 0015, pressroom ADR 0015), was considered and left out: the Library
is private and a bucket's public address is not, and keeping the pictures in git is enough for now.

## Decision

1. **`ListPictures` lists the pictures, newest first**, each with when it was committed and the notes, and the
   scratchpad, that link to it. A link is found by the picture's name in a note's text. A note that cannot be read makes
   the list fail, so a picture is never called unused when it may not be.
2. **`DeletePicture` refuses a picture a note links to**, with `inUse` as a site's media delete does, unless forced. A
   forced delete leaves the notes' links pointing at nothing. Deleting is a commit, so the picture stays in the history.
3. **The Library has a fourth list, Media**, beside Links, Notes and Maps: a grid of the pictures, with those no note
   uses marked "Unused". "Add a picture" adds one from Photos or a file. A picture opens large, with the date it was added,
   the notes that use it (each opens its note) and Delete, which says when notes use it.
4. **A note's "Add a picture" chooses from the Library's media first**: a grid of the pictures already kept, and "New
   picture" for another. A picture chosen again is linked again, not copied.
5. **A new picture starts with where it comes from**, as Apple's apps do: a menu of Photo Library, Take Photo (where the
   device has a camera) and Choose File, from the Media list's + and from "New picture". The camera asks for permission
   with the app's camera text.
6. **The pictures stay in git.** No object storage in this slice.

## Consequences

- The cleanup ADR 0166 left open is done by hand from the Media list.
- Listing reads every note's text once, as a site's usage reads every entry, and dates every picture from one walk of
  the history (`repo.FilesAdded`), not one walk per picture. With 100 pictures and 300 notes a listing went from 7.2 s
  to 0.12 s (`BenchmarkListPictures`). It is not cached: a Library many times larger may want the listing kept until
  `notes/` changes.
- Revisit trigger: object storage for the Library, or a list too slow to use.

## Verification

`TestListAndDeletePictures` (core/library), `TestLibraryPicturesOverTheBridge` (core/bridge),
`addingAndDeletingAPictureKeepsTheListCurrent` (OmasivUI).
