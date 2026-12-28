# 0264: The phone's Library and Reader open on their lists

- Status: accepted
- Date: 2026-12-28
- Deciders: Siddharth Mittal
- Supersedes: point 3 of 0163 and, for the phone and the Duo, the end of point 2 of 0168 (they opened on the list that was open last);
  for the phone and the Duo, the pill of point 4 of 0188
- Related: 0147, 0188, 0215, 0263

## Context

On the phone the Library and the Reader showed their lists for a moment and then slid the last used one in over them. The page
jumped each time the app started. This is the revisit trigger of 0163.

In focus mode the pill with Exit was over the post's title on the phone, where the title is at the top of the page.

## Decision

1. **The Library opens on its lists and the Reader on its feeds**, on the phone and the Duo. Nothing slides in by itself. The last
   list is no longer kept for them. While the app runs, a tab stays where it was left.
2. A menu item that starts something in the Library still opens its list, and a notification about replies opens My Posts.
3. The Mac and the iPad stay as they were: the sidebar's Library row opens the list that was open last.
4. **On the phone and the Duo focus mode is left with a button in the bar**, "Exit Focus". The pill stays on the Mac and the iPad.

## Consequences

- Going on with the last list takes one tap more after a start.

## Verification

The OmasivUI tests and the iOS and Mac builds. The user checks the start of both tabs and focus mode on the phone.
