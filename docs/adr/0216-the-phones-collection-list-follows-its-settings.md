# 0216: The phone's collection list follows the collection's settings, and changes many posts at once

- Status: accepted
- Date: 2026-12-26
- Deciders: Siddharth Mittal
- Supersedes: 0178's sort and filter menu (point 4); the parts of 0182 and 0183 that leave the phone and the Duo with
  their own list rules and no bulk changes
- Related: 0043, 0167, 0178, 0182, 0183, 0215; Pressroom `mobile/app/(tabs)/sites/[siteId]/collections/[name].tsx`

## Context

The Mac and the iPad show a collection as its settings say: the columns, the default order, what may be sorted, and
filters by state, field and date. The phone and the Duo had three fixed orders and three fixed filters, and showed none
of the listed fields. Many posts could be changed at once only on the Mac and the iPad. Pressroom's phone list puts the
columns' values under each title and opens in the collection's order.

## Decision

On the iPhone and every Duo posture the collection stays a list (ADR 0178), and:

1. **A row has the columns' values under its title**, joined by dots. The date keeps its place on the right.
2. **It opens in the collection's default order.** When the settings name none it opens newest first, as it did.
3. **One menu sorts, filters and starts selecting.** Sort By has the title, date, state, last save and the columns, less
   any the settings do not allow; choosing the one in use turns it round. The filters are the table's own (ADR 0182).
   While one is on, the icon is filled and a line above the posts names it, with Clear.
4. **Select Posts turns the rows into checkboxes**, also from a row's own menu. The title counts them, and the bar has
   Select All and Done, as the Library's pictures do (ADR 0167).
5. **While posts are selected a capsule at the foot has Tag, Set Field, Move and Delete**, as on the iPad, in words where
   they fit and as symbols where they do not. They open the same sheet and make the same core call (ADR 0183).
6. **Search stays the core's**, which finds words in the text too. A new search or filter clears the selection.

## Consequences

- One set of rules for sorting and filtering on every target; the phone's own go. Published now leaves out posts with
  an unpublished change, which are under Draft.
- Titles sort letter by letter, as in the table, so "Post 10" comes before "Post 2".
- Revisit trigger: the filters need date pickers, which a menu cannot hold.

## Alternatives considered

- **Opening A to Z without a default order, as the table does**: a phone's list is mostly opened for the latest posts.
- **The system's edit mode**: its bar at the foot is not there on the open Duo.

## Verification

`EntryQueryTests` (the sorts offered, the opening order, a row's values), the OmasivUI tests, and the iOS and Mac builds.
The user checks the list, the menu and a bulk change on the iPhone and the Duo.
