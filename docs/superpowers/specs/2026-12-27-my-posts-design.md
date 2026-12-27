# My Posts: design

- Date: 2026-12-27
- ADR: 0255
- Scope: a list of the user's own posts on Bluesky and the Fediverse, with their conversations, in the Reader, on iPhone, iPad,
  Mac and Duo
- Status: approved by the user (2026-12-27)

## Why

To see what people answered, the user has to open the entry in the editor and read it in a narrow panel. The user asked for a
better place for the social side, not tied to the editor, which also shows posts made in other apps.

## Decided by the user (2026-12-27)

- The accounts' own timelines, not only cross-posted entries, because there can be several accounts on a network.
- Filters: one or several accounts, and posts made with Omasiv or outside it.
- New replies are marked, so the device remembers how many were seen.
- The counts in the editor open the post in My Posts, in place of the conversation in the sidebar.

## Approaches

| Approach | Trade-off |
|---|---|
| Cross-posted entries only | Simple, but posts from other apps are missing |
| An inbox of replies | Needs reading in the background; belongs with Notifications |
| **The accounts' timelines, joined by the sites' links (chosen)** | Needs the matching, but shows everything once |

## Not in this slice

- Notifications, and any reading in the background.
- Writing a new post, or boosting, quoting, editing and deleting one.
- The user's replies to other people.
- dev.to and Micropub posts. The app can't read their replies.
- Searching My Posts, and keeping the posts for reading without a connection.

## What the user sees

### The list

```
Reader               My Posts                      [Filter] [⟳]
 My Posts     2       2 of 4 accounts · Omasiv          Clear
 Unread      14
 All posts            Working from train today. Travelling to…
 Following            webxsid · Bluesky, Fediverse · 23 Nov
 Folders              ↩ 3   ♡ 12                     2 new

                      Anyone else at the Delhi meetup?
                      Bluesky @sid · 21 Nov
                      ↩ 5   ♡ 8

                      Posts back to 3 Nov            Load Older
```

- **Where**: first in the Reader's lists, above Unread. In the sidebar on the Mac and the iPad, in the title's menu and the Reader's
  first page elsewhere. It is there when a Bluesky or Fediverse account is, also before the Reader has a repository or a feed.
- **Its number** is how many posts have new replies, as of the last time My Posts was read.
- **A row**: the entry's title, or the first words of the post; then the site and the networks, or the network and the account; then
  replies and likes, added over the copies that were read. "2 new" keeps its room, so nothing moves when it goes.
- **A content warning** is shown in place of the post's words, and a sensitive picture is not shown, as in the Reader.
- **Older posts** come with Load Older, one page from each account that has more. A button and not only scrolling: with a narrow
  filter, scrolling alone could ask for page after page and show nothing.

### The filter

A menu like the one for a collection's entries:

- **Accounts**: grouped by network, each ticked or not. None ticked is all of them. An account that is not ticked is not asked.
- **Posted from**: All, Omasiv, Elsewhere.
- **Site**: shown when more than one site cross-posts. It takes only Omasiv's posts.

A line above the list says what is on, with Clear. The choice is kept on the device. An account that was removed drops out of it.

### An open post

```
 Working from train today. Travelling to and from Delhi…    [Edit] [⋯]
 [picture]
 webxsid · 23 Nov
 ─────────────────────────────────────────────
 Conversation                                              ⟳
 All | Bluesky | Fediverse
 Bluesky     2 replies · 10 likes                   ♡   ↩ Reply
 Fediverse   1 reply · 2 likes                      ♡   ↩ Reply

 Ana · Bluesky · 2 hr ago
   Great shot!                                          ↩  ♡ 2
```

- **From Omasiv**: the finished entry, as Preview shows it, with every network it is on. Edit opens the editor.
- **From Elsewhere**: the post as the Reader draws it, with Open on Bluesky or on the account's server.
- **No replies**: "No replies yet" takes the counts' place on the network's line, so Reply is never alone on a line.
- **The buttons** are flat: Reply has its word and the accent colour, Like is a heart, and Refresh is beside the heading. Open on the
  network is in the page's bar, as it is about the post.
- **Who answers** is the account that made the post. There is nothing to choose.
- **A post that is gone** from its network keeps the entry's text, and says so in the conversation.

### From the editor

The Posted cards stay for posting, skipping and unlinking. The line of counts on a card opens the post in My Posts, with that network
chosen. The draft is saved first, as when the editor is left in any other way. That is on the Mac and the iPad. On the phone and the
Duo an open site takes the place of the app's tabs, so going to the Reader would close the editor. There the post's sheet closes,
and the same page opens in a sheet over the editor, without Edit (changed while building, 2026-12-27).

### When something is missing

| Case | What is shown |
|---|---|
| No Bluesky or Fediverse account | My Posts is not in the lists |
| One account can't be read | The others' posts, and a line naming that account and why |
| A Fediverse account without its sign-in here | The same line, with Sign In |
| No account could be read | The reason, and Try Again |
| Nothing matches the filter | "No posts match", with Clear, and Load Older when there are more |

## Rules

### Joining

- A post is an entry's when the entry links to it, on a site that is on this device: by its `at://` address on Bluesky, and
  by the server and ID on the Fediverse. An entry that has only a web address is matched by that.
- The row is an entry's row as soon as one of its posts was read. Its date is that of its newest post.
- If two entries link to the same post, the first by site and path has it.
- The links are read from the entries as this device has them. They are read again when a site's published revision changes, and
  this asks git's host for entries that are not on the device yet, as the Outbox's review does.

### Order and pages

Each account is read 40 posts at a time. An account with much to say reaches less far back than a quiet one, so the list ends at the
latest of the oldest posts read, among the accounts that have more. Load Older moves that line. So a post is never added above one
that is already on screen.

### New replies

- For each account the device keeps when My Posts was first read, and for each post how many replies had been seen.
- A post from before that first reading starts with its replies as seen, so the first visit does not mark everything. A later post
  starts at none.
- New is the count now less the count seen. Opening a row marks all its posts as seen, once their replies were read. A reply sent
  from the app is seen at once. One the user sends from another app is marked, because a count does not say whose it is.
- When a count goes down, the count seen goes down with it.
- The device keeps the newest 1,000 posts' counts. Removing an account removes its counts.

## How it is built

### Core

- `core/reader`: a page of one account's own posts, for each network, next to the pages of who it follows. It uses the same posts
  and the same drawing of them, and adds the counts, who sees the post and what it answers.
- `core/myposts` (new): joins the pages with the entries' links, orders and cuts the list, applies the filters, and keeps the
  counts seen in one file that it writes whole.
- `core/bridge/crosspost.go` finds an entry's links today. That part is shared, so both read a link in one way.

### Bridge and wire

| Call | What it gives |
|---|---|
| `MyPostsPage(network, account, server, token, from)` | One account's page: posts, counts, and where the next page starts. Bluesky's is read without a sign-in, so no session is used |
| `MyPostsLinks(dir, branch, prefix, username, token)` | One site's links from entries to posts |
| `MyPostsList(file, query)` | The rows, the line the list ends at, and how many posts have new replies. The query has the pages, the links and the filter |
| `MyPostsSee(file, seen)` | Marks replies as seen |
| `MyPostsForget(file, network, account)` | Drops the counts of an account that was removed |

The shell holds the pages while the app runs and passes them in, so the core keeps no state. A page needs no
`AccountQueue`: Bluesky's uses no session, and a fediverse token does not renew. Reading and answering a conversation still does.

### Shell

- `ReaderPlace.myPosts`, and a `MyPostsModel` beside `ReaderModel`. These posts are not Reader items: they are not stored, have no
  read marks and are not in the search.
- `MyPostsView` for the list, `MyPostPage` for an open post.
- `NotePreview`'s contents become a view of their own, so the post and its conversation scroll together.
- `ConversationView`, the panel's page, goes. `PostConversation`, the one under a Reader post, takes several places and their filter.
- The filters go in `DeviceSettings`.

## Which parts are used (AGENTS.md section 7)

| Piece | Uses |
|---|---|
| Two panes, phone and Duo | `AdaptiveScreen`, `ListPanel`, `twoPaneBar`, a new entry in the layout registry, as `ReaderView` |
| Row | the Reader's row, with the counts under it |
| Filter | the menu of `EntryFilterMenu`, and the line above a collection that says what is on |
| Networks in a conversation | `PillSegments` |
| Reply, like and Allow Likes | the parts of ADR 0254, unchanged |
| Reading | `syncBubble`; Refresh is `arrow.clockwise`, with a pull on touch |
| Messages | `StatusNote` |
| Load Older, Clear, Try Again | `pillStyle()` |
| Edit | `BarActionLabel` with `prominentActionStyle()` |

Pressroom is checked for a similar list before the phone's screens are built.

## Privacy

- Each account is asked only at its own server, and Bluesky at its public service or the account's own. Nothing goes anywhere else.
- The device keeps post addresses and numbers. No reply, name or picture of another person is saved.
- Sign-ins stay in the shell (ADR 0011).

## Tests

- **Core**: joining by address, ID and web address; two entries with one post; the order and the end of the list with a busy and a
  quiet account; each filter and two together; self-replies, boosts and private mentions left out; counts on a first visit, after
  a new reply, after a deleted one and past 1,000; the list without its counts when they can't be kept.
- **Shell**: the filter's line, a removed account in a saved filter, one account failing, the row's words, and the place the
  editor's counts open.
- No test uses the network.

## Steps

1. Core: the pages, the links, the list and the counts seen, with the bridge and the wire types.
2. Shell: the list with its filters, on all devices.
3. Shell: the open post, the shared conversation, and the way in from the editor. The panel's conversation goes.
4. The user's check on real accounts.
