# Health (S7, first slice): design

Status: draft for approval. Board: `Health.dc.html` (Claude Design, S7).

## Intent

A Health screen that tells an editor what on the site needs attention, using
only what is on the device (no network). This slice covers four cheap checks.
The link index (broken internal/external links, "Point to…", Wayback) and the
Validation tab are later slices and are not designed here.

## Goals

- One call, `CheckHealth(siteID)`, runs every check in a single pass over the
  site's entries and returns grouped issues.
- The Health screen shows the board's four summary tiles (minus Broken links,
  which waits for the link index) and one list per check; each row opens the
  entry or file it is about.
- Works offline, on a partial clone, on sites of up to 5,000 entries per
  collection (the existing `maxEntries`).

## Non-goals / anti-goals

- No network, no fetching omitted blobs, no HEAD requests.
- No one-click fixes (no "Point to…", "Pick from media", "Use Wayback copy",
  "Recheck", "Ignore"). Rows have Open; old drafts also have Discard.
- No sidebar count badge, no background scan, no cached result.
- Anti-goal: a check that reports a false alarm because the data is not on the
  device (omitted blob, S3 image, collection with no description field).
  When a check cannot know, it stays silent or says "not measured", never
  guesses.

## Approaches

- **A. One core call, all four checks (chosen).** Each entry is read once and
  every check reuses it. Run on screen open and by "Run check". Cost is one
  scan, shown with a spinner.
- B. One call per tab. Simple tabs, but each re-parses every entry.
- C. Background scan after each sync with a cached result. Always-fresh badge,
  but adds cache invalidation; deferred until there is a badge to feed.

## Design

### Core: `core/api/health.go`

```go
type HealthIssue struct {
    Check  string    `json:"check"`  // "draft" | "seo" | "largeImage" | "missingImage"
    Ref    *EntryRef `json:"ref,omitempty"`  // the entry it is about
    File   string    `json:"file,omitempty"` // a media or single file path
    Title  string    `json:"title"`
    Detail string    `json:"detail"`         // e.g. "Last saved 41 days ago", "812 KB", "/img/a.png"
    Draft  *DraftRef `json:"draft,omitempty"` // set for "draft" issues, for Discard
    Size   int64     `json:"size,omitempty"`  // bytes, largeImage; 0 when only "over 1 MiB" is known
    OverLimit bool   `json:"overLimit,omitempty"` // size not known, at least blobLimit
}
type HealthReport struct {
    Issues      []HealthIssue `json:"issues"` // never null, grouped by Check then title
    Entries     int           `json:"entries"`
    CheckedAt   time.Time     `json:"checkedAt"`
    Rev         string        `json:"rev"`
    Truncated   bool          `json:"truncated"` // a collection hit maxEntries
}
func (s *Service) CheckHealth(siteID string) (HealthReport, error)
```

Runs under `withSiteRepo`; reads the publish branch at the last synced
revision. The binding, `ui/bridge` and `desktop/frontend/src/bridge/wails.ts`
are updated in the same change (hard rule 8), plus the fake bridge.

### The four checks

1. **Old drafts.** `ListDrafts`, keep those with `UpdatedAt` older than 30
   days. Detail: "Last saved N days ago". Carries `Draft` for Discard and the
   entry `Ref` when the draft has a collection.
2. **Missing description.** For each collection, the description field is the
   first schema field named `description`, `summary` or `excerpt` (that order).
   A collection with none is skipped (the SEO settings cover that). An entry is
   flagged when that field is absent, null or blank after trimming. Built on
   the same entry summaries as the list (`EntrySummary.Fields`).
3. **Images over 500 KB.** Walk each repo-storage media target's `Input`
   folder. Size comes from: the LFS pointer's real size; else the blob size
   when the blob is local (under `blobLimit`); else `OverLimit` with no size,
   shown as "over 1 MB". Files at or under 500 KB are not issues. S3 targets
   are not walked (not in the tree). The row also lists up to 3 entries using
   the image (from the same reference scan as check 4).
4. **Missing images.** From each entry's body (markdown `![](…)`, HTML
   `<img src>`) and image-typed schema fields, collect local references,
   ignoring `http(s):`, `data:` and `mailto:`. Resolve against, in order: the
   media targets (`Output` prefix → `Input` folder), `static/` and `public/`
   roots, then relative to the entry's folder. Missing from all → issue on the
   entry, detail is the reference. References under an S3 target's `Output`
   prefix are not checked.

### UI: `ui/app/src/health/`

- New route `health` in the shell, a "Health" sidebar item, and a palette
  entry ("Health").
- Header: "Run check" button, spinner while running, footer "Checked 4 min ago
  · 531 entries". Runs once on open.
- Tiles per the board: Missing a description, Images over 500 KB, Missing
  images, Drafts older than 30 days. Clicking a tile selects its tab.
- Tabs: SEO, Media (large and missing images, two groups), Old drafts. Empty
  tab shows a Notice "Nothing to fix". Row: title, detail, Open (and Discard
  for drafts, through the existing discard flow with confirmation).
- Uses existing components (Notice, Badge, Button, Spinner, Pill); no new
  design tokens.

## Constraints

Core stays cgo-free and OS-free; worktree-less git; no network; no new
dependencies; offline. Large result is capped: 500 issues per check, with
`Truncated` set when exceeded.

## Left to the builder

File layout inside `core/api` (one `health.go` plus `health_refs.go` is fine),
the exact reference-extraction regexes, row layout details, test fixtures.

## Review focus (inputs most likely to bite)

- Entry in a collection with no description field: never flagged.
- Large non-LFS image (blob omitted, size 0): reported "over 1 MB", not as 0 B
  and not dropped.
- Image reference with query/fragment, URL-encoded spaces, or leading `/`:
  resolves, no false "missing".
- Entry whose draft is the only copy (draft-only): not scanned on the publish
  branch; its draft shows under Old drafts only when old.
- Site with zero entries or no media targets: empty report, no error.
