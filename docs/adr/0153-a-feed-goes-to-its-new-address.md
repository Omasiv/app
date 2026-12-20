# 0153: A feed goes to its new address with its posts

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0067, 0077, 0079, 0150

## Context

A refresh notes the address that a permanent redirect leads to, and nothing used it. The feed works until its site drops the redirect. A
feed's id, and those of its posts, come from its address (0066), so a changed address would lose the posts and the read marks.

## Decision

1. **The user decides.** "Manage feeds" says which feeds have a new address, and moves one of them or all. A refresh never changes a
   subscription, because a redirect can also be a mistake or come from a network's sign-in page.
2. **The new address is read first.** If it can't be read, nothing is changed for that feed, and the app says which one.
3. **The posts and read marks go along.** The same post is found by its link, or by its title and time. Posts that the feed no longer lists stay.
4. **Name, folder and options stay.** When the new address is followed already, the old subscription goes.
5. **One commit** for all the feeds that are moved together (`ReaderFollowMoves`).
6. **An import that is refused for an address names it** (0079).

## Consequences

- Another device gets the new address with the next sync. Its own read marks of that feed are not carried over, unless only a slash at the
  end changed.

## Alternatives considered

- **Moving by itself in a refresh**: nothing to do for the user, and no way to notice a wrong redirect.
- **An id that stays in the file**: simpler moves, and other devices would not agree on the ids of the feeds that are there now.

## Verification

`TestAFeedMovesWithItsPostsAndMarks` and `TestAFeedThatMovedByASlashKeepsItsID` in `core/reader`, `TestReaderFollowsAFeedThatMoved` and
`TestReaderImportOverTheBridge` in the bridge, and `ReaderTests` in OmasivUI.
