# 0246: Pinned collections show under their site and on their row

- Status: accepted
- Date: 2026-12-26
- Deciders: the user
- Supersedes: nothing. Adds to ADR 0244, point 2
- Related: 0116, 0245; Pressroom's ADR 0086

## Context

A collection's row in a site did not say that it was pinned, and on the Mac the sites list did not show the pins, as
Pressroom's does.

## Decision

1. **A pinned collection has a pin on its row**, at the trailing edge, in the sidebar and in the phone's and the Duo's list
   of collections. Pinned ones come first there, in the order they were pinned; the rest keep the site's order.
2. **In the sites list on the Mac and the iPad, a site's pins are pills under its row**, in the order they were pinned. A
   pill opens the collection; a right click or a long press unpins it. A site with no pins looks as before.
3. **The phone and the Duo keep their "Pinned" section** above the sites, and the sidebar keeps its own.

## Alternatives considered

- **An unpin button on each pill, as in Pressroom**: a second small target beside each one.

## Verification

`PinnedCollectionTests` for the order. Both apps build. To be checked by eye.
