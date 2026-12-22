# 0200: A post's sidebar shows where it was posted, and posts it later

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (chose a fourth view in the sidebar's switch, and no skip or unlink for now)
- Supersedes: none
- Related: 0185 (the post sidebar), 0199 (cross-posts at publish), Pressroom `ui/app/src/crosspost/CrossPostCards.tsx`

## Context

ADR 0199 sends an entry's cross-posts when it is published. A post not chosen then, or one that failed, had no way to
be sent later, and nothing showed where an entry had been posted.

## Decision

1. The post sidebar (Mac and iPad) gets a fourth view, **Posted**, beside Outline, Checklist and Links. It shows only
   when the post's collection posts somewhere.
2. One card per destination, from `CrossPostPreviews` on the published entry: its mode, and either the post it has
   (with its address, which opens it) or "Not posted" with **Post…**.
3. Post… opens the publish sheet of ADR 0199 without the publish step, for that one destination: the text can be
   edited, and the result is shown. It is disabled while the post has unpublished changes (posts send the published
   version, and the core refuses an entry a draft changes) or is not on the site yet.
4. Skipping a destination for one entry and removing an entry's link to its post, which Pressroom also had, are left
   out for now; each needs a core call first.

## Consequences

- An entry's posts are all visible and sendable from the post itself.
- The phone has no post sidebar; Posted is not on it yet.

## Verification

`PostedCardTests`, `CrossPublishTests` (OmasivUI).
