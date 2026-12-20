# 0152: Searching posts, and the icons of feeds

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0066, 0133, 0137, 0147, 0148

## Context

The Reader had no search (0148), and every feed was a letter on a colour.

## Decision

1. **Search is the list's own field**, where the Library has it. It searches what is shown: every feed, a folder or a feed.
2. **It finds read posts too**, also from the Unread list. Every word must be in the post's title, author, summary, text or feed's title, in
   any order. The newest come first. `ReaderPostQuery.Words` is the core's part. It reads the files of the posts; there is no index.
3. **Words are for a list only.** The core refuses to mark a search read, because it would mark more than what was found.
4. **A refresh looks for the icon of a feed's site**, at most once in 30 days: the page's touch icon, then its largest icon, then
   `/favicon.ico`. SVG icons are left out, because the system's picture reader can't draw them. The core keeps the address on this device.
5. **The shell gets the picture** from the site itself and keeps it with the other pictures (0133). No icon service is asked. Until there is
   one, the feed keeps its letter. A see-through icon has a tile behind it only where it would be lost: a dark one on a dark page, and a
   light one on a light page.

## Consequences

- A refresh asks the site's own page too, the first time and then monthly. It waits for that at most 8 seconds per feed.
- Only posts on this device are found: at most 300 of each feed, and not the text of a page that was read from a post.

## Alternatives considered

- **A search index**: faster with very many posts, and one more file to keep right.
- **An icon service of Google or DuckDuckGo**: one request, and it would learn every feed the user follows.

## Verification

`TestPostsWithWords`, `TestPageIconTakesTheBestOneThatCanBeDrawn` and `TestRefreshLooksForTheIconOnceAMonth` in `core/reader`,
`TestReaderPostsOfSeveralFeeds` in the bridge, and `ReaderTests` in OmasivUI.
