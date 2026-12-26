# 0244: Collections are pinned on the device

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose where the pins show, and asked for the swipe)
- Supersedes: nothing
- Related: 0110, 0137, 0178; Pressroom's ADR 0086

## Context

Opening a collection takes a site first. Pressroom let the person pin collections and showed them on its first page.

## Decision

1. **A collection is pinned by hand**: with a swipe, a right click or a long press on its row, in the sidebar and in the
   phone's and the Duo's list of collections. The same takes the pin away.
2. **"Pinned" is above the sites**: in the sidebar on the Mac and the iPad, and in the sites list on the iPhone and the Duo.
   A row has the collection and its site, and opens the collection. The pins of every site are in one list, in the order
   they were pinned.
3. **Pins stay on the device**, in the device's settings (ADR 0110), and are not written to a site.
4. **A pin keeps the collection's label and icon**, so that it shows without reading the site. They are brought up to date
   when the site is opened, and a pin of a collection that is gone goes then. Removing a site takes its pins away.

## Consequences

- A pin whose collection is gone still shows until its site is opened. On the phone it then opens the site's list of
  collections, and in the sidebar a page with no posts.
- Revisit trigger: the user wants the same pins on every device, or their own order.

## Alternatives considered

- **Pins only within a site**: simpler, but the collections are one step away there already.

## Verification

`PinnedCollectionTests`. Not yet checked on a device.
