# 0142: Maps are a native canvas, arranged by the core

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0132, 0135, 0137, 0141. In pressroom: ADR 0083, `mobile/src/maps/forceLayout.ts`

## Context

Maps live in the Library (ADR 0141), and the app had no screen for them. The file holds a position only for what was placed by hand, so
something has to place the rest. Pressroom does that in each of its apps, and its phone app draws the map in a web view.

## Decision

1. **Maps are the Library's third section**, after Links and Notes. A map opens beside the list where there is room, and over it on a phone.
   Something opened from a map on a phone goes over the map. Beside a list it takes the map's place.
2. **The core places every item** (`maps.Arrange`). Linked items come close together, saved positions are never moved, and the same map always
   gets the same places. The bridge sends the place with `hasPosition` false. Reading a map writes nothing.
3. **The first drag saves every place that shows**, not only the dragged one. New places are worked out around the saved ones, so otherwise
   the whole map would move after one drag. This differs from pressroom, which saves only what was dragged. The file format is the same.
4. **A position is saved again after "stale".** The map is read again and the same drag is saved on it, because a position does not depend on
   what else changed. The calls of an open map run one after another.
5. **A map is refreshed when it opens and when the Library changes.** Nothing new makes no commit.
6. **The canvas is one SwiftUI drawing**, not a view for each item. Names that would cover another name or item are left out, the items with
   the most connections first. VoiceOver gets a list of the items with their connections.
7. **On a touch screen an item is held before it is dragged**, because a finger that moves the map often starts on an item. With a pointer it
   is dragged at once.
8. **The view is not saved.** A map opens showing everything, and the view in the file stays as it is.

## Consequences

- Before the first drag, a new item can change where the others are.
- Two devices that both drag before a sync get a conflict on `layout.yml`, and the user chooses one (ADR 0075).
- Own ideas, lines, labels and export are not on the screen yet. The core has them.

## Verification

`go test ./maps`: places are apart, repeatable, and leave saved ones alone, also for 500 items. `MapTests` in OmasivKit runs the calls on the
real core. `MapTests` in OmasivUI covers the camera, presses, names, reasons, drags, a stale drag, a refused drag, and draws 500 items.
