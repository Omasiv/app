# 0028: Health checks: one core call, four cheap checks, nothing fetched

- Status: accepted (2026-11-18)

## Context

The redesign (board S7) wants one place that says what on a site needs attention. The link index (broken links, fixes) is a bigger piece and comes later; this slice is the checks that need only what is already on the device.

## Decision

- **One call.** `CheckHealth(siteID)` reads the last synced revision (no network) and returns one `HealthReport`: issues grouped by check, the number of entries, when it ran, the revision, and whether a limit was hit. The screen runs it when opened and on "Run check".
- **Old drafts.** Drafts last saved more than 30 days ago, oldest first, each with its draft so the screen can discard it.
- **Missing description.** A collection's description field is its first field named `description`, `summary` or `excerpt`. An entry with it absent or blank is flagged; a collection with none of them is not checked (the SEO settings cover that). Entries on the publish branch only.
- **Images over 500 KB** (500 KiB) in the repository media folders. The partial clone leaves out files of 1 MiB or more and a tree entry has no size, so: an LFS pointer gives the real size, a local file its size, and an omitted file is reported as "over 1 MB" without a size. Nothing is downloaded. Object-storage (S3) folders are not in the tree and are not checked. Each row lists up to 3 entries that use the image.
- **Missing images.** References in the body (`![](…)`, `<img src>`) and image fields, resolved like the preview does (`mediaPaths`: media targets, `static/`, `public/`, the entry's folder) after URL-decoding. External, `data:`, templated and object-storage references are not checked.
- At most 500 issues per check and 5,000 entries per collection; the report says when either was hit.
- Each entry file is read twice (the listing, then the body for images), to leave `listEntries` unchanged; the listing is made once per collection and shared by the checks.
- The report also counts entries whose file could not be read (`skipped`) and a large image keeps its real `usedByCount`. Drafts and the revision are read under one lock.

- Checks look at the publish branch only: an entry a draft deletes or moves is still checked as published.

## Left out

Broken internal and external links, Validation, one-click fixes (point to, pick from media, Wayback, ignore, recheck), a count in the sidebar, background scans and a cached result. They come with the link index.

## Consequences

- A scan is as slow as reading every entry once; the screen shows a spinner while it runs.
- A large image that is not in Git LFS and was left out of the clone is never given a size.
