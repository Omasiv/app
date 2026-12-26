# 0241: The Mac shows a sync as the iPhone does

- Status: accepted
- Date: 2026-12-26
- Deciders: the user
- Supersedes: none whole. In 0169 and 0238 (point 11), the arrows that turn on the Mac
- Related: 0169, 0220, 0239

## Context

On the Mac the sync button's arrows were to turn while a sync ran, and only iOS had the bubble at the foot of the page. The
button is a menu, and the Mac's bar draws a menu's label as a still picture: captured frames of such a button were all the
same, while a plain button's differed. So the Mac showed nothing.

## Decision

The bubble is on every device: "Syncing…", then for a moment how it ended. The button's symbol stays still while a sync runs.
This is for the sites list, a site's Overview, the Library and the Reader.

## Consequences

- One flow for every device, and no animation that depends on what a bar can draw.
- A page without the bubble shows nothing for a sync started there with ⇧⌘S, as on the iPhone.

## Alternatives considered

- **A plain button in place of the menu while a sync runs**: its arrows turn, but the Mac then has a flow of its own.

## Verification

Both apps build. To be checked on the Mac by eye.
