# 0230: A post is copied to another site from its ⋯ menu, with its pictures

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose one short sheet, copying the pictures, and adapting the links)
- Supersedes: points 1, 3 and 5 of 0065 (pictures and links blocked the copy; mappings and values were passed in), and the
  media and reference parts of its point 7
- Related: 0065, 0211, 0222, 0226

## Context

The core copied only plain posts (ADR 0065), and no screen used it: one picture, relation or link to another page blocked
the copy. Pressroom asks for a destination, a mapping for each field and a choice for each group of files, in three steps.

## Decision

1. **"Copy to Another Site…" is in a post's ⋯ menu, under Duplicate**, when there is another site. One sheet, the same on
   every device, has the site, the collection and the name, then what comes along and what is left out. The post's edits are
   saved first, and a post with a draft is copied as its draft is.
2. **Fields go along by name and type.** Text, long text and a choice go into each other; a choice must be one the other
   field offers. The rest are named with the reason: no such field, another kind, a relation or data record, a group of
   fields. `slug`, `url`, `permalink` and `aliases` stay, as the copy has its own address. The keys of cross-posts stay too,
   without a mention.
3. **Pictures and files in the repository are copied into the same draft**, unchanged, under free names in the media folder
   the destination's field names, or its first. Nothing is live until the draft is published. One file may be 20 MB, and all
   of them 100 MB.
4. **When the other site has no such folder, or keeps it in Git LFS, they stay** and the copy uses their full web address.
   The sheet says how many. A whole web address, such as a bucket's, is never changed.
5. **Links to the source site become full web addresses**, from the live address in the site's settings. A link to another
   post's file becomes the address of its page. Template tags and `srcset` go along as they are, and the sheet says so.
6. **What cannot be resolved blocks the copy, with the reason**: a file the site does not have, a link with no live address
   set, a page whose address cannot be worked out, an unpublished picture that would have to stay.
7. **The core works the copy out twice**, for the review and again to write it, from the same code. `create` takes the
   review's three revisions and refuses as `stale` when a site changed; the sheet then shows the new review. The mapping and
   value parameters of ADR 0065 are gone, as no one chooses mappings.
8. **The copy opens on its site** over its collection, or over the site's Overview on the phone and the Duo.

## Consequences

- Required fields the copy lacks are found by Changes to publish (ADR 0226), not by the sheet. A file name made from a
  missing field refuses the copy.
- A picture's saved alt text and focal point in the media library are not copied; the alt text in the post is.
- Reviewing a post fetches its pictures when this device does not have them.
- Fields with different names have to be filled in by hand in the draft.

## Alternatives considered

- **Pressroom's three steps with a mapping for each field**: suits sites with differently named fields, but is long on the
  phone.
- **Always linking to the original pictures**: simpler, but the copy breaks when the first site changes.
- **An "originally published at" field**, as Pressroom has: left for later.

## Verification

`core/sitecopy` tests, `TestSiteCopyReviewThenCreate` in `core/bridge`, `CopyToSiteTests`. Not yet checked on a device or
between real sites.
