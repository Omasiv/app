# 0133: A saved copy is read in the system's text view, and loads its pictures when it opens

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Amends: decision 4 of [0132](0132-the-library-screen-shows-saved-links-first.md) (a picture is a link, and opening a copy
  contacts nobody)
- Related: 0074, 0105, 0130

## Context

A copy was drawn as separate SwiftUI texts. SwiftUI does not say which words are selected, so a passage could not be kept. Five
of the user's six copies have pictures, which were links.

## Decision

1. **The text of a copy is in `NSTextView` and `UITextView`** (TextKit 2). Highlight and Copy as quote are in their menus, and ⌘E
   highlights on the Mac. A press on a highlight opens it, to note, quote or remove it.
2. **A copy is cut into text, pictures and tables.** Text is selected across paragraphs, up to the next picture or table, and is
   also cut after 20,000 characters. Only the parts near the screen are laid out.
3. **A highlight is found by its words**, without white space, as Pressroom does. The format keeps no position. The first place is
   marked. A passage that has gone from the copy stays in the list.
4. **Pictures load when the copy opens** (the user chose this over a button, and over keeping them in the repository). They are asked
   for over https, without cookies and without the page they are for. Their sites see the device's address. They are kept in the
   device's cache, up to 300 MB, and never in the Library.
5. **A link on a picture is taken off before parsing**, because the system's parser loses the picture.

## Consequences

- A copy that was opened once shows its pictures offline, until the system empties the cache.
- A passage that repeats is marked where it comes first.
- Table cells can be copied and not highlighted.
- Keeping pictures in the repository can be added later, for each link.

## Alternatives considered

- **A web view**: one selection across everything, but it runs a page engine on someone else's content.
- **One text view for the whole copy**, with the pictures in it: it lays out 130,000 characters at once, and again as each picture
  arrives.

## Verification

`SavedCopyTests`, `CopyMarkTests`, `CopyTextViewTests`, `CopyPictureTests` and `LibraryModelTests` in OmasivUI. No test uses the
network.
