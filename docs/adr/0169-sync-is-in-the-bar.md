# 0169: Syncing the Library and the Reader is a button in the bar

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: the sync line at the foot of the Library's and the Reader's lists
- Related: 0003, 0075, 0078, 0163, 0168

## Context

The Library and the Reader showed their sync as a line at the foot of a list. On the phone, where both start with a page of
their lists (ADR 0163, 0168), a list had to be opened before it could sync.

## Decision

1. **Sync is a button in the bar** of the Library's and the Reader's pages on every device, and of the phone's pages of
   their lists. One view, `RepositorySyncButton`, is used in all of them. It is a menu with a primary action: a tap
   syncs, and a long press (the menu's arrow on the Mac) shows when it last synced, what waits, a failure, Choose
   Versions when files clash, and Sync Now.
2. **Its symbol says what waits.** Arrows up: changes made here to send (`status.pending`, no network). Arrows down:
   changes another device sent. Both: both. The circling arrows: up to date. Its words, such as "2 changes to send", are
   its help and what VoiceOver reads.
3. **It shows the sync running and how it ended.** It stays a button the whole time, since the Duo's side rail holds only
   buttons and a spinner went to the top. On the Mac its arrows turn while it runs. On iPhone and iPad, whose SwiftUI bars show a symbol as a still picture, the button stays still and a glass bubble at the foot of the list says "Syncing…", then for a moment "Updated just now", "Couldn't sync" or "Choose versions to finish", as Mail does. A check shows for a moment when it is done, and
   an exclamation mark stays after a failure or a clash until the next sync.
4. **The app asks the remote whether another device sent changes, without fetching anything.** `RemoteTip` lists the
   remote's refs (as a push does before it sends), and `filesync.Incoming` compares the branch's tip with the tip this
   device last synced with. The bridge has `LibrarySyncIncoming` and `ReaderSyncIncoming`, which take the username and
   token per call. The app asks when it comes to the front and when a page with the button opens, at most every two
   minutes for each repository. A failed check is quiet: the next sync says what is wrong.
5. A Library or Reader kept on this device only has no button, and is never checked.

This revises ADR 0003's rule that the network is touched only by an explicit sync or push: a check that lists the
remote's refs is now allowed too. It downloads no objects and changes nothing on either side.

## Consequences

- The remote is contacted on its own, a few times an hour at most. On GitHub that is one small request.
- The number of changes waiting is in the button's help and menu, not written on the page.

## Verification

`library` and bridge tests on two devices over an in-process git server: changes are incoming only after the other
device syncs, the sender never sees its own push, and checking fetches nothing. OmasivUI tests: what the button shows
for each state, the two-minute limit, and that a sync clears it. The layout is checked by the user.
