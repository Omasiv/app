# 0127: Theme and palette are settings of the device, and `Palette` reads one observed choice

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0105, 0110 (device settings), 0113, 0115. Design: `docs/superpowers/specs/2026-12-19-app-settings-pages-design.md`

## Context

The app follows the system's light or dark setting and has one palette. Pressroom lets a person choose both, and keeps the
choice on the device. Screens take their colours from `Palette`, in about 130 places.

## Decision

1. **The theme (System, Light, Dark) and the palette (Default, Paper, Slate, Contrast) are device settings.** They are saved in
   the device settings file beside the iCloud switch and are never synced.
2. **Every write to that file changes only its own setting.** Today, turning iCloud sync on or off writes the file anew.
3. **`Palette` reads one observed choice**, so the screens that use it redraw when it changes and their code stays as it is.
4. **The theme is set on the app's windows**, not on a view, so menus, sheets and the keyboard follow it.
5. **Both are read before the first screen is drawn.**
6. **A value this build does not know shows as the default** and stays in the file.
7. **Palette values are Pressroom's.** A test holds each to 4.5:1 for text, muted text, accent and red, in light and dark.

## Consequences

- A new screen gets all palettes by using `Palette`, with nothing more to do.
- The choice is one value for the whole app. Two windows cannot have different palettes.
- A person sets the palette on each of their devices.
- Revisit if a value fails the contrast test: change it here and say so, since Pressroom's values would then differ.

## Alternatives considered

- **The palette in the SwiftUI environment:** every place that uses a colour would have to read it.
- **Rebuild the window on a change:** it closes the page the person is on.
- **Sync the choice:** Pressroom keeps it on the device, and a phone and a Mac are often set differently.

## Verification

Checked on 2026-12-19: the OmasivSync (63) and OmasivUI (201) tests pass. They hold every palette to Pressroom's values and to
4.5:1, and cover saving, reading at launch, an unknown value, a failed save, and the iCloud switch keeping both choices. The Mac
and iOS Simulator apps build.

Not checked: how the palettes and the theme look on screen, on any target.
