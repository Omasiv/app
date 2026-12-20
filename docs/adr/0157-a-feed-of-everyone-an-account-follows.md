# 0157: A feed of everyone an account follows

- Status: accepted
- Date: 2026-12-21
- Deciders: the user
- Supersedes: none. Adds to ADR 0066, 0068 and 0147.
- Related: 0011, 0077, 0128, 0129, 0155, 0156

## Context

The Reader follows single Bluesky accounts without a sign-in (0155). The user also wants the posts of everyone they follow on Bluesky and the
fediverse, which a service gives only to the signed-in account.

## Decision

1. **Two kinds of source**, `bluesky-following` (`at://<did>`) and `fediverse-following` (`https://<server>/@<name>`). They are in the Reader's
   repository with the other subscriptions, so the list is on every device. The address names the account. **The sign-in is never there.**
2. **The shell passes the account to the core for each refresh** (0011), in a call of its own, `ReaderRefreshFollowing`. `ReaderRefresh` leaves
   these sources out. The core sends nothing when the account is not the source's: a token goes only to its own server.
3. **A Bluesky session that was renewed comes back, also after an error, and the shell saves it**, because a session renews only once. The shell
   does not save it over a newer sign-in, and asks for one source at a time.
4. **Its posts are only in its own list.** They are not in "Unread", "All posts" or a folder, and have no unread count or dot. A social
   timeline would bury the feeds.
5. **Boosts are shown, with who boosted them, at the time they did.** Replies are left out.
6. **What the writer asked to hide stays hidden in the list**: a post with a content warning shows only the warning, and a sensitive picture is
   not shown. Opening the post shows both.
7. **A device without the account says so**, and opens the sign-in from the list.
8. **Reading only.** There is no like, boost or reply.

## Consequences

- A refresh reads back to the last one, and at most 3 pages: 300 entries on Bluesky and 120 on the fediverse. When there were more, the oldest
  of them are missing. The device keeps 300 posts.
- A Bluesky sign-in from before ADR 0156 has to be made again, because it did not ask for the timeline.
- A build from before this reads the two kinds as web feeds, and can't fetch them.
- The list is not in the OPML schedule: it is asked at every refresh, unless it is paused.

## Verification

`following_test.go` in `core/reader`, `reader_following_test.go` in the bridge, and `FollowingTests` in OmasivUI.
