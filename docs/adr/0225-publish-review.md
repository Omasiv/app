# 0225: Publish shows what changes first, and the waiting changes are ticked

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose one sheet for every post, ticks in the list, and no message field)
- Supersedes: the yes/no question before a publish (0186, 0199), and the buttons on each row of Changes to publish (0212)
- Related: 0081, 0199, 0200, 0212, 0220, 0221, 0222

## Context

Publish asked "Publish this post?" and said nothing about what would go out. A broken field rule or a file that had also
changed on the site was only found when the publish was refused. The site's waiting changes went one at a time or all at
once. Pressroom reviews a draft before it publishes.

## Decision

1. **One Publish sheet for every post**, on every device. From the top: what to fix first, a warning about files that also
   changed on the site, what changes (fields old over new, lines removed and added), the draft's other files with their
   sizes, then the cross-posts (ADR 0199). A deletion uses it too, without cross-posts. Post in the sidebar (ADR 0200) opens
   it with only the cross-posts.
2. **Publish is off while a field rule is broken.** A problem's row closes the sheet and opens the post's fields.
3. **Publish sends the version that was shown.** If the draft has moved since, nothing is published, and the sheet reads it
   again.
4. **Changes to publish has a tick on each change**, all on at first. The button reads "Publish All", or "Publish 2" once
   some are off. A change opens in the same sheet as its review, with Publish and Discard for that one.
5. **There is no commit message field.** The automatic message stays.
6. **The core has one new read, `DraftReview`.** It gives the draft's tip, its entries before and after, its other files as
   added, changed or deleted, and the rules it breaks, from the same check that Publish makes (ADR 0081). A renamed post is
   one change. Settings and other text files up to 64 KB have their text; pictures only their name and size.

## Consequences

- The review compares with the site as of the last sync. Publish fetches first, so a newer change on the site is still found
  then, and the versions are chosen as before (ADR 0220).
- If the review can't be read, the sheet says why and Publish still works, because the core checks the draft again.
- A change longer than 200 lines is cut short, with a count of the rest.
- In Changes to publish a broken rule is named, but its row doesn't open the post.

## Alternatives considered

- **Keep the question and add a "Review" button**: the review would be missed by whoever needs it.
- **A select mode for the list**: one more step, when publishing everything is the usual case.

## Verification

`core/site` (`TestChangesSaysWhatAPublishWouldDo`), `core/content` (`review_test.go`), `core/bridge`
(`TestDraftReviewGivesTheTipAndBothVersions`), `PublishReviewTests` and `ChangesToPublishTests`. Not yet checked on a device.
