# 0189: A post's picture goes in the post's draft

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("start on pictures in posts"); the rule carried over from Pressroom
- Supersedes: none (ADR 0055's upload to the publish branch stays for the media library)
- Related: 0055, 0054, 0179, 0185, 0187; Pressroom `core/api/media.go` (`AddMedia`), `ui/editor/src/editor/images.ts`

## Context

The core stores an upload in a media target (ADR 0055): a repository file is committed straight to the publish branch.
That suits the media library, where a file is added on its own. A picture added while writing a post is part of that
post: committed to the publish branch it is live before the post is, and stays when the post's draft is discarded.
Pressroom's `AddMedia` committed a post's picture to the post's draft instead, which also claimed the post; publishing
shipped both, discarding removed both. An object-storage target was uploaded at once, the draft untouched.

## Decision

A picture added to a post goes in the post's draft:

1. **Core.** `media.AddToEntry` processes the file as an upload does (the target's maximum width, its name made free in
   the target's folder across the publish branch and every draft, LFS refused), then commits it in one draft commit
   with the post's file, which claims the post: the draft the post already has, checked against the base the editor
   opened, or a new one named for the post. The reply has the picture's address and path, and the draft's name and new
   revision, which is the post's new base. An object-storage target is uploaded at once and no draft is written.
2. **Bridge.** `MediaAddToEntry` takes the file from the shell's upload folder, as `MediaUploadFile` does (bytes do not
   cross the bridge), with the collection, path and base; its value is a `MediaAdded`.
3. **Post page (Mac and iPad).** A picture pasted or dropped into the text, or chosen from "Picture…" in the `/` menu,
   is saved first (the text waiting is flushed), then added; a placeholder line stands where it goes and becomes
   `![alt](address)`, the alt taken from the file's name. The editor takes the new base, so its next save does not
   conflict. A new post takes pictures once it has been made.

## Consequences

- Discarding a post's draft takes its pictures away; publishing ships them with the text.
- The picture's commit moves the post's base: the shell must take the reply's revision as the base.
- A site whose media are in object storage needs the device's storage keys; until the post page can ask for them, it
  says so and adds nothing.
- Revisit when the media library can hand a picture to a post (Pressroom's media dialog), or alt text needs its own field.

## Alternatives considered

- **The publish-branch upload (ADR 0055):** the picture would go live before the post and outlive a discarded draft.
- **A separate draft for the picture:** two drafts to publish for one post.

## Verification

`TestMediaAddToEntryGoesInThePostsDraft`, `TestMediaAddToEntryUsesThePostsDraftAndRefusesAStaleBase`,
`TestMediaAddToEntryRefusesAFileOutsideTheUploadFolder` (core/bridge); `PostPicturesTests` (OmasivUI).
