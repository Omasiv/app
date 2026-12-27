# 0254: Replies and likes on Bluesky and the Fediverse are one conversation, read and answered in the app

- Status: accepted
- Date: 2026-12-27
- Deciders: the user (chose both networks together, one conversation for a post, and the Reader too)
- Supersedes: none. Amends ADR 0038 (Bluesky replies and reactions are no longer held), ADR 0051 (decision 3: likes are now
  asked for) and ADR 0157 (decision 8: a followed account's posts can be liked and answered).
- Related: 0011, 0016, 0031, 0049, 0070, 0129, 0148, 0155, 0200, 0253;
  [design](../superpowers/specs/2026-12-27-conversations-design.md); Pressroom ADR 0044 and 0054

## Context

Entries go out to Bluesky and the Fediverse, and the answers are only seen in other apps. The core can read a Fediverse
post's replies (`fediversepost.Read`, ADR 0031), but no bridge call reaches it. For Bluesky there is nothing: ADR 0038 held it
until replies were wanted.

Pressroom has the Fediverse's replies on an entry, read only, and Like and Comment for Bluesky in its Reader. It keeps likes
in a file on the device, so a like made elsewhere is not shown.

What the networks allow, checked on 2026-12-27:

- Bluesky's `getPostThread` answers without a sign-in. With one, it also says what the user liked, and leaves out who they
  blocked (its lexicon). That needs a permission the app does not ask for.
- Mastodon wants `write:favourites` for a like (`favourites_controller.rb`). The app asks for `write:statuses`, which covers a
  reply. A signed-in request gives up to 4,096 replies, one without a sign-in 60 (docs.joinmastodon.org).
- A like on Bluesky is a permission of its own (`repo:app.bsky.feed.like`), which the app's file names but a sign-in does not
  ask for.

A Bluesky session renews only once, and the Outbox and the Reader already use the same one with nothing between them.

## Decision

1. **One conversation for both networks.** `core/conversation` has one shape for a thread. On an entry, the replies of both
   networks are in one list, with a filter. Threads of different networks are never mixed.
2. **It opens from the Posted card,** whose counts are read when the Posted view opens. In the Reader it is under the post, as a
   Hacker News discussion is.
3. **Like and Reply, no more.** Boosts and reposts are counts. A reply is deleted on its network.
4. **The network is the only store.** Threads, likes and replies are not kept on the device, in iCloud or in a repository. What the
   user liked comes from the network, so a like made anywhere is shown.
5. **Sign-ins ask for more:** Bluesky for likes and `getPostThread`, the Fediverse for `write:favourites`. An older sign-in goes
   on working for everything but Like, and offers to sign in again.
6. **A reply is sent at once, not through the Outbox,** because its writer is waiting for it. It has a key that is made
   before the first request, so sending it again makes no second reply. Its text stays until it is sent or the app quits.
7. **A reply is never more public than what it answers.**
8. **Read only when asked:** when the Posted view or a Reader post is opened, and on refresh. Never in the background.
9. **One use of an account's session at a time.** The shell has one queue for each service account, and the Outbox, the Reader and
   conversations go through it.
10. **A Reader item keeps its address on its network,** as `ref`, because its ID is a hash.

## Consequences

- What was said about a post is read and answered in one place, which Pressroom does not have.
- Both accounts must be signed in again before Like works.
- The app's file on omasiv.com must have the new Bluesky permission before a release that asks for it.
- Without a sign-in on the device, Bluesky's replies can be read and the Fediverse's can't.
- Replies that have not reached the user's server are missing. The Fediverse works that way.
- Reader posts read before this have no conversation until their feed is read again.
- `fediversepost.Read` goes, and its rules move to `core/conversation`.
- Revisit trigger: Notifications are built, which need replies read in the background; or users ask to boost.

## Alternatives considered

- **Replies inside each Posted card**: the smallest change, but a long thread crowds a narrow panel, and each network is
  apart.
- **An inbox over all posts in Activity**: finds replies the user would miss, but must ask about every post again and again. It can
  come with Notifications and open this conversation.
- **Likes kept on the device, as in Pressroom**: no new permission to read, but wrong for a like made elsewhere, and different on
  each device.
- **Replies through the Outbox**: survives a quit, but it is paced for many posts, and a late answer in a conversation is
  worse than a message to try again.
- **Replies saved with the entry**: other people's words in the user's repository, which they did not agree to and can't take
  back.

## Verification

The core and the app were built on 2026-12-27, and their tests pass. No real server was asked yet, and nobody has looked at the screens.

- `core/conversation` tests against `fakepds` and an `httptest` server: both networks in one order, a like and its undoing, a
  reply sent twice that is made once, a visibility never wider than the parent's, and a renewed session that comes back.
- OmasivUI tests: the filter, the counts' line, a text kept after a failure, and two users of one session that wait for each
  other.
- The user's check on a device: one like and one reply on each network, from an entry and from the Reader.
