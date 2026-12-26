# 0252: A map's kinds are explained and hidden in one sheet, deleted items are relinked, and large screens have a small map

- Status: accepted
- Date: 2026-12-26
- Deciders: the user
- Supersedes: nothing
- Related: 0061, 0142, 0145, 0146, 0251

## Context

A map draws its kinds in different shapes, and nothing said which is which. Nothing could be hidden, a deleted item could
only be removed, and on a large map it was easy to lose the place. Pressroom has a legend, a filter, an overview, a relink
dialog and a minimap, each a panel of its own.

## Decision

1. **"Kinds and counts" in the map's menu is the legend, the counts and the filter in one sheet.** Each kind of item and of
   line that the map has is a row with its shape, how many, and a switch; so are items with no lines. Below are the five
   most connected items and the deleted ones; choosing one closes the sheet and shows it on the map.
2. **The filter is for looking, kept per map on this device.** It is not in the map's file and not synced, and exports have
   everything. While it hides something, the count under the map's name says so ("20 of 28 items"). A hidden item that is
   asked for, or that was just added, shows its kind again.
3. **A deleted note, saved link or post that the user put on the map has "Relink".** It becomes another one of its kind and
   keeps its lines, their labels and its place (`relinkNode`, ADR 0061). A post that was renamed is found this way. What the
   user has put on the map already is not offered.
4. **The Mac and the iPad have a small map in the bottom corner** while some of the map is out of sight and there is room
   beside the open item's card. A press or a drag in it moves the map. The map's menu turns it off, for every map on this
   device.

## Consequences

- The core is unchanged.
- A post whose site the map does not read is not known to be deleted (ADR 0251), so it has no Relink.
- Turning off a kind also takes its lines away, and can leave others without one.

## Alternatives considered

- **Panels over the map**, as Pressroom has: they cover it, and the phone has no room.
- **The small map on the phone and the Duo**: it would cover much of the map and meet the item's card. "Show all" is there.

## Verification

`MapTests`: the filter, the counts, what is offered for a relink, the settings, and where the
small map puts things. How it looks on each device is the user's check.
