# Conversations: design

- Date: 2026-12-27
- ADR: 0254
- Scope: replies, counts, Like and Reply for Bluesky and the Fediverse, on the user's own posts and in the Reader, on
  iPhone, iPad, Mac and Duo
- Status: approved by the user (2026-12-27)

## Why

A post goes out to Bluesky and the Fediverse, and what people answer is only seen in two other apps. In the Reader, a post
from someone the user follows can be read but not answered. Pressroom shows the Fediverse's replies on an entry, and has
Like and Comment for Bluesky in its Reader: two half features in two places. The user asked for both networks together.

## Decided by the user (2026-12-27)

- Both networks, for reading replies and for reacting, in one piece of work.
- On the user's own posts: one conversation for both networks, opened from a line of counts on the Posted card (option A).
- In the Reader too, on posts from Bluesky and the Fediverse.

## Goals

- Everything said about a post is read in one place, whichever network it was said on.
- Answering and liking need no other app.
- A reply is never sent twice, and its text is never lost to a failed request.

## Not in this slice

- Boosting, reposting and quoting. Their counts are shown.
- Deleting or editing a reply. It is done on the network. Pictures in a reply.
- An inbox over all posts, and any reading in the background. They belong with Notifications.
- Comments on dev.to and Micropub sites.
- Reader posts that come from web feeds (RSS, Atom, JSON Feed), a Mastodon account's RSS feed among them, and Standard.site
  posts. A Standard.site post that names its Bluesky post could be added later with the same parts.

## What the user sees

### On the user's own post

```
Posted                             ‹ Conversation
 Bluesky          Automatically     All | Bluesky | Fediverse
   ✓ Posted                         Ana · Bluesky · 2 h
   bsky.app/…/3kab                    Great post!
   3 replies · 12 likes  ›            ♡ 2   Reply
 Fediverse        Ask                 │ You · 1 h
   ✓ Posted                           │   Thank you!
   mastodon.social/…/41              Ben · Fediverse · 5 h
   1 reply · 4 likes  ›                How did you…
                                       ♡   Reply
                                    ───────────────────────
                                    Bluesky     12 likes, 2 reposts  [Reply]
                                    Fediverse   4 likes, 1 boost     [Reply]
```

- **The line of counts** is on the card of each network that has the post. It is read when the Posted view opens. Until the
  answer is there, and when it can't be had, the line says "Conversation", so nothing moves. It opens the conversation with
  that network chosen.
- **The conversation** takes the Posted view's place in the same panel, with one way back. On the iPhone and the closed Duo
  the panel is the post's sheet, as now.
- **All, Bluesky, Fediverse** filter it. With one network there is no filter.
- **Order:** the direct replies of both networks, oldest first, each followed by its own answers, indented. A thread is never
  mixed with another network's.
- **A reply** has its writer, its network, its time, its text, and Like and Reply. The user's own say "You" and have no Like.
  A tap on the writer opens the reply on its network.
- **Under the replies** each network has its counts and a Reply to the post itself.
- **Refresh** is a pull on touch and a button in the panel. Work shows as `syncBubble`.

### In the Reader

A Bluesky or Fediverse post gets the same conversation under its text, where a Hacker News discussion is now: the counts, Like
and Reply for the post, then the replies. It is read when the post is opened, as the discussion is. Other posts are as they
are today.

### Writing a reply

A sheet with whom it answers and the start of their text, the user's account, the text, and the characters that are left.

- **The account:** on the user's own post, the one that posted it. In a feed of who an account follows, that account. In a feed
  of one Bluesky account, the only signed-in account, or a choice when there are several; the choice is remembered on the
  device.
- **The length** is 300 characters on Bluesky, and what the server says on the Fediverse.
- **On the Fediverse** the text starts with the writer's name (`@ana@example.social`), because the server tells only people
  who are named. A reply goes to the same people as the post it answers, never to more, and the sheet says to whom. A
  content warning is kept.
- **Send** keeps the sheet open until the network has the reply. Then it closes, and the reply is in the thread. A failure is
  said in the sheet, with the text still there.
- **Closing the sheet** keeps the text for that post until it is sent or the app quits.

### Like

One tap likes, a second takes it back. The heart changes at once, and changes back with a message if the network refuses. A
heart is filled for a like made anywhere, not only in Omasiv.

### When something is missing

| State | What is shown |
|---|---|
| No replies yet | "No replies yet.", with the counts and Reply |
| No sign-in on this device | Bluesky: the conversation without Like and Reply. Fediverse: "Sign in to see replies". Both with Sign In |
| The sign-in is from before this | Everything but Like. Allow Likes is once, with the post's counts and not on each reply, and opens the sign-in again |
| The post was deleted | "This post is no longer on Bluesky." |
| The post is on an earlier server | "This post is on example.social, and you are signed in to another server.", with a link |
| One network can't be reached | Its message, with Try Again; the other network's replies are shown |
| The writer turned replies off | No Reply, and "Replies are turned off." |
| A reply by someone who shows posts only to signed-in people, while signed out | "Shown only to people who are signed in to Bluesky." |
| A blocked or deleted reply with answers | Fediverse: "Not available", so that its answers keep their place. Bluesky does not send them, so it is left out |
| A reply with a content warning | The warning, with Show |

## What each network gives

| | Bluesky | Fediverse |
|---|---|---|
| Replies and counts | `app.bsky.feed.getPostThread`, with no sign-in or with one | `GET /api/v1/statuses/:id` and `/context` |
| Whether the user liked it | `viewer.like`, only when signed in | `favourited` |
| Like, and take it back | create and delete an `app.bsky.feed.like` record | `/favourite` and `/unfavourite` |
| Reply | an `app.bsky.feed.post` with its `root` and `parent` | `POST /api/v1/statuses` with `in_reply_to_id` |
| Permission already asked for | posts | posts |
| Permission to add | likes, and `getPostThread` | `write:favourites` |

Both sign-ins must be made again for Like. Bluesky's asks for `getPostThread` at the same time: with it the answer has the
user's own likes and leaves out who they blocked. Without it the core reads the public answer.

## How it is built

### Core

- **`core/conversation`**: one shape for both networks, and the only place that knows how a thread is ordered. A thread has its
  counts, whether it is liked, whether it can be liked and answered, and a flat list of replies with a depth, as
  `clip`'s Hacker News thread has. It keeps 500 replies and says when it left some out.
- **Text** goes through the code that the Reader has for posts of both networks, so a reply is Markdown with no markup of the
  server's, and a content warning is kept apart from the text.
- **`core/atproto`** gains a read of a thread, and the new scope. **`core/fediverse`** gains the favourite calls, the reply's
  fields in `PostInput`, and `favourited`, the parent's ID, the visibility and the warning in what it reads.
- **`fediversepost.Read`**, which nothing calls, is removed. Its rules (a deleted post, a post on an earlier server) move to
  `core/conversation`.
- **The Reader's items** gain `ref`: the post's address on its network (`at://…`, or the server's own ID for it). The stored ID is
  a hash and can't be used to ask. An item without one has no conversation until its feed is read again.

### Bridge and wire

Four calls: read a conversation, like, make a reply's key, and reply. Each takes the account and its secret, as the others do,
and gives back a Bluesky session that was renewed, also with an error. The core keeps nothing: no thread, no like, no reply.
What an entry's posts are called on their networks comes with its cross-post previews (`postId`, and `postElsewhere` for a post on
an earlier server).

### Shell

- **One user of a session at a time.** A Bluesky session renews only once, so the Outbox, the Reader and conversations must
  not use one account at the same moment. `AppModel` gets one queue for each account, and all three go through it. So do
  publishing and Standard.site's changes, which renew the same session.
- **`ConversationModel`** reads, likes and replies for a list of references. The panel gives it one for each network, and the
  Reader gives it one.
- **`ConversationView`** draws the thread. The Hacker News discussion uses its rows, in place of its own.

### Never twice

A reply gets its key when its sheet opens, and the key stays with the text until it is sent. On Bluesky it is the record's own
name, so a second request writes the same record. On the Fediverse it is the `Idempotency-Key`, which the server keeps for
about an hour. There, a changed text gets another key, and after a request with no answer the conversation is read first: a
reply of the user's with that text counts as sent.

## Which parts are used (AGENTS.md section 7)

| Piece | Component |
|---|---|
| Filter by network | `PillSegments` |
| Like and Reply on the post, Allow Likes | pills in `RowWithActions`, at the end of the line they belong to |
| Like and Reply on each reply | `flatIconStyle()`: symbols with no surface, so that the words stand out |
| Sign In, Try Again | `pillStyle()` |
| Refresh and Open in the Reader | `PanelTitle`'s buttons |
| Back from the conversation | `PanelTitle`'s back |
| Work | `syncBubble` |
| Refresh | `arrow.clockwise`, and `.refreshable` |
| The reply sheet | `formSheet` |
| Messages | `StatusNote` |
| The thread | the rows of the Reader's Hacker News discussion, made shared |

On the Duo, the conversation is in the panel's pane, half open and flat, and never on the crease.

## Privacy

- Opening a conversation tells that network which post is being read, from the user's account when there is one. Nothing is
  read before the Posted view or a Reader post is opened.
- Writers' pictures are not loaded.
- Nothing goes into the site's repository, the Reader's repository or iCloud. Logs have no text of replies.

## Tests

- **Core:** threads from both networks in one order; every row of "When something is missing"; a like that is taken back; a reply
  under a reply; the visibility never wider than the parent's; the same key twice makes one reply; a session renewed during a
  failed call comes back; a server's markup never comes through. All against `fakepds` and an `httptest` server.
- **App:** the filter and the order; the counts' line before, with and without an answer; the account of a reply; a text kept
  after a failure; a like that is refused; two users of one Bluesky session wait for each other.
- **The user's check:** one like and one reply on each network, from a post and from the Reader, on the phone and the Mac.

## Steps

1. **Core:** threads, likes, replies, the Reader's `ref`, bridge and wire.
2. **The user's own posts:** the queue for each account, the line of counts, the conversation, the reply sheet, the sign-ins.
3. **The Reader:** the same view under a post.

Before a release, the app's file on omasiv.com must have the new Bluesky permission (ADR 0129), or a sign-in is refused.
