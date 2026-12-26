# 0226: A broken rule in Changes to publish opens its post

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (asked for it)
- Supersedes: the last consequence of 0225 (the row did nothing there)
- Related: 0081, 0212, 0223, 0225

## Context

A change's review names the field rules that hold it back. On the post's own page such a row goes to the field. In Changes
to publish, which opens from every page of a site, it only named the problem.

## Decision

1. **The row closes the sheet and opens the post over the page the person is on**, whose back returns there, as a Health
   row does (ADR 0223).
2. **The post opens with its fields showing**: the inspector on the Mac and the iPad, the post's sheet on the iPhone and
   the Duo. A rule about the text opens the post alone.
3. **The open post is kept above the navigation stacks**, with its site and page, so it survives the Duo folding. Going to
   another page of the site, or to another site, closes it.

## Consequences

- After the fix the person goes back and opens Changes to publish again, or publishes from the post.

## Alternatives considered

- **Edit the field in the sheet**: a second form for the same fields.

## Verification

`ChangesToPublishTests` (what a row opens). Not yet checked on a device.
