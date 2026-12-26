# 0235: A site's picture is edited on its own page, and saved as a copy, into the posts or over the original

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose where it opens, the four tools, and the three ways to save)
- Related: 0055, 0056, 0058, 0224, 0229; Pressroom ADRs 0039, 0049, 0065 and 0077

## Context

The core could turn, crop, resize, frame and encode a picture (ADR 0056), but nothing in the app asked for it, and it could
save an edit only as a copy that no post used.

## Decision

1. **"Edit…" is first in a picture's ⋯ menu.** The editor fills the screen on the iPhone, iPad and Duo, and is a large sheet
   on the Mac. It is there for a published JPEG, PNG, WebP or AVIF, in the repository or in a bucket.
2. **The picture has the room, and four tools are in a bar at the bottom**: Crop, Size, Frame and Format. The open tool's
   controls are over the bar. One button undoes everything.
   - **Crop:** drag a corner or the box, choose a shape, turn or flip. A turn or a flip takes the crop along.
   - **Size:** a width, never larger than the picture. The shape is kept: a picture is not stretched.
   - **Frame:** a size, padding, the corners of the frame and of the picture, and a colour or a ready-made gradient.
   - **Format:** a format, its quality, and lossless for WebP and AVIF.
3. **The app draws the edit, and the core makes the file on Save.** The app computes the sizes as the core does and sends
   the core the steps, not pixels. The drawing shows the result's shape and colours, not the losses of its format.
4. **Save asks each time**, and says how many posts change:
   - **Save a Copy** keeps the original, and no post changes.
   - **Save and Update Posts** also gives each post that uses the picture a draft that uses the copy. A post that has a draft
     already is left alone and named afterwards, as in Convert (ADR 0229). Offered when a post would change.
   - **Replace the Original** keeps the name, so every post shows the edit at once. Offered while the format is the
     original's.
5. **A picture in a bucket is only saved as a copy**, as objects are never written over (ADR 0015).
6. **A copy gets the original's alt text**, as a draft.
7. `MediaSaveEdit` takes `how`, "copy", "update" or "replace", and replies with a `MediaConvertResult`.

## Consequences

- The sizes are computed in Go and in Swift. A change to a step in one needs the other; tests hold the Swift side.
- Every save encodes the picture again. One that keeps its format is saved at quality 92 to lose little.
- An animated picture and one over 40 million pixels are refused before editing, as the core keeps one frame and has that
  limit.
- The core reads no colour profile, so a wide-colour photo can come out a little duller, as in a conversion.

## Not included

- Editing a picture before it is added to a post or the library. The same page can do it later.
- A typed width or frame size, own gradients, and comparing with the original.

## Alternatives considered

- **A window of its own on the Mac**, as Pressroom has: the library stays in view, but it needs its own handling of unsaved
  edits and of quitting.
- **Crop, turn and size only**: enough for most photos, but not for framed screenshots and link cards.
- **Always a copy**: the safest, but each post is then changed by hand.

## Verification

`TestSaveEditInEntriesPointsThePostsAtTheCopy` and `TestReplaceWithEditKeepsTheNameAndTheFormat` in `core/media`,
`TestMediaSaveEditRefusesWhatItCannotDo` in `core/bridge`, `PictureEditTests`. Not yet checked on a device.
