# 0229: A site's picture can be replaced and converted from its page

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose the ⋯ menu, the side-by-side sheet and the convert sheet, with WebP and AVIF)
- Supersedes: points 6 and 7 of 0055 on formats (a replacement of another format was refused; WebP was not writable)
- Related: 0055, 0056, 0058, 0224

## Context

The core could replace a picture and convert one (ADR 0055), and the media library had no way to ask for either
(ADR 0224). Since ADR 0058 the core also writes WebP and AVIF.

## Decision

1. **A ⋯ menu beside Copy Address and Delete has Replace and Convert**, for a published picture in the repository. A picture
   in a bucket, or only in a draft, has neither.
2. **Replace asks for a picture and shows the old and the new side by side.** Confirming changes the published site at
   once. The name and the address stay, so no post changes.
3. **A replacement in another format is converted to the old one's**, JPEG, PNG, WebP or AVIF, at most as wide as the target
   allows. The app cannot write SVG or GIF, so those are replaced only by their own kind.
4. **Convert offers JPEG, PNG, WebP and AVIF**, and says first how many posts get a draft and how many keep the old file
   because they have a draft already. Afterwards it names the ones that kept it: `MediaConvertResult` has `skipped`.
   SVG and GIF are not converted, as they would lose their shapes or their movement.
5. **Convert follows every reference the library counts as a use**: page addresses, encoded or in `<…>`, and paths relative
   to a bundle. The copy is beside the original, so only the file's name changes in such a reference.
6. **The copy gets the original's alt text**, saved as a draft like any alt text. Its focal point is not copied.

## Consequences

- The original stays after a conversion. It can be deleted once the drafts are published.
- A replaced picture can show in a browser as the old one until its cache ends, as the address is the same.
- `.jpg` and `.jpeg` are one format: a `.jpeg` file could not be replaced at all before.
- A conversion of a moving WebP or AVIF keeps one picture, or fails.
- A theme or page that names the original is not changed; only posts are.

## Alternatives considered

- **Both as buttons in the row**: seen sooner, but the row wraps on the iPhone.
- **A Convert submenu that runs at once**: quicker, but it makes drafts without saying so.
- **Replacing an object in a bucket**: it is written only when it does not exist (ADR 0015). Left for later.

## Verification

`core/media` (`TestReplaceKeepsTheNameAndTheFormat`, `TestConvertWritesEachFormatAndRefusesOthers`,
`TestConvertFollowsEveryFormOfReference`), `core/bridge` media tests, `PictureChangeTests`. A 2000 × 1333 photo took 0.6 s
to WebP and 1.6 s to AVIF on the Mac. Not yet checked on a device.
