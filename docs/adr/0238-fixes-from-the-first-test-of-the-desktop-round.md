# 0238: ⌘K is always the palette, and media and the picture editor split on the open Duo

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (⌘K, the Duo's split, buttons in the bar, the size shown); the details are proposed with the build, for review
- Supersedes: none whole. Point 4 of 0237 and Link's ⌘K of 0236 (points 1 and 6), and 0236's point 4 for a page that is no collection, and 0103's reads of deploys on Refresh only
- Related: 0103, 0130, 0137, 0176, 0178, 0224, 0231, 0234, 0235, 0236, 0237

## Context

The user tested the app after 0237 and listed 18 things to fix. Most are defects. Some change what an earlier ADR says, or
set a rule for later pages; those are here.

## Decision

1. **⌘K opens the palette everywhere, also in the text. Link is ⇧⌘K.** A key does not change its meaning with the cursor. The
   palette no longer says that there are more posts than it shows.
2. **On the open Duo a media file opens beside the grid**, one step to the left as a collection does (0178): the grid takes the
   left pane and the file the right one, with one back button. **The picture editor has the picture on one side and its
   controls on the other.** Its choices go on in a new row there and are not scrolled. The layout is in the registry.
3. **A file's Copy Address, Delete and ⋯ are in the bar**, on every device. On the open Duo the rail has only the open item's
   buttons: the grid's go while a file is open, and Add Site goes while a site is open. The one back button brings it back.
4. **The picture editor shows the result's pixels and bytes, and what the picture had.** The core makes the file and says its
   size (`MediaMeasureEdit`), after a short pause and one at a time, so the number is the true one and not an estimate.
5. **New Post on a page that is no collection asks which collection**, where the site has several. With one it starts there.
6. **Links to other sites can be checked again at any time.** That asks every link, also those checked in the past week.
7. **A question that no button points to is an alert, not a confirmation dialog**, which floats over the page as a popover.
8. **`formSheet` paints the page's colour to the sheet's top edge.** A sheet with a stack of its own uses `sheetPage()`.
9. **A form beside a panel gets its margin around it, not as a content margin**, which is counted from the screen's edge and
   put the cards under the Duo's rail.
10. **The storage's own sentence is in its error**, with the keys taken out. Its code alone did not say what to change.
11. **The sites' refresh and sync show as the Library's and the Reader's do** (0169), through the same `SyncLabel`: the arrows
    turn in place on the Mac, the bubble says it on iOS, and a check follows. What the
    button does is 0239's. Nothing in a bar or a page moves while work runs.
    An export says so in a note over the page before the system's sheet opens.
12. **The sites list and a site's Overview ask the deploy host themselves** when the last build is not known, could not be
    read, or was read more than five minutes ago. 0103 asked only on Refresh, so a connected host still said "not checked".

## Consequences

- Who used ⌘K for a link has to learn ⇧⌘K.
- A large picture is encoded again after each change of the edit, on the device.
- The system makes its share sheet and save panel on the main thread. The app can only say so first.
- Revisit trigger: measuring a large AVIF is too slow to be useful.

## Alternatives considered

- **An estimate of the file's size from its pixels**: wrong by a lot for screenshots, which are the common case.
- **The size on Format only**: cropping, resizing and framing change it as well.
- **The last collection used for New Post**: the person can't see where the post goes.

## Verification

`MenuBoardTests`, `MarkdownCommandTests`, `SiteLinkCheckTests`, `LayoutInsetTests`, `PictureEditTests`, `SitesSearchTests`;
`TestMediaMeasureEditIsTheSizeOfThePreview`, `TestAnErrorSaysTheStoragesOwnReasonWithoutTheKeys`. The looks are the user's to check.
