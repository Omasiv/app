# 0160: The player has a sleep timer

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0154

## Context

ADR 0154 left a sleep timer out of the first player. People listen to episodes to fall asleep and want the sound to stop by
itself, without losing their place. The player is shell code (`EpisodePlayer`); the core keeps no playback state.

## Decision

1. **The whole player's row is laid out as in Apple's Podcasts**: speed at the left end, the skips beside Play, and the sleep
   timer (`moon.zzz`) at the right end. Every button is flat: a symbol without a glass or coloured face, each at least a
   44-point target. Play is the largest. The buttons on an episode's card (Up next, Play) are flat too. This changes the
   look of ADR 0154's round buttons, not what they do.
   The sleep timer is a menu: Off, 5, 15, 30, 45 and 60 minutes, and End of episode. While minutes count, it shows the
   minutes left, rounded up ("12m"); End of episode shows a filled moon.
2. **Stop moves to a "…" menu beside the title**, as "Stop and close player". It closes the player, so it is kept away from
   Play. Other actions on the episode can join it later.
3. **Minutes count only while the sound plays.** A pause, also one by the system or by headphones, stops the count.
4. **When the time is up, the sound fades over the last 10 seconds and the player pauses.** It is not closed: the episode
   and its place stay. The volume is back to full for the next play.
5. **End of episode pauses there**, instead of going on to what is up next. The queue stays.
6. **The timer is not kept.** It ends when it stops the sound, when it is turned off, and when the player closes or the
   app quits. It is not synced and the core does not know of it.

## Consequences

- `PlaybackEngine` has `setVolume`, for the fade.
- A first try put a round glass moon beside a round glass Speed; that row was crowded and lopsided, so it was redone as above.
- The pill does not show the timer.
- Revisit trigger: if people ask to see the timer in the pill.

## Alternatives considered

- **Stop as a sixth control in the row**: crowded again.
- **In the Speed menu**: no new button, but hidden behind the speed's label.
- **A line under the position bar**: easy to read, but unlike the other controls.

## Verification

`PlayerTests` in OmasivUI: `theSleepTimerCountsWhilePlayingFadesAndPauses`, `theSleepTimerCanStopAtTheEndOfTheEpisode`
and `theSleepTimerSaysItsMinutes`.
