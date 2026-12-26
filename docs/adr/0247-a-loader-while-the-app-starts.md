# 0247: A full-page loader while the app starts

- Status: accepted
- Date: 2026-12-26
- Deciders: the user
- Supersedes: nothing
- Related: 0108, 0122; Pressroom's `LaunchLoader.tsx` and `Welcome.tsx`

## Context

Until the list of sites was read, the app showed a small system spinner on an empty page. Pressroom shows its mark, its
name, a sweeping bar and one line.

## Decision

1. **`LaunchLoader` fills the window while the app starts**, on the Mac, the iPhone, the iPad and the Duo, until the list
   of sites is ready. It takes the place of the spinner, in `ContentView` and in `OmasivRootView`.
2. **The mark is the launch screen's**, at the same size and in the middle of the screen, so it does not jump when the loader
   takes over. Only the words and the bar below it fade in.
3. **It uses the colours of the user's palette.** With Reduce Motion the bar is still and nothing fades.
4. **It has no least time.** A fast start shows it for a moment only.

## Consequences

- With a palette other than the first, the page's colour changes when the loader takes over: a launch screen is fixed.
- On a half-open Duo the mark is on the crease, where the launch screen has it.

## Verification

Both apps build. To be checked by eye on each device.
