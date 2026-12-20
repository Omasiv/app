# 0135: Notes are written in a native editor, and saved when the user leaves them

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0003, 0072, 0073, 0075, 0132, 0133, 0134

## Context

The core keeps notes and a scratchpad (ADR 0072, 0073), and makes a commit for every save. The app had no screen for them.
Pressroom saves after each pause in the typing, which here would fill the Library's history with commits.

## Decision

1. **The Library has two lists, Links and Notes**, with a switch at the top. The scratchpad is the first row of the notes.
2. **One commit for each visit.** The text goes to a draft file on this device as the user types. It goes to the Library when they
   leave the note, when the app goes to the background, and before a sync. Only the fields that changed are written.
3. **A draft is never dropped silently.** One that a crash or a quit left behind is saved at the next launch. One that cannot be
   saved stays on the device, and its note says so in the list.
4. **A new note is made when the user leaves it**, so it is one commit, and an empty one is never made.
5. **The user chooses when both sides changed.** If the note in the Library changed during the writing, nothing is saved until the
   user has seen both versions and picked one. Text in a note that was deleted can be kept as a new note.
6. **The editor shows the Markdown.** It is the system's text view with a light styling, and the signs stay in view. The app never
   changes the text, and quotes and dashes are not replaced. A preview shows the finished page with the code of ADR 0133.
7. **Links between notes open in the app.** Only the user's own notes can have them. In a saved page they are not links.

## Consequences

- The shell reads every note's text for the list and the search. One whose revision is the same is not read again.
- On the Mac, a note that stays open is saved at the next sync or when it is closed.
- Pictures from the web show in the preview. Pictures kept in the Library do not yet.

## Not in this slice

Making a note from a passage of the scratchpad. The formatting commands are in ADR 0136.

## Verification

`NoteSessionTests` and `NoteTextTests` (OmasivUI), and `NoteTests` (OmasivKit, the real core with no network).
