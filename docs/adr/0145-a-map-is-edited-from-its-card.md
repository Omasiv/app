# 0145: A map is edited from its card

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0061, 0141, 0142, 0143. In pressroom: `AddNodeDialog.tsx`, `MapInspectorEdit.tsx`

## Context

The core could save the user's own items, lines and labels, and the screens could not make them. The choices were an edit mode, a handle to
drag from the chosen item, and actions on the item's card. A drag already moves the map or an item, and on a phone the finger hides the target.

## Decision

1. **No edit mode.** The chosen item's card has Connect, and Edit and Remove for what the user added. Each connection has a menu: label, and hide
   or remove. After Connect the next press on an item draws the line, and a press on a free place makes a new idea that is connected.
2. **An idea is added where the map is held**, or double-clicked on the Mac. The toolbar's button adds an idea, a note, a saved link or an
   address. Its symbol is not a plain plus, which makes a new map in the same toolbar.
3. **A found line is hidden and not removed**, because it would be found again. "What it shows" lists the hidden lines and restores them. A found
   item cannot be taken off by itself.
4. **An edit places items in the same commit.** The new op `placeNode`, and a place on `addNode`. With the first edit the app saves every
   item where it shows, because a new line would otherwise arrange the whole map again.
5. **The core gives a web address its key**, the same one that discovery gives it.
6. **An edit of a map that changed since is made again on the new one.** It names items and lines by key, and the core refuses what does not fit.
7. **The map's toolbar** has add, show all, and a menu with refresh, what it shows and delete.
8. **The map has a dotted grid**, which moves and zooms with it. It is only a background: items do not snap to it.

## Consequences

- Removing an idea removes its place too. Its note is only on the map, so the app asks first.
- There is no undo. Colours, and making a note of an idea, are not on the screens. A colour from pressroom stays.

## Verification

`go test ./maps ./bridge`: places in one commit, a removed idea, and the key of an address. `MapTests` in OmasivKit and OmasivUI: one commit for a
connected idea, an edit of an old map, what each line offers, and what can be added.
