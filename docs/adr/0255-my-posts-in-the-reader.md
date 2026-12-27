# 0255: My Posts in the Reader lists what the user's accounts posted, with one row for a cross-posted entry

- Status: accepted
- Date: 2026-12-27
- Deciders: the user
- Supersedes: ADR 0254 in two points: where an entry's conversation opens (its decision 2), and that nothing about replies is
  kept on the device (its decision 4)
- Related: 0011, 0147, 0157, 0253, 0254; `docs/superpowers/specs/2026-12-27-my-posts-design.md`

## Context

A conversation about the user's own post opens in the narrow panel beside the editor (ADR 0254). To see whether anyone
answered, the user must open each entry in the editor, which is for writing. Posts made in other apps have no place at all.

The user has several accounts on a network, and wants to choose which are shown, and whether a post came from Omasiv.

What is there already, checked on 2026-12-27:

- Bluesky's `getAuthorFeed` and Mastodon's `/api/v1/accounts/:id/statuses` give an account's posts. The app calls both
  today, for followed accounts and to find a post that was sent already. The counts of replies and likes come with each post.
- Mastodon's `without_replies` keeps an account's replies to itself (`app/models/status.rb`).
- An entry's front matter has the link to each post it made. That says which posts came from Omasiv, and which are copies of
  one entry.

## Decision

1. **My Posts is a list in the Reader,** there whenever a Bluesky or Fediverse account is, also before the Reader has a repository
   or a feed. It has the posts of all those accounts, newest first.
2. **The accounts' timelines are the source,** not the sites. The sites only say which posts are theirs.
3. **Posts linked from the same entry are one row,** with their counts added. A post that no entry on this device links to is from
   Elsewhere. The app does not guess from the text.
4. **The filters are the accounts (one or several), Posted from (All, Omasiv, Elsewhere) and the site.** They are kept on the
   device.
5. **Only posts that start a thread are listed.** Replies, the user's to themselves too, boosts and private mentions are left out.
6. **Opening a row shows the finished post with its conversation under it.** For an entry this covers every network it is on, whatever
   the filter. Each reply is sent by the account that made the post.
7. **The conversation leaves the editor's panel.** The counts on the Posted card open the post in My Posts.
8. **New replies are marked.** For each post the device keeps its address and how many replies had been seen, and nothing else: no
   text and no names. This is not synced, as the Reader's read marks are not.
9. **Read only when My Posts is opened, refreshed or scrolled for more.** Never in the background. The posts are not stored.

## Consequences

- What people said is found without the editor, for posts from any app.
- Editing and talking are apart: one more step from the editor to the conversation, on a page wide enough for it.
- A post whose link is taken off its entry, or whose site is not on this device, counts as Elsewhere, and its copies are separate.
- Without a connection the list is empty and says why.
- A new reply is only noticed when My Posts is read. Each device has its own marks.
- The networks count the direct replies, so an answer to someone else's reply may not be marked.
- The Fediverse needs the account's sign-in on the device. Bluesky does not, for reading.
- Revisit trigger: Notifications are built. They need replies read in the background, and could share the marks.

## Alternatives considered

- **Only the entries that were cross-posted**, from the sites: one row per entry with no matching, but posts made in other apps are
  missing, and the counts need requests of their own.
- **An inbox of replies, newest first**: finds what is new fastest, but needs reading in the background to be useful, and
  shows a reply apart from its post. It can come with Notifications.
- **Each account as an ordinary feed**: nothing new to build, but a cross-posted entry shows twice, with its replies split, and
  the Reader's repository would list the user's own accounts as subscriptions.
- **Matching copies by their text**: would join posts made in other apps, and also posts that only look the same.
- **Marks synced over iCloud**: the same on each device, but the Reader's read marks are per device by decision.

## Verification

The core and the app were built on 2026-12-27, and their tests pass. No real server was asked yet, and nothing was seen on a device.

- Core tests against `httptest` servers (`core/myposts`, `core/reader/own_test.go`, `core/bridge/myposts_test.go`): two accounts in one order, an entry's two posts as one row, a post
  whose link was removed as Elsewhere, self-replies, boosts and private mentions left out, and new replies counted without marking
  everything on the first read.
- OmasivUI tests (`MyPostsTests`): the filters and what is kept of them, a removed account, Load Older, one account failing while the other is
  listed, the row's words, replies marked as seen, and that the post the editor names has its row's key.
- The user's check on a device: a cross-posted entry and a post from another app, on iPhone, Mac, iPad and Duo.
