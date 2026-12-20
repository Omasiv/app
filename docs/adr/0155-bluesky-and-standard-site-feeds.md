# 0155: Bluesky accounts and Standard.site publications are feeds

- Status: accepted
- Date: 2026-12-21
- Deciders: the user
- Related: 0017, 0066, 0067, 0091, 0148, 0152

## Context

The Reader kept subscriptions to these two kinds and could not fetch them (0066).

## Decision

1. **No sign-in.** Bluesky's public service answers for posts. A Standard.site document is read from its writer's own server, which is found
   from the account's identity with `core/atproto`.
2. **An account is followed by its DID**, so that a new handle changes nothing.
3. **A Bluesky feed has the account's own posts**, without replies and reposts. A post has no title. Its links, pictures, link card and quoted
   post become Markdown. A video shows its picture and opens on Bluesky.
4. **Accounts that ask to be shown only to people who are signed in are not followed**, and the app says why.
5. **A Standard.site feed has one publication's documents**, with their plain text. The formatted text has a different shape for each writing
   app, and is read from the page with "Read the whole page here".
6. **What finds them**: `@name`, a `.bsky.social` name, a bsky.app profile address, an `at://` address, and a site that names its publication.
   A site's RSS feed goes first, because it has the formatted text.
7. **The account's or publication's own picture is the feed's icon.**

## Consequences

- Both are asked for their newest 50 at each refresh, in full: they have no "not changed" answer.
- An account that posts more than 50 times between two refreshes loses the oldest.
- A subscription made before this with a handle goes on working until the handle changes.

## Not in this slice

The Standard.site directory in "Add a feed", a writer's threads, video in the app, and liking or replying.

## Verification

`atproto_test.go` in `core/reader`, and `TestReaderDiscoverThenAdd` in the bridge.
