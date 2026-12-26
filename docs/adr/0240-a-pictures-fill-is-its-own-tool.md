# 0240: A picture's fill is its own tool, with every kind of gradient

- Status: accepted
- Date: 2026-12-26
- Deciders: the user
- Supersedes: none whole. In 0235, the four tools of point 2, the colour in Frame, and "own gradients" under "Not included"
- Related: 0056, 0235, 0238; Pressroom's `BackgroundControl.tsx` and `fills.ts`

## Context

The editor offered one own colour and a row of ready-made gradients. The kind of a gradient could not be chosen and its colours
could not be changed, though the core paints linear, radial and mesh gradients. The own colour used `ColorPicker`, whose
popover is cut off on the half open Duo.

## Decision

1. **Fill is a fifth tool**, between Frame and Format. It has the kinds None, Solid, Linear, Radial and Mesh, the ready-made
   fills of the kind, and then the fill's own colours. A ready-made fill is a start: its colours can be changed.
2. **Linear and radial have 2 to 8 colours**, each with a place from 0 to 100 percent, moved on a bar or with its slider. A new
   colour goes in the widest gap, blended from its sides, so adding one changes nothing by itself. Linear has an angle, and
   radial a centre: the middle, the top or the corner.
3. **Mesh has four colours**, one for each corner, laid out as the corners are.
4. **Each kind keeps what was made** while the editor is open, so looking at another kind loses nothing.
5. **On iOS a colour opens the system's picker in the app's sheet**, never in a popover. The Mac keeps its colour window.
6. Under the picture the tool has one height for every kind, so the kinds do not move when one is chosen.
7. **The tools have the whole width**: on iOS, Undo All Changes is in the bar, which is the open Duo's rail. Beside the picture,
   on the open Duo, a slider is under its name and value and the controls are further apart. Elsewhere the sliders line up.

## Consequences

- The core does not change. The Swift drawing must match it for the centre and for the order of the colours too.
- Five tools are tight on a small phone, so segments of five or more have less space at their sides.
- Own fills are not kept after the editor closes.

## Alternatives considered

- **All of it in Frame**: no fifth tool, but on a phone the gradient is under the frame's sizes and three sliders.

## Verification

`PictureEditTests`. Not yet checked on a device.
