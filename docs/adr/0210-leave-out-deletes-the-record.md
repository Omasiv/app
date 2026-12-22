# 0210: Leaving a post out of Standard.site deletes its record

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0207, 0209

## Context

ADR 0207 lets a published post be left out of the site's Standard.site publication from its card. Leaving it out committed `publish: false` to the post's link and kept the document record already written, so the post still showed up in Standard.site readers. Deleting an entry already deleted its record (`publish.remove`).

## Decision

We will have `publish.Choose` delete the post's document record when the post is left out, after it commits the choice. The link keeps its URI, so including the post again writes the same record key. Leaving out a post that is already left out deletes again, so a delete that failed can be retried by the core. A missing record is not an error.

When the delete fails (signed out, or the PDS refuses), the choice stays committed and the outcome is `pending`. The app shows the reason on the post's card, rather than looking done.

## Consequences

- Standard.site readers stop showing a post once it is left out.
- The record's Bluesky post reference is lost with it; including the post again writes the reference only if the post's own link has it.
- The card offers no Leave Out on a post already left out, so retrying a failed delete from the app means including the post and leaving it out again.
- Revisit trigger: users hit failed deletes often enough to want a retry button on a left-out card.

## Alternatives considered

- **Keep the record** (ADR 0207 as built): the post stays public on Standard.site after the author asked to leave it out.
- **Drop the URI too**: including again would mint a new key and break links to the old record.

## Verification

`TestChooseIncludesAPublishedEntryAndLeavesItOut` in `core/publish`: leaving out returns `deleted` and removes the record from the fake PDS; leaving out again returns `deleted`.
