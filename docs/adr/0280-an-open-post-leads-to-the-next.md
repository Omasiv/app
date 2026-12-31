# 0280: An open post that covers its list leads to the next one

- Status: accepted
- Date: 2026-12-31
- Deciders: the user (chose all three ways)
- Supersedes: none
- Related: 0105, 0148, 0149, 0157, 0265, 0279; Pressroom's `mobile/app/article.tsx`

## Context

Where the Reader has one column, a post covers its list. To read the next post the user had to go back and find it, which makes a
list of unread posts slow. Pressroom has a swipe and arrows for this.

## Decision

1. **There are three ways to the next post,** each for another moment: a Next row at the end of the text, with the post's name; a
   swipe to the left anywhere on the post, and to the right for the one before; and arrows up and down in the bar, as in Mail.
2. **Only where a post covers its list.** Beside the list nothing changes.
3. **The order is the list's,** with its folder, filter and search. Posts that were just read stay in it, so the way back works.
4. **Each post is marked read when it is shown,** as one opened from the list is.
5. **Back goes to the list once,** at the last post shown. What was read stays there until the list is refreshed or changed.
6. **The swipe gives way** to the system's way back from the screen's edge, to a table that scrolls sideways, and to selected text.
   With no post in its direction it does nothing, so the system's own swipe back works there.
7. **The arrows go into ⋯ first** when the bar has no room (ADR 0265).
8. **After the last post** the row says so, and has a button back to the list.
9. **With Reduce Motion** posts change without a slide. The Mac has no swipe and no slide.
10. **Only the post changes, and not its bar.** One view stays for all of them, or the buttons would be drawn again each time.

## Consequences

- A list can be read from one end to the other without going back.
- A swipe to the right in the middle of a post goes to the post before, and not back to the list.
- Posts that come in while the user reads can be put before the open one.
- Revisit trigger: the swipe is taken for the way back, or the Library wants the same.

## Alternatives considered

- **Pages side by side in a scroll view**: the posts beside the open one would be loaded, and so marked read, before they are shown.
- **One way only**: the user found that the three do not get in each other's way.

## Verification

`aPostHasThoseBesideItInTheList` and `aSwipeGoesToTheNextPostOnlyWhenItIsMeant` in OmasivUI. The swipe and the bar are checked on
devices by the user.
