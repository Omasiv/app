# 0243: A post links to files, a picture is edited before it is added, and a PDF shows its first page

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose the file sheet, Edit First in both places, and no focal point)
- Supersedes: nothing; answers "editing a picture before it is added", left for later by 0235
- Related: 0224, 0227, 0228, 0235; Pressroom's ADRs 0046, 0047, 0049 and 0088

## Context

A PDF, text, CSV or ZIP file could be added to the site's media, but not to a post. A new picture could only be edited after
it was on the site. A PDF was a symbol in the grid. Pressroom did all three.

## Decision

1. **"File…" in the `/` menu, and a paperclip in the phone's writing bar**, open the picture sheet with the site's files. A
   file that is chosen goes in the line at the cursor as a link, whose words are the file's name.
2. **A new file goes in the post's draft**, as a new picture does (ADR 0227), and is published with the post. In a bucket it
   is stored at once.
3. **A new picture asks Add, Edit First… or Cancel**, in Media and in a post's sheet. Edit First opens the picture editor,
   whose Add adds the edited picture. In a post's sheet, a file or a picture that can't be edited is added with no question.
   Pasted and dropped pictures still go straight in.
4. **`MediaApplyEdit(data, edit)`** gives an edited picture's bytes. It reads and saves nothing.
5. **An AVIF picture is added as it is.** It was made into a JPEG, which would undo the choice of AVIF in the editor.
6. **A PDF is drawn as its first page**, in the grid and on its own page, by the system. The whole PDF is kept in the
   device's cache, so that a tap opens it. One that is locked or damaged shows a symbol.

## Consequences

- The grid downloads a PDF to draw it, as it does a picture.
- Removing a file's link from a post does not take the file out of the draft.

## Alternatives considered

- **Pictures and files in one sheet**: one menu item less, but the files are hard to find among pictures.
- **A focal point**: left out. In Pressroom only its own previews use it, and a site shows no difference unless its theme
  reads the app's own files. The core still keeps one that is set.

## Verification

`TestMediaMeasureEditIsTheSizeOfThePreview`, `PickedFileTests` and `SlashCommandTests`. Not yet checked on a device.
