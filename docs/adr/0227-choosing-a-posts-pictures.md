# 0227: A post's pictures are chosen from the site's media, for its text and its fields

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose the sheet, the wide preview and the page for several pictures)
- Supersedes: the file chooser of 0189 and 0215 for a picture in the text
- Related: 0179, 0189, 0215, 0224

## Context

A picture for the text could only be a new file, and a picture field could not be edited in the app. The media library
(ADR 0224) left choosing a file from it for a post for later.

## Decision

1. **One sheet, Choose a picture, serves the text and the fields on every device.** It is the Media page's grid with the
   pictures only: folders, the way back up, and a search by name through every folder. A tap uses the picture and closes
   the sheet.
2. **+ adds a new picture** from the photo library, the camera or a file. It goes in the post's draft (ADR 0189), into the
   folder that is open, and is used at once. The sheet opens in the media target the field names in the site's schema, so
   that is where a new picture goes unless the person opens another folder. `MediaAddToEntry` takes that folder.
3. **A picture the post could lose is dimmed and says why**: one that only another post's draft has, one that this post's
   draft deletes, or one in a bucket with no public address.
4. **A field with one picture shows it wide**, with its name, Change and Remove. An empty one has only Choose Picture.
5. **A list of pictures opens on its own page**, as a list of words does: a row for each, to change, move or remove, and
   Add Picture at the end.
6. **A field keeps the address as it is written.** It is matched to a file by its page address, its path in the site,
   under `static/` or `public/`, or beside the post. One that matches nothing, such as another website's, is shown as text
   and is not asked for from its host.
7. **A picture chosen for the text brings its alt text from the media library**, or else its name's words.

## Consequences

- Pasting and dropping a picture in the text stay as they were: it goes to the site's first media target.
- The Mac and the iPad add one file at a time here; the file chooser took several.
- In a bucket the new picture is stored at once, as ADR 0224 says, and discarding the draft does not remove it.
- A picture in a list of objects is still not edited in the app, as the list is not.

## Alternatives considered

- **The system's file chooser with a separate Media sheet**: two ways to the same end, and a field would need both.
- **A small thumbnail in the field's row**: it saves height, but does not show whether it is the right picture.

## Verification

`PictureFieldTests`, `PostPicturesTests`, `PostFieldTests`, and `TestMediaAddToEntryPutsAPictureInTheOpenFolder` (a folder
outside the target is refused). Not yet checked on a device.
