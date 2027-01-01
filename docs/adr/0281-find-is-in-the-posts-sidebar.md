# 0281: Find and replace is in the post's sidebar

- Status: accepted
- Date: 2027-01-01
- Deciders: the user
- Supersedes: none
- Related: 0136 (the editor), 0185 (the post's sidebar), 0188 (Focus Mode), 0218 (touch sizes), 0236 (menus and shortcuts), 0248 (single files),
  0265 (the ⋯ menu)

## Context

A word or a name could not be found or changed throughout a long post. The system's find bar was built first. On the Mac it lies over the top of the page
in the system's look, and the user refused it. Craft has Find as a view of the document's sidebar, with the matches listed under their headings.

## Decision

1. **On the Mac and the iPad, Find is the last view of the post's sidebar**: its title, which
   chooses between Find and Find and Replace, a menu of how to find, the words, what replaces them with Replace and Replace All, the count with flat
   arrows, and the matches under their headings. The choices are kept on the device for the next text.
2. **A text without that sidebar has the same panel at its right**: notes, the scratchpad and single files. It takes the place of a file's fields while open.
3. **The iPhone has the system's**, by the keyboard. A sheet would cover the text that is searched.
4. **Every match is lit in the text**, the current one more. The light is a colour behind the words: it is never saved, and goes when Find is left.
5. **It is opened with ⌘F, from the Edit menu, from the palette, and on the iPhone and the iPad from ⋯.** It starts with the selected words. ⌘F
   leaves the preview and Focus Mode first. ⇧⌘F keeps its two meanings (ADR 0236).
6. **Return goes to the next match and ⇧Return to the one before. Escape goes back to the text**, with the match selected.
7. **A replacement is an edit like typing.** It is saved to the draft, and Replace All is one step to undo.

8. **The menu has Craft's choices**: text or a regular expression, Match Case, Ignore Accents and Include Partial Matches (both on at first). An
   expression can name its groups in the replacement (`$1`), and says itself what to do with accents and whole words. Craft's "In Document" and "In This
   Page" are left out, as a post is one page.

It finds in the open text with its Markdown signs. Titles, fields and other posts are
left out, and so is the capture window.

## Consequences

- The sidebar can have six views. Their icons may be 28 points wide on a narrow sidebar, on the iPad too; they keep their height.
- An expression that takes longer than 0.3 seconds is given up, and the panel says so. The app would wait for it otherwise.
- The list of matches has no selection of its own; its rows are buttons. In a sidebar, a list whose selection changes made the system close the
  post beside it.
- On an upright iPad the sidebar can cover part of the text while Find is open.
- The scratchpad has a ⋯ menu on the iPhone and the iPad, with this one item.
- Revisit if the user wants to find in all posts of a site at once.

## Alternatives considered

- **The system's find bar on the Mac**: built, and refused by the user for its look.
- **In place of the list of notes**: closer to Craft, but the list is gone while searching.
- **Replacing in all posts of a site**: a different feature, which needs a review of every change before it is saved.

## Verification

`MarkdownTextViewTests` uses the Mac's real text view: what is lit, the order of the matches, Replace, and Replace All with its one undo.
`FindResultsTests` has the list's groups and words. `SidebarKeepsThePostTests` opens a post beside its sidebar and searches: the post stays. That `UITextView` reports the system's replacements at once, and undoes all of them in one step, was
measured with a small Catalyst program. Not yet seen on an iPhone or an iPad.
