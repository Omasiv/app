# 0154: One player for podcasts, in a floating pill

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0066, 0105, 0130, 0148, 0149

## Context

The core reads the audio file of a podcast's post (its enclosure). The Reader showed only the notes.

## Decision

1. **The app has one player**, which belongs to the app and not to a page. Playing an episode stops the one before.
2. **A glass pill floats at the foot of the page** while something is loaded, on every page. On the Mac and the iPad it is over the open item, and
   pages end above it. On the phone and the Duo it is the system's accessory of the tab bar (iOS 26.1), and a pill above the tabs before that.
3. **It opens to the whole player**: a popover on the Mac and the iPad, a sheet on the phone and the Duo. That has the position, the skips of
   15 seconds back and 30 forward, the speed, what is up next, and the button that closes the player.
4. **An episode's post has a card** with its cover, how far it was played, and round icon buttons for Play and "Add to up next". Nothing plays by itself, except the next in the queue.
5. **Opening an episode's post does not mark it read.** Playing 90% of it does.
6. **The speed and the place in the last 60 episodes are kept on this device** (`player.json`). A place in the first 10 or the last 15 seconds is
   not kept. The queue is gone when the app quits.
7. **Sound goes on in the background**, with the system's controls on the lock screen, headphones and media keys.
8. **Files are streamed** from their own address, over a secure connection. Nothing is downloaded to keep.

## Consequences

- `UIBackgroundModes` has `audio`.
- A file whose server has no secure connection does not play. The player says so.
- A video file opens in the browser.

## Not in this slice

Downloads, a sleep timer, chapters, video in the app, and places that sync.

## Alternatives considered

- **At the foot of the sidebar** on the Mac and the iPad: never over text, but narrow, and gone with the sidebar.

## Verification

`PlayerTests` in OmasivUI with a stand-in for the system's player, and `TestReaderPostsOfSeveralFeeds` in the bridge.
