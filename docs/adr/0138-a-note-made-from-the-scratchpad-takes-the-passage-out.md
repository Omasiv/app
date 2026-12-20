# 0138: A note made from the scratchpad takes the passage out, and its link takes the passage's place

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Supersedes: the place of the link in 0073 (point 3). The rest of 0073 stands.
- Related: 0072, 0073, 0135, 0136

## Context

In ADR 0073 the passage stayed in the scratchpad, and the link went to an "Extracted notes" list at the end. The text was then in two
places, and the user had to delete it to see what was still to sort.

## Decision

1. **The link takes the passage's place**, in the same commit that makes the note. A passage that fills its lines becomes a list item,
   `- [title](notes/<id>.md)`. A passage inside a line becomes a link in that line. The white space around the passage stays.
2. **In a block of code the passage stays**, and the link goes to the "Extracted notes" list at the end, because a link in code does not
   work. The same holds when taking the passage out would leave a block of code open.
3. **The hidden mark is right after the link**, so that a retry is still recognised.
4. **A passage with only white space is refused** (`invalid`).
5. **The app's command is "Make a note"**, first in the menu that the system shows for selected text, by its name. The Mac and the iPad
   have it in the bar above the text too. It is not in the bar above the keyboard, where a symbol alone did not say what it does. The
   title is the first line of the passage without its Markdown signs. The user stays in the scratchpad.
6. **Text that is not saved yet goes in the same commit.** Text typed while the note is being made is never lost: then the passage stays
   in the scratchpad too.
7. **A try with no clear answer is repeated with the same operation id**, so the same passage cannot become two notes.

## Consequences

- The scratchpad gets shorter as it is sorted.
- A link to another note that was inside the passage was written from the scratchpad's folder. In the new note it does not open.
- The editor shows the mark, since it shows the file as it is (ADR 0136). The list and the preview hide it.

## Verification

`go test ./notes ./library ./bridge` (the places of the link, code, the mark, a retry), `MarkdownTextViewTests` (the selection),
`NoteTests` (OmasivKit, the real core) and `NoteSessionTests` (OmasivUI).
