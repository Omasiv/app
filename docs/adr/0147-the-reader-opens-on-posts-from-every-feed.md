# 0147: The Reader opens on the posts of every feed

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0042, 0066, 0068, 0077, 0105, 0137. In pressroom: `ReaderScreen.tsx`

## Context

The app has no Reader screens. Three layouts were compared: posts first, feeds first, and cards like a magazine. Feeds first adds a step on the
phone and a column on the iPad, and cards show few posts. The core listed posts one feed at a time, each with its whole text. Each call of the
bridge opens its own `Store`, and the lock was in the `Store`, so two calls at the same time could lose a read mark.

## Decision

1. **The Reader opens on unread posts from every feed, newest first.** The title is a menu: unread, all, a folder or a feed. From the iPad up
   the post is beside the list, as in the Library (0137), and the sidebar has the folders and feeds.
2. **One call lists them.** `ReaderPosts` takes a query (a feed, a folder or everything, and unread only) and returns at most 500 posts with how
   many there are. A post in a list has no content. `ReaderPost` returns one with it.
3. **`ReaderMarkPostsRead` takes the same query** and marks its sources read in one write, also the posts beyond the limit.
4. **A list does not parse the content.** It is most of a file. Up to four files are read at a time.
5. **The lock is for the package**, as the library's and the subscriptions' are.
6. **Read marks stay on the device**, as before.

The screens of point 1 are not built yet.

## Consequences

- "Mark all read" also marks a post that a refresh added after the list was shown.
- 10,000 posts of 5 KB from 100 feeds are listed in 0.05 s on a Mac with an M-series chip, and in 0.24 s when the content was parsed.
- Audio and video files, and Bluesky and Standard.site feeds, are not in this.

## Verification

`go test ./reader ./bridge`: what each query lists, the limit, one post, marks made by 40 stores at the same time, and several sources marked
together. `go test -bench Posts ./reader` for the time.
