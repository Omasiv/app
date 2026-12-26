# 0223: A Health row opens its post

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (asked for it)
- Supersedes: point 3 of 0124
- Related: 0063, 0080, 0124, 0178, 0181

## Context

ADR 0124 left Health's rows without an action until the pages they would open were in the app. The post's page now is.
Every check of a post names it except old drafts, whose issue had only the draft's name.

## Decision

1. **A row whose problem is in a post opens that post**, with a chevron to say so. Rows about something else, large images
   and drafts of the site's own files, do nothing.
2. **An old draft's issue names the entry it changes** (`overview.draftEntry`): the one the draft still has, before one it
   deletes.
3. **The post is a page over Health**, whose back returns there: as from a collection's table on the Mac and the iPad, and
   over both panes on the open Duo.
4. **Health checks again when the person comes back**, and when a draft of the site changes while it shows.

## Consequences

- A problem fixed in a draft leaves the list at once, except a broken link, which the core reads from the publish branch:
  it stays until the draft is published.

## Alternatives considered

- **Open the post at the problem** (the line of a link, the field of a rule), as Pressroom does for links: the issue has
  no line yet, and the post's Checklist and Links views show both.

## Verification

`core/overview/overview_test.go` (a draft's entry) and `HealthReportTests` (which rows open a post).
