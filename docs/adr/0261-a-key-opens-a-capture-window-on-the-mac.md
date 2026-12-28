# 0261: A key opens a small capture window on the Mac, over any app

- Status: accepted
- Date: 2026-12-28
- Deciders: the user
- Supersedes: none
- Related: 0011, 0073, 0110, 0135, 0139, 0140, 0236; [design](../superpowers/specs/2026-12-28-capture-design.md);
  Pressroom ADR 0076 (its capture hotkey)

## Context

A thought reaches the Scratchpad only from inside the app. The Mac app goes on running with its window closed, so a system-wide key can
work at any time. The share extension already takes links and text from other apps on every device (ADR 0139, 0140).

What is known:

- Pressroom's first window brought the app forward, and macOS then left the full-screen app that the user was in. A panel that does not
  activate its app was the fix (Pressroom ADR 0076).
- `RegisterEventHotKey` needs no permission. It reports a clash only with a key that another app holds exclusively
  (`CarbonEvents.h`, macOS 27 SDK). `CopySymbolicHotKeys` lists the system's own keys, such as Spotlight's.

## Decision

1. **A system-wide key opens a floating panel**, on the Mac only. The panel takes the keyboard and does not bring Omasiv forward.
2. **There is no key until the user records one.** It needs ⌘ or ⌃. It is kept in the device's settings and is not synced.
3. **A key that the system uses, or that another app holds exclusively, is refused**, and the one before it stays.
4. **It writes to the end of the Scratchpad only**, through the share inbox. So text that is being written in the Scratchpad is not lost,
   and a capture waits when there is no Library yet or when a save fails.
5. **Closing keeps the text** in a file on the device, also over a quit. There is no question about discarding it.

## Consequences

- The core does not change.
- Another app that uses the same key without holding it exclusively stops getting it, and macOS does not tell us.
- A build without an App Group has no inbox, so it can't capture. The window says so.
- On iPhone and iPad the share extension stays the way in.
- Revisit trigger: the user wants to capture on an iPhone without sharing something.

## Alternatives considered

- **A SwiftUI `Window`**: it activates the app, with the full-screen problem above.
- **An App Intent only**: the user would have to set the key up in the Shortcuts app.
- **Asking "Discard this draft?"**, as Pressroom does: a question about something that costs nothing to keep.
- **A default key**: it could take one that another app uses.

## Verification

`CaptureTests` (OmasivUI) and `DeviceSettingsTests` (OmasivSync). The panel over other apps, the key itself and the saved text in a
signed build are checked by the user on a Mac.
