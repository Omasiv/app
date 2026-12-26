# 0242: Health lists related posts that are gone

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (asked for Pressroom's check)
- Supersedes: nothing; adds a check to 0063
- Related: 0063, 0080, 0124, 0228, 0231; Pressroom's ADR 0030 and `health_relations.go`

## Context

A `relation` field stores another post's path, and moving, renaming or deleting that post does not change it (ADR 0228).
The post's own fields mark such a value Missing, but only once the post is open. Pressroom's Health listed them all.

## Decision

1. **The overview has a `relation` check**: a relation, or an item of a list of them, that names no entry of the field's
   collection. Relations inside an object are checked too. The issue has the post, the field and the value.
2. **A post that is only in a draft counts as there**, as it does in the field's own list (ADR 0228).
3. **A collection too long to list in full is not checked against**, since a post that is not in the list may exist.
4. **Health shows them as "Missing related posts"**, after the broken links and with the things that are broken. A row opens
   the post in its fields (ADR 0231).

## Consequences

- A site whose posts were renamed can show new problems after this update. They were there before.
- A `ref` field's data record is not checked.
- Revisit trigger: the user wants renaming a post to update the posts that point at it.

## Alternatives considered

- **Rewriting relations when a post moves**: it would draft changes to posts the person did not open.

## Verification

`TestOverviewReportsRelationsToEntriesThatAreGone`, `TestARelationToAListThatWasCutShortIsNotReported` and
`HealthReportTests`. Not yet checked on a device.
