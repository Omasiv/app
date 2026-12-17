# 0030: Post images and card thumbnails

- Status: accepted (tested against the fake PDS and an in-process HTTP server; no real Bluesky account or CDN used)
- Date: 2026-12-17
- Related: ADR 0028 (Bluesky posting), pressroom ADR 0016 and `crosspost_images.go`

## Context

A post carries either images (up to four, with alt text) or a link card, and a card can have a thumbnail. Pressroom
finds the body's images, reads them from the site or from a web address, skips and reports those it cannot use, and
uploads them. It takes the card thumbnail from an image field of the entry. The fediverse posts the same images, so
this is shared, not Bluesky-only.

## Decision

1. **`core/postmedia` holds the pipeline:** `Images` finds the body's Markdown images (first four, in order, once,
   no data URIs, a file name standing in for alt text dropped); `Problems` says, per image, why it would be left out
   (missing from the site, over the limit); `Fetch` reads the images from the site or from a web address (http and
   https only, a size limit enforced while reading, a non-image skipped); `Thumb` finds the card thumbnail from the
   entry's image fields; `LeftOut` writes the note on a post that went without some images.
2. **Limits:** Bluesky takes one million bytes per image and a card thumbnail (`standardsite.MaxThumbBytes`);
   the fediverse's limit is eight megabytes (`MaxFediverseImage`), for the next slice.
3. **One embed per post.** With images, the images take the card's place and the link goes at the end of the text
   (when the card was asked for and the link is not already there). Without images, a card is attached, with its
   thumbnail uploaded when the entry has one.
4. **A failed image upload stops the post** with an error, since a post without an image the user asked for is not
   what they asked to post. A failed thumbnail upload does not: the card posts without its thumbnail.
5. **Reads go through `Ensure`** (ADR 0028): the image and thumbnail files are fetched before they are read, because
   a blob-free clone holds only fetched files.
6. **The preview** lists each body image with its problem, and the card's thumbnail path, so the user sees what will
   go before posting. Each image's problem is matched to it by position.

## Consequences

- A post reports the images it left out in `LeftOut`, and the caller can show it.
- Remote images are fetched by the core at post time. Only http and https are read, with a timeout and a size limit,
  and the address is only the one the entry's Markdown gives.

## Not included

- Auto posting with images (held, per the user's instruction for this slice).
- Images for replies and reactions.
- Re-encoding images (for example, to fit the limit). An image over the limit is left out and reported.

## Verification

- `go test ./postmedia`: the first four images, in order, once, with data URIs skipped; alt text kept or dropped;
  problems per image (missing, over the limit); reads from the site, under `static/`, and skipping text and missing
  files with the note; a remote image read through an HTTP server; other schemes and over-size downloads refused;
  the thumbnail chosen from the image fields; `Ensure` run before a read.
- `go test ./bluesky`: a post with images carries the image embed, the link in its text, and the note of what was
  left out; a card post carries the external embed with its thumbnail; the preview lists the images with their
  problems and the thumbnail.
