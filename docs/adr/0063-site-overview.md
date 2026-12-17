# 0063: Site overview

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0011 (secrets stay in the shell), ADR 0055 (publish-branch commits and their base check), ADR 0061 (maps
  edit). In pressroom: `core/api/site_overview.go`, `site_overview_cache.go`, `site_stats.go`, `health.go`,
  `health_refs.go`, `health_relations.go`, `content_drafts.go`.

## Context

The shell's home screen shows each site's state: how many drafts it has, which drafts conflict with the publish branch, and
what on the site needs attention. Pressroom computed this from the local clone, and cached the health scan and the deploy
status so the screen loads at once. Pressroom also listed several sites together.

Omasiv's core works on one site folder per call, and every blob in a site's clone is fetched on demand (the clone is
`blob:none`). A blob's size is not known until it is on the device: before it is fetched, its size reads as 0 and opening
it fails with `ErrBlobNotLocal`; after, the size is right (measured against the repo filesystem).

## Decision

1. **The overview is computed when asked, from the local copy, and makes no network calls.** Nothing is cached. The bridge
   operation `SiteOverview` returns it. A cache can come later if a site is too slow to scan on each load.
2. **Drafts.** `DraftCount` is the number of drafts. A draft **conflicts** when a path it changed also changed on the
   publish branch since the draft's base commit. A draft based at the current publish tip never conflicts. Conflicts are
   named, so the shell can link to them.
3. **Health checks** (`Issue.Check`):
   - `draft`: a draft saved more than 30 days ago, oldest first.
   - `seo`: an entry whose description field (`description`, `summary` or `excerpt`) is empty, in a collection that has one.
   - `largeImage`: an image in a repository media folder over 500 KB, biggest first. An LFS pointer gives the real size.
   - `brokenLink`: an internal link to an entry that does not exist, from `links.Scan`. External links are not checked
     here, since that needs the network (the link checker runs separately).
4. **Images not on this device are counted, not measured.** `Unmeasured` says how many repository images have no local
   copy, so their size is unknown. The overview does not fetch them. A shell can offer to fetch them.
5. **Limits.** Each check reports at most 500 issues (`Truncated` says so). A collection lists at most `content.MaxEntries`
   entries. An entry that cannot be opened is counted in `Skipped`.
6. **Not in this slice:**
   - **Stats across sites.** Pressroom's stats page is the overview for each registered site. Omasiv's core works on one site
     per call, so the shell calls the overview once per site.
   - **Deploy status.** Pressroom's overview carries the last host deploy. That needs the host, so it belongs with the deploy
     slice.
   - **Missing images and relations to missing entries.** Pressroom checks image references and relation fields as well.
     Those need the reference scan and the relation rules, which come later.
   - **Field validation.** Pressroom reports values that break their field's rules. Omasiv's field rules are not yet run
     over the publish branch.

## Consequences

- The home screen loads from the local copy, with no account or network needed. The counts can be stale until the next sync,
  as with the rest of the local state.
- A fresh device reports `Unmeasured` images rather than a false zero. The shell should say so.
- Each overview reads every entry's file (for descriptions) and scans every link. On a large site this is the cost, and a
  cache is the next step if it shows.

## Verification

- `go test ./overview`: a draft whose touched path changed on the publish branch conflicts, and one whose path did not
  change does not; an old draft is reported after 30 days and not before; an empty description and a broken internal link
  are reported; before fetching, both images are unmeasured, and after fetching only the large one is reported; with nothing
  wrong, the lists are empty and not null.
- `go test ./bridge -run SiteOverview`: the bridge returns a revision, a check time, and non-null lists.
