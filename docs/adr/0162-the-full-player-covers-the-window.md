# 0162: The full player covers the window

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: 0154 (point 3)
- Related: 0154, 0160, 0161

## Context

ADR 0154 opened the whole player in a popover on the Mac and the iPad. With chapters, AirPlay and the list (ADR 0161), the
popover sized itself from a scroll view and cut off its last row, and the "…" button took the keyboard focus when it
opened. The user pointed to the full player of Music on the Mac.

## Decision

1. **The pill opens the full player over the whole app window**: an overlay on the Mac, with the window's toolbar hidden
   while it is open, and a full-screen cover on the iPad, the phone and the Duo. The phone's sheet is gone.
2. **The player is centred, and the list is hidden until it is asked for.** A list button sits beside AirPlay, in one glass
   pill at the top right. Open, the list is at the right of a wide window (760 points or more): the chapters or up next,
   as rows on the backdrop. A narrow window puts it under the player, in one scroll.
3. **The backdrop is the cover, large, blurred and darkened.** It is content, and has no glass. The player is drawn in the
   dark scheme over it. There are no opaque cards. Nothing in the player is in the accent colour: not the
   position, the sleep timer, the chapter that plays, nor the system's buttons, whose tint is the text colour.
4. **Only the floating controls are glass**: Close (also Escape) at the top left, AirPlay and the list in a pill at the top
   right, and the switch between Chapters and Up next at the bottom right, which shows while the list is open and there
   are both. The controls of the episode stay flat (ADR 0160).
   Before OS 26 the glass is a material.
5. **On the iPhone, the iPad and the Duo, Close, AirPlay and the list are items of the system's toolbar**, so the system
   places them the same way on every device: at the top, and in the side rail of the Duo. The Mac floats them in glass.
6. **On a narrow screen the list takes the cover's place**, as in Apple's Podcasts: the cover becomes small beside the
   title, the Chapters or Up next card fills the middle, and the position and the controls stay at the foot.
7. **On a half-open Duo the open list is split from the player on the crease**: the player in the left half, the list in
   the right, measured from the middle of the screen and not of the player, which the side rail makes narrower.

## Consequences

- The popover, the phone's sheet and their layout are gone. A full-screen cover is closed with its Close button, not by
  swiping it down.
- The pills close the player too, keeping the place: an "×" at the end of the Mac's and the iPad's pill, and a swipe to the
  left on every pill that is touched (the phone's, the iPad's and the Duo's), past a third of its width (also the
  accessibility action "Close player").
- `EpisodePlayer.isFullScreen` says whether the full player is open; closing the player closes it too.
- There is no volume slider; the system's volume is used.
- Revisit trigger: if people want the full player in a window of its own, as Music can.

## Alternatives considered

- **A window of its own**: can sit beside the Reader, but is a second window scene to size, restore and close.
- **A larger popover**: the same clipping and focus problems, in less room.

## Verification

The OmasivUI tests pass and OmasivUI builds for macOS and the iOS Simulator. `scripts/check_glass.py --target 26.0` reports
no errors or warnings for `Player/`. The look is checked by the user on the Mac.
