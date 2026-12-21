# 0170: Pictures can be pasted and dropped into a note

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0136, 0166, 0167

## Context

ADR 0166 lets a note hold pictures, added only through the editor's "Add a picture" button. Pasting a screenshot or
dragging a picture from Finder, Photos or Files into the text did nothing useful: the Mac pasted a file's path, and iOS
ignored it.

## Decision

1. **A pasted or dropped picture is added like one from "Add a picture"**: kept in `notes/pictures/` by ADR 0166, with
   its own commit, and its line put at the cursor as a paragraph of its own. Several pictures go in one after another.
2. **Text wins.** Something that carries text as well as a picture, such as a copy from a web page, is pasted as text.
   Dropped files are taken only when every one is a picture; otherwise the text view does what it did before.
3. **The editor does not keep pictures.** `MarkdownEditorController.onPicture` hands the bytes to the screen; without it
   the text view behaves as before. The Mac reads the pasteboard in `readSelection(from:type:)`, which covers paste
   and drop. iOS uses the text view's paste delegate, which also sees drops.
4. **A placeholder shows the picture is being kept, in the text, as GitHub does.** Every picture a note adds, by paste,
   drop or "Add a picture", first puts `![Adding picture N…]()` at the cursor. When the picture is kept, its line takes
   the placeholder's place; when it is not, the placeholder's line goes and the error shows. The user's cursor stays
   where it was. The link is empty, so another editor shows no broken picture if a placeholder is ever saved.

## Consequences

- Screenshots and pictures from other apps go into a note without a picker.
- On iOS a drop's picture goes at the cursor, which may not be where it was dropped.
- No core or bridge change.
- A note saved while a picture is being kept may hold its placeholder for that moment; the swap is a normal edit after.
- Revisit trigger: users expect a dropped picture where they let go of it on iOS.

## Alternatives considered

- **A SwiftUI drop target over the editor**: the text view's own drop handling takes the drop first.
- **Pictures win over text**: a copy from a web page would turn into a picture instead of its words.

## Verification

`swift test` in `apple/Packages/OmasivEditor` (`PastedPictureTests`: a picture alone is taken, a picture with text is
left, files only when all are pictures; `PlaceholderSwapTests`) and in `apple/Packages/OmasivUI`; an iOS Simulator build of OmasivUI.
