# 0194: A site's icon is fetched when the site is added

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("the icon fetch at site add")
- Supersedes: ADR 0193, in part: its icons were fetched only from the General page
- Related: 0193

## Context

ADR 0193 fetched a site's icon only when the person pressed Fetch Icon on the General page. A site added with a live
address then showed its letter badge until someone went there.

## Decision

Adding a site with a live address fetches its icons once, after the clone succeeds, in the background. The first icon
the system can draw and that is not too large (ADR 0193) is kept, without asking. When there is none, or the live site
does not answer, nothing is said and the letter stays: the General page can still fetch or choose one. Adding the site
is the person's request, so this is the only network read beyond the clone.

## Consequences

- A newly added site has its icon in the sidebar without a visit to Settings.
- A large or SVG-only icon still needs the General page.
- A site added on another device gets no icon here until it is fetched on this one.

## Verification

`SiteIconStoreTests.theFirstSmallDrawableIconIsChosen` (OmasivUI).
