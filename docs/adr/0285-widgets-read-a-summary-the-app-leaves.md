# 0285: Widgets read a summary that the app leaves for them

- Status: accepted
- Date: 2027-01-01
- Deciders: the user
- Supersedes: none
- Related: 0003, 0011, 0068, 0133, 0139, 0254, 0259, 0274, 0283, 0284

## Context

The user wants the Scratchpad one tap away, a way back to what they were writing, and the Reader's new posts on the Home Screen, the Lock Screen and the
Mac's desktop, with new posts arriving while the app is closed.

A widget is a separate process with little memory and no network turn of its own that we can plan. The core with its repositories does not fit there, and
neither do the sign-ins. iOS starts the app in the background a few times a day at times it chooses; ADR 0259 already uses those turns for builds and
replies.

## Decision

1. **The app writes, the widgets read.** `WidgetDesk` writes one file, `WidgetSummary`, and small pictures to the App Group's folder. The extension
   `com.omasiv.app.widgets` links `OmasivInbox` only: never the core, a repository or a sign-in.
2. **Three widgets**: Scratchpad (small, and the iPhone's Lock Screen); Continue Writing (medium, large) with the latest drafts and notes; Reader (small,
   medium, large, Lock Screen), which the user sets to everything, a folder or one feed.
3. **Two controls**, Scratchpad and New Note, for Control Center on iOS 18 and macOS 26. They open the app.
4. **Titles only.** The summary holds titles, dates, counts and the app's colours, and never a note's text.
5. **Show in widgets** in Settings is its own switch, apart from Spotlight's, and is on at first. Off empties the file. The Scratchpad widget and the
   controls show nothing of the user's, so they go on.
6. **Only feeds that a placed widget shows are fetched in the background**, at most every 30 minutes, and none without a Reader widget. On iPhone and iPad
   this shares the turns of ADR 0259. On the Mac it runs while Omasiv runs, also with its window closed. A feed's own interval holds (ADR 0068).
7. **Lists of people followed update when the app opens**, as they need a sign-in, which stays out of background turns.
8. **Pictures** are asked of their sites only for the posts of a placed widget.
9. **Links** use the app's bundle identifier as their scheme, so that a debug build and a release never open each other. Other apps can open such a link
   too, so a link only goes to a place. It never saves, sends or deletes.

## Consequences

- What a widget shows is as new as the app's last turn. The system decides how often that is.
- Read marks stay on the device, and a post that was read leaves the widget once the app has run.
- A direct Mac download needs a Developer ID profile for the extension: the secret `APPLE_PROFILE_WIDGETS`.
- Something new in a widget needs a field in `WidgetSummary`. One that an older file lacks must be optional.
- Revisit trigger: the system gives widgets the memory or the schedule to read feeds themselves.

## Alternatives considered

- **The widget fetches its feeds**: it would need the core, or a second feed reader with its own read marks.
- **Every feed in the background**: simple, and a waste of battery for feeds nobody looks at.
- **Buttons with intents in place of links**: a Lock Screen widget as a whole takes only a link.

## Verification

`WidgetSummaryTests` (OmasivInbox), `WidgetTests` (OmasivUI). The widgets themselves are checked by the user.
