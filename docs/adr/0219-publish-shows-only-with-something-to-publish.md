# 0219: A post's bar shows Publish only when there is something to publish

- Status: accepted
- Date: 2026-12-26
- Deciders: Siddharth Mittal
- Supersedes: the part of 0186 that shows Publish disabled when the post has no draft, and 0215's use of it on the phone
- Related: 0179, 0186, 0215

## Context

A published post with no edits had a Publish button that could not be used. On the Duo it took a place in the rail, and its
arrow did not say why it was faded.

## Decision

On every target the main action of a post's bar is there only while the post has a draft: Publish, or Publish Deletion
(with Keep the Post beside it on the Mac and the iPad). It appears when the first edit is saved to the draft, and goes when
the draft is published or discarded.

## Consequences

- The button's presence says that something waits to be published.
- The other buttons move when it comes and goes.
- Revisit trigger: that movement gets in the way while writing.

## Alternatives considered

- **Keep it disabled, with a tooltip**: the phone and the Duo show no tooltips.

## Verification

`PostActionsTests` (the main action by state), the OmasivUI tests, and the iOS and Mac builds. The user checks the bar.
