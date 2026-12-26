# 0250: Several posts of the Reader are selected and marked together

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (asked for it from the parity list)
- Supersedes: nothing; adds to 0148
- Related: 0148, 0157, 0163, 0216

## Context

The Reader marked one post, or everything in a list. Pressroom can pick several. A collection's posts are already selected
in one way on the phone (ADR 0216).

## Decision

1. **Selecting is the same as in a collection's list**, on every device: "Select posts" in the list's menu, or "Select" on
   a post; a tap picks; the title counts; Select all and Done are in the bar.
2. **The capsule at the foot has "Mark as read" and "Mark as unread".** Each is off when it would change nothing. Marking
   ends the selection. Posts marked read stay in the list until it is shown again, as one that is opened does.
3. **Only posts in sight are marked.** A search or another list drops the ones that are gone from it, and another list ends
   the selection.
4. **A feed that refuses has its own posts put back**, and the others stay marked. The core takes one feed's at a time.
5. **Lists of people the user follows have no selection**: their posts have no read marks (ADR 0157).

The capsule and the tick were private to the collection's list. They are now shared (`selectionCapsule`, `SelectionMark`),
and both lists use them. The core is unchanged.

## Consequences

- Read marks still stay on the device.
- Saving several posts to the Library at once, which Pressroom has, is not part of this.
- Revisit if the Mac needs Shift-click, as the collection's table has.

## Alternatives considered

- **The system's edit mode**: the Mac has none, and the collection's list does not use it.

## Verification

`ReaderTests`: several posts of two feeds, one that needs no change, and a feed that refuses. How it looks on each device
is the user's check.
