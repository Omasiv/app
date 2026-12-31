# 0278: A reply can carry pictures, and an unfinished one stays on the device

- Status: accepted
- Date: 2026-12-31
- Deciders: the user (asked for pictures in replies, and for unfinished replies to be kept)
- Supersedes: none. Amends ADR 0254 (decision 6: a reply's text no longer goes when the app quits).
- Related: 0011, 0055, 0135, 0166, 0167, 0254, 0277

## Context

A tester's reply list showed no pictures, and a GIF from a library showed as its long address. A reply was drawn from inline
Markdown, which has no pictures. A reply could not carry one either. What was written stayed when the sheet closed, but was
lost when the app quit.

Both networks take four images on a post. Bluesky refuses one over 1,000,000 bytes, and most photos are larger. A photo's file
also says where and when it was taken.

## Decision

1. **Pictures of a reply are shown under its words,** with the view that opened posts use, at most
   half as wide as the column. A tap opens one. The post itself has its pictures at the full width. Those of a reply with a content warning
   are shown after Show, as its words are.
2. **A link to a `.gif` file is a picture.** The core makes it one, from the link's still picture. It does not move in the app: a
   tap opens the moving one.
3. **A reply carries up to four pictures,** each with an optional description, from Photos, the camera or a file. Pictures alone
   are a reply.
4. **The shell makes them ready.** Each is drawn again, at most 2,048 pixels a side and small enough for its network, so nothing of
   the photo's file goes out. Only a moving GIF for the Fediverse stays as it is. The core checks size and type before it uploads.
5. **The bytes do not cross the bridge.** `ConversationReply` names files in the shell's upload folder, as media uploads do.
6. **An unfinished reply is kept on the device** in `shell/reply-drafts`, a file for each and one for each picture, as notes keep
   theirs. It goes when the reply is sent, when it is emptied or discarded, and when its account is removed. It is not synced.
7. **Its key is kept with it,** before the first request, so a try after a quit makes no second reply.
8. **A post with an unfinished reply says Draft** beside its buttons.

## Consequences

- What was begun is not lost, and is found where it was begun.
- A draft for a post that has left the list is seen only when that post is opened again.
- A reply on the Fediverse whose pictures changed after a try with no answer is asked about: the first may be out.
- Revisit trigger: users write replies on one device and want them on another; or a network takes other limits.

## Alternatives considered

- **Bytes through the bridge**: no other upload does it, and four photos would be copied several times.
- **Resize in the core**: the core can't read HEIC, which is what an iPhone takes.
- **Play GIFs in place**: it asks a third service for a large file for each reply that is scrolled past.

## Verification

`TestBlueskyReplyCarriesPictures`, `TestFediverseReplyCarriesPictures` and `TestAGIFIsAPicture` in the core;
`ConversationTests` in OmasivUI (`aPictureIsAReply`, `anUnfinishedReplyIsThereAfterAQuit`,
`aPictureIsMadeSmallAndSaysNothingOfWhere`).
