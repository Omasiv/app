# Link checking (S7, second slice): design

Status: draft for approval. Board: `Health.dc.html` (Claude Design, S7), Links tab and the "Broken links" tile. Builds on `2026-11-18-health-design.md` (ADR 0028). The Validation tab is a separate project and is not part of this one.

## Intent

An editor wants to know which links in their writing no longer work, and to fix them without leaving the app. Internal links (to other entries, files and headings) are checked offline from the clone. External links are checked only when the editor asks, from their own machine.

## Goals

- Index every link in every entry's body, with the entry and line it is on.
- Report broken internal links (missing entry, missing file, missing heading anchor) offline, on open, like the other Health checks.
- On request ("Check external links"), check external links with progress, a cancel button, and a per-URL cache.
- Fixes on each row: Open, Recheck, Ignore, Point to… (internal and moved external), Use Wayback copy (external). Fixes edit the link in a draft.
- Tab "Links" and tile "Broken links" on the Health screen; the sidebar and palette need nothing new.

## Non-goals / anti-goals

- No sitemap step, no generator build, no live preview: internal links resolve from path rules only (see Approaches, option A).
- No Validation rules, no frontmatter URL fields, no reference-style `[text][id]` links in this slice (the `[id]: url` definitions are indexed so the links they feed are checked).
- No jump-to-line in the editor; a row shows the line number and opens the entry.
- Anti-goal: false alarms. A link the app cannot judge is never "broken": a collection with no URL rule shows "Can't check links to Posts yet", and a server that refuses automated requests (401, 403, 429, bot walls) shows "Can't tell", not broken.
- Anti-goal: surprise network use. Nothing leaves the device unless the editor presses "Check external links" or "Use Wayback copy".

## Approaches

- **A. Path rules per collection, all offline (chosen).** Each collection gets an optional URL pattern. Links resolve through patterns, relative file links, `static/`/`public/` files and `aliases`. Unknown collections are reported as "can't check", not guessed.
- B. The live `sitemap.xml` as source of truth: any generator, but needs network and a deployed site, and flags links to unpublished entries.
- C. A plus the sitemap during the external check, clearing internal breaks the sitemap proves. Cheap to add later; left out of this slice.

## Design

### Schema: a URL rule per collection

`schema.Collection` gains `URL string` (`json:"url,omitempty"`), written to `pressroom.yml` by `schema.WritePressroom` (ADR 0018) and edited in Settings > Collections as "Page address", e.g. `/posts/{slug}/`. Tokens: `{slug}` only (entry slug, bundle folder name for `index.md`), plus `{year}` `{month}` `{day}` taken from the entry's date for sites that put them in the address.

Inference when `URL` is empty (marked "guessed" in Settings): a collection path `content/<section>` gives `/<section>/{slug}/`; anything else has no rule. Hugo and Zola section pages (`_index.md`) make `/<section>/` valid.

### Core: `core/api/links.go`

```go
type Link struct {
    Ref    EntryRef `json:"ref"`      // the entry the link is in
    Title  string   `json:"title"`    // that entry's title
    Line   int      `json:"line"`     // 1-based line in the file
    Text   string   `json:"text"`     // link text, cut at 80 characters
    URL    string   `json:"url"`      // as written
    Kind   string   `json:"kind"`     // "internal" | "external"
    Status string   `json:"status"`   // "ok" | "broken" | "anchor" | "moved" | "unreachable" | "unknown" | "unchecked"
    Detail string   `json:"detail"`   // "Entry not found", "Heading #setup not found", "301 → https://…", "404"
    To     string   `json:"to,omitempty"`      // moved: the new address
    Ignored bool    `json:"ignored,omitempty"`
}
type LinkReport struct {
    Links       []Link   `json:"links"`       // only links with a status other than "ok"; never null
    Total       int      `json:"total"`       // links indexed
    Unchecked   []string `json:"unchecked"`   // collections with no URL rule, by name
    CheckedAt   time.Time `json:"checkedAt"`
    ExternalAt  *time.Time `json:"externalAt,omitempty"` // when the external pass last finished
    Rev         string   `json:"rev"`
}
func (s *Service) CheckLinks(siteID string) (LinkReport, error)          // offline pass + cached external results
func (s *Service) StartExternalCheck(siteID string) error                 // runs in the background
func (s *Service) ExternalCheckStatus(siteID string) ExternalCheckStatus  // {Running, Done, Total, Cancelled}
func (s *Service) CancelExternalCheck(siteID string)
func (s *Service) IgnoreLink(siteID, url string, ignore bool) error
func (s *Service) FixLink(siteID string, fix LinkFix) (SaveResult, error) // see below
func (s *Service) WaybackCopy(ctx context.Context, url string) (string, error)
```

Services follow the Health pattern: reads the last synced revision under `withSiteRepo`, no network in `CheckLinks`. Bindings, `ui/bridge`, `wails.ts` and the fake bridge are updated together (hard rule 8).

### What is a link

Body only, markdown and HTML: `[text](url "title")`, `<a href>`, autolinks `<https://…>` and bare `https://…`, and `[id]: url` definitions. Images (`![](…)`) are the Media check's business and are skipped. Code fences, inline code and HTML comments are skipped (same stripping as the image check). `mailto:`, `tel:`, `javascript:` and `data:` are skipped. Fragment-only links (`#heading`) are checked against the same entry.

### Internal check (offline)

A link is internal when it has no scheme (relative or root-relative). Resolve in this order and stop at the first hit:

1. A file in the site: a relative path against the entry's folder, or a root-relative path under the repo root, `static/` or `public/`; `.md` links resolve to that entry.
2. An entry's address from its collection's URL rule (trailing slash, `index.html` and `.html` tolerated), its `slug` override, its `url` field, or any of its `aliases`.
3. A section page (`/<section>/`) for a collection with a rule.

No hit: `broken` ("Entry not found") when the link's first path segment matches some collection that has a rule or the path looks like a file with an extension; `unknown` otherwise. A link into a collection with no rule is `unknown` and that collection goes into `Unchecked`.

Anchors: when the target entry is known, `#fragment` must match one of its heading slugs (lowercase, spaces to `-`, punctuation dropped, `-1` suffix for repeats, like GitHub/Goldmark), an explicit `{#id}`, or an `id="…"` in its HTML; otherwise `anchor` ("Heading #x not found").

### External check (on request)

`StartExternalCheck` takes every external `http(s)` link (de-duplicated by URL, the pass shows N links), skips private and loopback addresses, and checks them in the background: HEAD, falling back to GET on 405, 403 or 501; at most 8 in flight and 1 per host; 10-second timeout; at most 5 redirects; generic user agent; no credentials or cookies; no request body. Classification: 2xx `ok`; permanent redirect (301, 308) with a final 2xx `moved` with `To`; temporary redirects are followed and count as `ok`; 404 and 410 `broken`; 401, 403, 429, 999 and bot-wall pages `unknown` ("Can't tell"); 5xx, timeouts and DNS errors `unreachable` (shown separately from broken). `ExternalCheckStatus` is polled by the screen about twice a second. Cancelling keeps what finished.

Results are cached per URL in `<dataDir>/linkcache/<siteID>.json` (status, detail, `to`, checked time), and ignores in the same file; both are device-local, not synced through git. A cached result older than 7 days is shown as "stale" and rechecked by the next pass. "Recheck" re-runs one URL. The Go `http.Client` (and its transport) is injected through `api.Options` so tests use `httptest` servers (hard rule 7).

### Fixes

- **Point to…** (broken internal, anchor, moved external): internal opens an entry picker (the entries list, filtered by text) and writes that entry's address; anchors list the target's headings; moved external offers `To`. Calls `FixLink(siteID, LinkFix{Ref, Line, Old, New})`, which replaces that one occurrence of `Old` on that line in the entry's body (from its draft when it has one) and saves it as a draft with `SaveDraft`, so unchanged text stays byte-identical (hard rule 5). If the line no longer holds `Old` (the file changed), it fails with `ErrConflict` and the row says to recheck.
- **Use Wayback copy** (broken external): asks `archive.org/wayback/available` for the closest snapshot (a third-party request, only on this click), then offers it to `FixLink`.
- **Recheck**: one link, re-evaluated (internal offline, external over the network).
- **Ignore**: hides the link on every entry it appears in; an "Ignored (N)" toggle shows them again.
- **Open**: the entry, with the line shown on the row.

### UI: `ui/app/src/health/`

- Tile "Broken links" (broken + anchor count) and a "Links" tab, first in the tab order. Rows group by status: Broken, Heading missing, Moved, Unreachable, Can't tell. Row: entry title, `Line N`, link text and URL, detail, fix buttons.
- Notice "Can't check links to Posts yet: set its page address in Settings" with a button to Settings > Collections, when `Unchecked` is not empty.
- A "Check external links" button: shows "340 of 531" and Cancel while running; "Checked 10 min ago · 531 entries · 1,904 links" in the footer.
- Settings > Collections gets the "Page address" field (shows "guessed" when inferred).

## Constraints

Core stays cgo-free and OS-free; the external pass uses `net/http` only, through an injected client; no new dependencies; no network except on the two named clicks; at most 500 rows per status (the report says when it is cut); 5,000 entries per collection as before.

## Left to the builder

Exact regular expressions or parser for links, the picker's layout, file names inside `core/api`, whether the markdown parse uses a small hand-written scanner or an existing dependency (ask before adding one), cache file format details.

## Review focus (inputs most likely to bite)

- Link inside a code fence, inline code or HTML comment: not indexed.
- A site with no inferable URL rule (Astro, Jekyll): no internal "broken" links, a visible "can't check" notice.
- `/posts/hello` vs `/posts/hello/` vs `/posts/hello/index.html`, a link with a query string, and a link with `%20`: all resolve.
- Server answering 403 or 429 to HEAD (common): "Can't tell", never broken; HEAD 405 retried with GET.
- Redirect loop, slow server, DNS failure: finishes (timeout, 5 redirects), shown as unreachable.
- Link to `http://localhost:…` or `192.168.x.x`: skipped, not requested.
- Fix when the file changed since the check: conflict message, nothing written; fix when the entry already has a draft: the draft is edited.
- Pressing "Check external links" twice, or leaving the screen mid-run: one run, cancelable, no goroutine leak.
