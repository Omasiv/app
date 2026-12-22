# 0204: Skip and unlink on a post's Posted cards

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("start on skip and unlink on the posted cards")
- Supersedes: none
- Related: 0056 (per-entry cross-post skips), 0199 (cross-posting at publish), 0200 (the Posted view);
  Pressroom `ui/app/src/crosspost/CrossPostCards.tsx`

## Context

A post's Posted cards (ADR 0200) show each service the post goes to, and whether it is there. Two things Pressroom
does from those cards had no way in: telling one post not to go to a service (the `crosspost: {dest: false}` skip of
ADR 0056, which the core could read but nothing used), and forgetting a post's link to a service, for when the post was
deleted there, so the entry can be posted again.

## Decision

1. `CrossPostMark(collection, path, dest, change)` changes one published entry for one destination. `skip` sets
   `crosspost: {dest: false}`; `unskip` removes it, and the `crosspost` key when nothing is left; `unlink` removes the
   service's link key. Only those keys change; skip then unskip leaves the file byte-identical. A change already so
   writes nothing.
2. It commits straight to the publish branch and pushes, as posting writes its link, because the entry is published
   and a draft would only hold the change back. An entry with a draft is refused (`draftPending`); a publish branch that
   moved is `stale`.
3. `CrossPostPreviews` says, per destination, whether the entry skips it (`skipped`).
4. On the cards: a post not there yet can be skipped, or allowed again, from a menu; a post that is there has
   Remove Link…, which asks first and says the post itself stays on the service. The publish sheet does not tick a
   skipped destination, though it can still be ticked.

## Consequences

- A post can be kept off one service, and one deleted there can be posted again, without editing its frontmatter.

## Verification

`TestCrossPostMarkSkipsAndUnskipsLeavingTheFileAsItWas`, `TestCrossPostMarkUnlinksOnlyTheLink`,
`TestCrossPostMarkRefusesAPostWithADraft` (core/bridge); `PostedCardTests`, `CrossPublishTests` (OmasivUI).
