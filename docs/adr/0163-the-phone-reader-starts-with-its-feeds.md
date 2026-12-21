# 0163: The phone's Reader starts with its feeds

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0147, 0148, 0151

## Context

On a screen of one column, the Reader chose its list with the system's menu on the title. On the folded Duo, where the bars
are at the side, the title is drawn large and that menu is not there, so there was no way to choose a feed. The tabs also
stayed under the list of posts.

## Decision

1. **On one column (the phone, the folded Duo), the Reader tab starts with a list of feeds**, as Mail starts with its
   mailboxes: Unread and All posts, then Following, Folders and Feeds, each with its unread posts. A folder opens all its
   posts; its arrow shows its feeds under it.
2. **Choosing one slides in its posts, without the tabs.** Back returns to the feeds. The title of the posts is no longer a
   menu.
3. **The tab opens on the list of posts that was open last**, kept between launches (`reader.lastPlace`), with Back to the
   feeds.
4. The feeds have Add a feed, Refresh and Manage feeds; the posts keep their own menu (Show read posts, Mark all read).
5. Two panes, as on the open Duo, the iPad and the Mac, stay as they were. So do the pages for setting the Reader up and
   for the first feed.

Later (same day): the open Duo follows the folded one. The Reader is the same stack of feeds and posts on both, so folding
or opening keeps the place; open, the pushed list of posts has the post beside it. The app's open tab is kept in the
scene, so the tabs drawn again after a fold stay on the Reader rather than going back to Sites.

## Consequences

- Search stays on the list of posts, where its results are shown.
- Pulling the feeds down refreshes them.
- Revisit trigger: if people want to start on the feeds instead, as Mail does.

## Alternatives considered

- **A "Show" submenu in the "…" menu**: always there, but hidden in a menu.
- **A title with a chevron in the page**: one more row over the posts, and the tabs still under them.

## Verification

`thePhoneKeepsTheListThatWasOpen` (`OmasivUITests/ReaderTests`); OmasivUI builds for the iOS Simulator. The screens are
checked by the user.
