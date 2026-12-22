# 0212: A site's waiting drafts publish together, in one push

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0008, 0081, 0088, 0207; Pressroom ADR 0087

## Context

Each page and post of a site publishes its own draft (`site.Publish`, one push each). With several drafts waiting (a post, the media settings, the public folder), the host gets one push per draft, and a site that deploys on push builds once for each. Pressroom's phone shows a pill with the site's unpublished changes and publishes all of them in one push (its ADR 0087). Omasiv had no way to.

## Decision

1. **One push, one commit per draft.** `site.PublishBatch(names, opts)` squashes each draft onto the one before it, in the order given, and pushes the publish branch with every draft's deletion at once, on the same retry loop as `Publish`. Each draft keeps its own commit and message, so the history still says what each change was. `site.Publish` and `PublishBatch` share the squash (`squash`).
2. **All or nothing.** A draft that moved since its expected tip (`draftMoved`), breaks a field rule (`rulesFailed`, checked for every draft first) or changes a path the publish branch or an earlier draft of the batch changed (`conflict`, naming the draft) refuses the whole batch. Nothing is pushed and no draft is dropped. A batch takes no conflict choices: that draft is published alone, where the choice is made.
3. **The same follow-up as a single publish.** Each draft's Standard.site links go in its own commit and its records are written after the push (ADR 0207). The build marker goes in the last commit only, since the batch is one deploy (ADR 0088).
4. **The bridge.** `PublishBatch(…, draftsJSON, …)` takes a list of `wire.PublishBatchDraft` (draft, expected tip, message); `Value` is the last commit and `DetailJSON` the records, as `Publish` gives.

## Consequences

- A site with several waiting changes builds once.
- One conflicting draft holds back the others; the person publishes it alone, then the rest.
- Discarding stays per draft.
- The app shows a pill in the site's toolbar with the count of waiting drafts. It opens a sheet listing them, where each draft can be published or discarded alone, or all published or discarded at once, as on Pressroom's phone.
- Revisit trigger: batches that often fail on one draft, which would argue for publishing what can go.

## Alternatives considered

- **One push per draft, in a loop**: as many builds as drafts, and a failure halfway leaves some published.
- **One squash commit for all drafts**: the history would lose what each change was.

## Verification

`core/site/publish_batch_test.go` (one commit per draft in order, one push, drafts deleted; refusals for an overlapping file, a host change and a moved draft leave the publish branch and the drafts as they were) and `core/bridge/publish_batch_test.go`.
