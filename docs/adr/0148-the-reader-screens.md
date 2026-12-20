# 0148: The Reader's list and open post

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0068, 0070, 0105, 0131, 0133, 0134, 0137, 0144, 0147

## Context

The user chose posts first (0147). This is how the list and the open post work on each device.

## Decision

1. **The Reader is a tab on the phone and the Duo, and a row in the sidebar of the Mac and the iPad.** While it is open, the sidebar has its
   folders and feeds with unread counts, in place of the sites.
2. **The title is the menu** of what is shown: unread, all posts, a folder or a feed. With one column it is the system's title menu in the bar.
   On the iPad it is the bar's leading title, and on the open Duo the panel's. The Mac has the sidebar for this.
3. **The shapes are the Library's**, from the same registry, and the panel, the bar and the rows are shared code (`TwoPanePage.swift`).
4. **Opening a post marks it read. It stays in the list**, also when new posts arrive, until the user refreshes or shows another list.
5. **Feeds are asked when the Reader opens or the app comes back**, at most every 15 minutes, and when the user refreshes. Nothing runs in the
   background. A refresh of a folder or a feed asks only those.
6. **A post shows the feed's text.** A short one offers the text of its page, and a feed set to readable gets it at once. A Hacker News post has
   its discussion under it. The page's text and the discussion are not kept.
7. **A link in a post can be saved to the Library** from the post.
8. **Pictures** use the cache of saved copies (0133), also the small ones in the list. The list asks their sites when a row shows.
9. **A feed is added by the address of its site.** When a site has several the user chooses one.

## Consequences

- Opening the list tells the sites of the pictures that someone looks at them. Cookies and the page are not sent.
- A list has at most 500 posts, and says so. There is no search yet.
- Explore, OPML, folders for a new feed, and changing or leaving a feed are the next parts.

## Verification

`ReaderTests` in OmasivKit (the core on a device) and OmasivUI (lists, marks, refreshes, rows, and what a post shows).
