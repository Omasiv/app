# 0166: Pictures in notes are files beside the notes, named by their bytes

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0072, 0073, 0075, 0133

## Context

A note could link to a picture on the web, but could not hold one of its own. File over App asks that a note's picture be
a file in the Library that any Markdown editor shows, not something only the app can open.

## Decision

1. **A picture is a file in `notes/pictures/`**, named by the first 16 bytes of the SHA-256 of its bytes, in hex, with
   the ending of its kind: `notes/pictures/<32 hex>.png`. The same picture added twice is one file, and a file never
   changes, so two devices cannot clash over one in sync.
2. **A note links to it relatively**, `![](pictures/<name>)`, from its own folder, so Obsidian, GitHub and any editor
   show it. The scratchpad is at the Library's root and writes `notes/pictures/<name>`.
3. **The Library keeps JPEG, PNG, GIF, WebP and AVIF of at most 20 MB**, told by their bytes, not their name. SVG is
   refused, as it can carry script. The app turns any other picture, such as a photo in HEIC, into a JPEG first,
   upright and at most 4096 pixels on its longest side.
4. **Adding one is its own commit**, "Add picture", made before the note's line is written; a picture already there is not
   committed again.
5. **Bytes do not cross the bridge.** `NotePictureAdd` reads a file from a folder the shell names, and `NotePictureFile`
   writes the picture to the shell's cache folder and gives its path. Only links of the form `pictures/<32 hex>.<kind>`
   are read, so a note cannot name another file.
6. **In the app** the editor's bar has "Add a picture": Photos on the iPhone and the iPad, a file on the Mac. Its line goes
   at the cursor as a paragraph of its own. The finished page shows the picture.

## Consequences

- A picture that no note links to any more stays in the Library until it is deleted from the Media list (ADR 0167).
- The editor shows the picture's line, not the picture; the finished page shows it.
- Pasting or dropping a picture into the editor is not in this slice.
- Revisit trigger: the Library grows large with pictures, or a way to remove unlinked ones is wanted.

## Verification

`TestAddAndReadAPicture`, `TestPicturesThatAreRefused` (core/library), `TestNotePicturesOverTheBridge` (core/bridge),
`BlockTests` (OmasivEditor), `NotePictureTests` (OmasivUI).
