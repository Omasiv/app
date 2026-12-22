# 0185: An open post turns the sidebar into its own, as Craft does

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: 0181 (point 3, the sidebar folding while a post is open)
- Related: 0181, 0179, 0180; Pressroom `ui/app/src/content/EntryScreen.tsx`, `panel/EntryPanels.tsx`,
  `editor/src/outline/OutlineRail.tsx`; Craft's document sidebar (screenshot the user supplied, 2026-12-22)

## Context

ADR 0181 folded the sidebar while a post was open, as Pressroom's desktop did, and Pressroom put the post's outline in a
rail beside the text and its panels (checklist, links, info and more) in a rail of buttons at the window's right edge.
The user showed Craft as a reference for a good writing app: there, opening a document turns the sidebar into the
document's own: its name and when it was edited, a segmented switch between its views, and its table of contents with
the current heading lit. The user chose Craft's way for the post editor.

## Decision

On the Mac and the iPad, while a post is open:

1. **The sidebar shows the post's own sidebar** in place of the site's: the post's title, its state and when it was
   last saved at the top, then a segmented switch between the post's views, the first being its **outline** (its
   headings, the one being read lit; a click moves the text there).
2. Going back to the collection puts the site's sidebar back, as it was. The sidebar is not folded while a post is open.
3. **The views are Outline, Checklist and Links**, in a `PillSegments` switch:
   - **Outline**: the post's headings, the one being read lit; a click moves the text there.
   - **Checklist**: what to check before publishing, as Pressroom's checklist had it: the fields are valid
     (`ValidateEntry`), the links work (`EntryLinks`), the post is saved. A failing item jumps to the fix.
   - **Links**: the links out of the post and the posts linking to it (`EntryLinks`), broken ones marked; a click on an
     outgoing link moves the text to its line, and one on an incoming link opens that post.
   Pressroom's Info panel (properties and earlier versions) is left out for now.
4. The fields stay in the inspector at the window's right edge (ADR 0179, 0180).

The bar's actions are decided in a later ADR.

## Consequences

- Pressroom's outline and panels get one place, the sidebar, instead of two rails.
- `SidebarFold` (ADR 0181) goes; the split view's sidebar column swaps its content while a post is open.
- Revisit trigger: the phone or the Duo needs the same views; they have no sidebar.

## Verification

`PostPanelTests` (OmasivUI): the outline's headings and the heading at the cursor, the checklist's items and fixes;
`EditorLineTests` (OmasivEditor): lines and offsets for moving the text to a heading. The user checks the sidebar.

## Notes

- The heading lit is the one at the cursor; Pressroom also followed the scroll position, which is left for later.
- The post page also follows Pressroom and Craft: the title in the text's column at 30 pt with a hairline under it, and
  the words and reading time at the foot beside the save state.
- Amended the same day, as Craft does it: the site's sidebar is not replaced but kept as a first page, with the post's
  page beside it. Opening a post slides to the post's page; a sideways swipe or the two dots at the sidebar's foot move
  between them, so the site's sections stay a swipe away without leaving the post. Closing the post removes its page
  and the dots (`SidebarPages`).
