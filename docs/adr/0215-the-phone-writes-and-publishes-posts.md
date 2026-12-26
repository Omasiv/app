# 0215: The phone writes and publishes posts, from a bar of three

- Status: accepted
- Date: 2026-12-26
- Deciders: Siddharth Mittal (chose the bar)
- Supersedes: the parts of 0184, 0186 and 0188 that leave the phone and the Duo without New Post, a post's actions and
  focus mode; the part of 0205 that keeps Fields as a button of its own
- Related: 0136, 0166, 0179, 0189, 0199, 0205, 0214; Pressroom `mobile/app/editor/[target].tsx`,
  `mobile/src/editor/EntryPane.tsx`

## Context

On the phone a post could be edited but not published, discarded or deleted from its page, and a new one could not be
started. Its bar had the post sheet, Fields and Open on the Web. Fields opened as the system's bare inspector sheet, with no
title and no Done. A picture could only be pasted in. Pressroom's phone editor has one main action, a ⋯ menu, and the
fields as a section of its entry pane.

## Decision

On the iPhone and every Duo posture:

1. **A post's bar has three things:** the main action of ADR 0186 (Publish, or Publish Deletion), the button that opens
   the post's sheet, and a ⋯ menu.
2. **The ⋯ menu** has the reading options, Focus Mode, Keep the Post (when a draft deletes it), Discard Draft, Delete…
   and Open on the Web. What each does, asks and offers is the same as on the Mac and the iPad; publishing opens the
   cross-post sheet when the collection posts anywhere (ADR 0199).
3. **Fields is a view of the post's sheet**, after the others. A checklist item about the fields goes to it.
4. **Focus mode works as on the iPad** (ADR 0188). There is no sidebar to fold.
5. **A collection's list has New Post**, a plus in the bar and a button on an empty list (ADR 0184).
6. **The bar above the keyboard has Add a Picture**, which asks for the photo library, the camera or a file, as the
   Library does. The picture goes in the post's draft (ADR 0189).

## Consequences

- A post can go from first word to the site on the phone.
- Fields is one tap further away than its own button was.
- The `/` menu stays on the Mac and the iPad; the phone formats and adds pictures from the bar above the keyboard.
- Revisit trigger: the phone needs Pressroom's undo and redo in the bar while writing.

## Alternatives considered

- **Fields as its own button**: a fourth item in a phone's bar beside a word-long pill.

## Verification

`PostPanelTests` (the sheet offers Fields, the sidebar does not), the OmasivUI tests, and the iOS and Mac builds. The user
checks writing, publishing and pictures on the iPhone and the Duo.
