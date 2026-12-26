# 0221: What is typed during a publish is kept, as a new draft of the published post

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (asked for the fix)
- Supersedes: none
- Related: 0007, 0008, 0179, 0207, 0212, 0220

## Context

A publish takes a few seconds, and the editor stays open. A save made in that time was lost twice over: `site.Publish`
deleted the local draft after its push without checking that it was the one it had published, and the post's page then
read the post again over what was typed. ADR 0220 fixed the first fault for `Sync` only.

Keeping the draft alone is not enough. It starts from the commit before the publish, so it would clash with the post
just published, and it lacks the Standard.site link that the publish wrote into the file (ADR 0207).

## Decision

1. **A publish deletes a local draft only if it is still the one it published**, for one draft and for a batch. A save
   made meanwhile, by any window, stays as a draft.
2. **An open post holds its saves while its site publishes.** What was typed before is saved first. After the publish the
   post takes the published version as its base, and what was typed since is saved on it, as a new draft with only those
   changes. When the publish fails, saving goes on where it was.
3. **The page is not read again over text that could not be saved**; it says why instead.

## Consequences

- Publish shows again after a publish during which something was typed.
- A draft kept by point 1 alone (a save that did not go through an open post) meets the published version as a conflict,
  and the person chooses (ADR 0220).

## Alternatives considered

- **Lock the editor during a publish**: simple, but typing stops for seconds at a time.
- **Move the kept draft onto the publish commit in the core**: it would carry the whole file, without the link that the
  publish wrote into it.

## Verification

`core/site/choice_test.go` (a save during a publish, and during a batch, stays) and `PostDraftTests` (typing while held is
saved on the published version).
