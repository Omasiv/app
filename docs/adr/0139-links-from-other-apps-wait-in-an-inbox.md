# 0139: A link shared from another app waits in an inbox, and the app saves it

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0003, 0011, 0074, 0095, 0097, 0132

## Context

A link could be saved only by pasting it into the app. A share extension is a process of its own. The Library's write lock is inside
one process, the Library is in the app's own folder, and the core is large for an extension, whose memory the system limits.

## Decision

1. **The extension writes one small file for each link** to an inbox, in a folder that it shares with the app (an App Group). It uses no
   network, does not have the core, and has no sign-ins. It closes as soon as the file is written.
2. **The app takes the links in** when it starts, when it comes to the front and when the Library is opened, with the same save as for a
   pasted link (ADR 0074). Only the app writes to the Library.
3. **A file is deleted only after its link is saved.** If the app stops in between, the link is saved again, which changes the item that
   is there and does not make a second one. A note that is left empty does not replace an older note.
4. **Links wait** while the Library is not set up, and while the device is offline, because a save without a network keeps no title and no
   copy. The Links list shows the ones that wait, and the user can remove one.
5. **Links only**, with an optional note. Text, pictures and files are not taken. The extension is offered when there is at least one web
   address. The system's own rule with a maximum of one does not work, because Safari gives the same page twice.
6. **A debug build has its own App Group**, so it never takes a link meant for the real app (ADR 0097). The id is one build setting,
   `OMASIV_APP_GROUP`, which both entitlements and both Info.plist files read.

## Consequences

- The copy of a page is made when the app is next open, and not at the time of sharing.
- A page behind a sign-in has no copy, as with a pasted link. Taking the page's text from Safari can be added to the same file.
- `OmasivInbox` is a package with Foundation only, which the extension and the app share.

## Alternatives considered

- **Saving in the extension.** It needs the Library in the shared folder, a lock between processes, and the core in the extension.

## Verification

`LinkInboxTests` (OmasivInbox) and `SharedLinkTests` (OmasivUI). The App Group works only in a signed build, so sharing is checked by the
user on the devices.
