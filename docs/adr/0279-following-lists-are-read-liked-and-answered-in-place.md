# 0279: Lists of people the user follows are read, liked and answered in place

- Status: accepted
- Date: 2026-12-31
- Deciders: the user (chose the social row, in these lists only)
- Supersedes: none. Amends ADR 0157 (how its list looks) and ADR 0254 (decision 2: a post can also be answered from the list).
- Related: 0147, 0148, 0157, 0254, 0255, 0278

## Context

A tester asked for a feed that is quicker to look through and to act on. The lists of Bluesky and Fediverse accounts used the
row of a blog's feed: three lines, a small square picture, and nothing to tap but the post. Most of these posts are a few
lines long, and their text is all there is to read.

The timelines already say each post's counts and whether the user liked it. The core dropped both.

## Decision

1. **These lists have a row of their own:** who and when, up to eight lines, the picture across the row, and Reply and Like with
   their counts, then a menu. Lists of web feeds stay as they are.
2. **The core keeps what the network says of a post** as `social` on a Reader item: counts, the user's like, who sees it, and
   whether it takes replies. It is as old as the last reading that had the post. It has the picture's proportions too.
3. **A row asks the network nothing.** Its picture's room is known before the picture comes, so nothing moves.
4. **The buttons and the reply sheet are the conversation's.** A row and its open post share one `ConversationModel`, so a like in
   one is in the other.
5. **What the user did stays** until a newer reading of the list says something else.
6. **Every row has both buttons.** One that can't be used is dimmed: a like on the user's own post, a reply where they are off.
7. **A tall picture is cropped to a square** in the list. A tap on a picture opens all of it at full size, or
   its link when it is of a video, a GIF or a page.

## Consequences

- Most posts need not be opened.
- Fewer posts fit on a screen.
- Posts read before this have no buttons until their list is read again.
- Counts of older posts can be out of date, because a refresh stops at what it has. Opening a post reads them again.
- Revisit trigger: users ask for the row in web feeds, or to boost from it.

## Alternatives considered

- **The picture at half the row's width**: the user wants that for comments only.
- **Swipe or long press only**: the row stays short, but nothing shows that it can be done.
- **Cards with every picture**: slower to look through.
- **Reading each post's counts when it is shown**: a request for each row.

## Verification

`TestFollowingKeepsWhatTheNetworkSays` in the core; `aListedPostIsLikedAndAnsweredInItsRow` in OmasivUI. How it looks on each
device is checked by the user.
