# 0207: Posts recorded on Standard.site when they are published

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (step two of ADR 0206)
- Supersedes: none
- Related: 0025 (publishing with document records), 0206 (Standard.site settings), 0204 (marks on the Posted cards);
  Pressroom `ui/app/src/crosspost/CrossPostCards.tsx`

## Context

ADR 0025 built publishing with document records in the `publish` package: a plan writes each entry's link into the
publish commit, and the records are put once the branch has them. The bridge's `Publish` did not use it: it publishes
through `content.Publish`, which checks the draft's field rules and adds the build marker. So a site on Standard.site
(ADR 0206) published its posts with no records, and a collection set to "only posts I choose" had no way to choose.

## Decision

1. The bridge's `Publish` takes the account (the Bluesky sign-in, ADR 0206). On a site with Standard.site settings
   it plans with `publish.Prepare`, passes the plan's links as the publish's overrides (and the draft's tip, so a
   draft that moves after planning is refused), publishes through `content.Publish` as before, then writes the
   records with the new `publish.Records`. Each record's outcome and the account's tokens come back in DetailJSON
   (`wire.PublishRecords`). A record never fails the publish: without a sign-in, or when a write fails, the entry is
   published with its link and its record waits.
2. `publish.Choose` includes one published entry, or leaves it out, straight on the publish branch: its link and
   choice are committed, then its record is put. Leaving out records the choice; a record already written stays.
   An entry with a draft is refused, since the draft would carry its old link back.
3. Two bridge calls: `StandardSiteEntry` (whether the entry's collection publishes there, whether the entry does, and
   its record) and `StandardSiteChoose` (include, exclude, or retry a waiting record with `publish.Retry`).
4. In the app, the post publishes with the Bluesky sign-in, and says when a record is waiting. The post's Posted view
   gains a Standard.site card: whether the post is in the publication, Include or Leave Out, and Write Record Again.

## Consequences

- Posts reach the site's Standard.site publication as they are published, and a waiting record can be written again.
- Publishes of site files (the settings pages) touch no entries, so they pass no account and write no records.

## Verification

`TestChooseIncludesAPublishedEntryAndLeavesItOut` and the existing `publish` tests (core/publish);
`TestPublishRecordsEntriesOnStandardSite`, `TestPublishWithoutStandardSiteHasNoRecords` (core/bridge);
`StandardSiteCardTests` (OmasivUI).
