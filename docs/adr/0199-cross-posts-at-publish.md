# 0199: Publishing an entry offers its cross-posts, then sends them

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (chose "Publish sheet" over posting without a review step, and the entry panel's cards later)
- Supersedes: none
- Related: 0197 (the Open web settings), 0018, Pressroom `ui/app/src/crosspost/CrossPublishRows.tsx` (ADR 0060 there)

## Context

ADR 0197 saves, per collection, whether a destination posts automatically, asks on each publish, or is off. Nothing
used it: Publish on an entry was a plain confirmation. The core can already suggest and send each service's post, but
its suggestions read the publish branch, so a new entry, which exists only in its draft, could not be previewed before
it is published; and posting refuses an entry a draft still changes, or one already posted.

## Decision

1. **The publish sheet.** When the entry's collection posts anywhere, Publish opens a form sheet in place of the
   alert: one row per destination, as Pressroom had. "Automatically" rows start on and can be skipped for this entry;
   "Ask on each publish" rows start off. A row shows the post text with its count against the service's limit (dev.to:
   the whole article, as a draft or published), can be edited for this entry, and says when the account is signed out,
   the text is over the limit, or the entry is already posted there (that row is off and cannot be switched on).
   Sites and collections that post nowhere keep the alert.
2. **Previews from the draft.** `CrossPostPreviews(…, draft, collection, path)` reads the site as the draft will
   publish it (`content.Snapshot.AsPublished`) and returns every destination the collection posts to, with its mode,
   text, count, limit, images, warnings and the post it already has. `CrossPostCount(dest, text)` counts edited text
   the way the service does.
3. **Order.** The entry publishes first. Then each chosen destination is posted with the existing post calls, one
   after the other, and the sheet shows each result. A failed post does not undo the publish; it is shown with its
   reason, and can be posted later.
4. The entry panel's record of where an entry was posted, with a way to post later, is a later step.

## Consequences

- Nothing is posted without the author seeing the text, including automatic posts.
- A preview reads the draft's own files; a file the draft did not change and this device has not fetched is fetched
  from the publish branch's revision.

## Verification

`TestAsPublishedReadsTheDraftsFiles` (core/content); `TestCrossPostPreviewsReadTheDraft`,
`TestCrossPostCountCountsLinksAsTheServiceDoes` (core/bridge); `CrossPublishTests` (OmasivUI).
