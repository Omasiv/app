# Reader Explore Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** An Explore section in the Reader: runtime-fetched OPML lists and a browsable Standard.site publication directory.

**Architecture:** A new pure-Go package `core/explore` (source registry, cached OPML fetch, relay-backed directory). `core/api` exposes it and a bulk follow. The UI adds a `/reader/explore` screen and a sidebar row.

**Tech Stack:** Go (`net/http`, `encoding/json`, `reader.ReadOPML`), React/TS, vitest.

**Spec:** `docs/superpowers/specs/2026-11-20-reader-explore-design.md`

## Global Constraints
- `core/` is cgo-free and OS-free; no network in unit tests (httptest only).
- Fetched OPML capped at 12 MB, timeout 20 s; cache TTL 24 h; stale cache served when the network fails.
- Only publications with `preferences.showInDiscover == true` are listed; empty names dropped.
- Plain User-Agent `pressroom`, no personal details. Nothing fetches until Explore opens.
- API change = edit `core/api`, `pnpm bindings`, update `ui/bridge`, `desktop/frontend/src/bridge/wails.ts`, fake bridge in one change.

## Review Focus
- Source returns 404/garbage XML: list reports unavailable, cache (if any) still served as stale. (Task 2)
- OPML larger than 12 MB: error, nothing cached. (Task 2)
- Relay page where a DID fails to resolve: that DID is skipped, the page still returns. (Task 3)
- Publication with `showInDiscover` missing/false: not listed. (Task 3)
- Following a feed already followed: no duplicate, count excludes it. (Task 4)

## Tasks
### Task 1: Source registry — `core/explore/sources.go`
Produces `type Source struct{ID, Title, Description, Group, URL, License string}`, `func Sources() []Source`, `func Find(id string) (Source, bool)`. Kagi Small Web (`https://kagi.com/smallweb/opml`, group "Small web") plus the 41 plenary topics (`https://raw.githubusercontent.com/plenaryapp/awesome-rss-feeds/master/recommended/with_category/<name>.opml`, group "Topics", CC0). Test: ids unique, URLs https, `Find` round-trips.

### Task 2: Cached OPML fetch — `core/explore/list.go`
Produces `type Client struct{HTTP *http.Client; Dir string; Now func() time.Time}`, `type List struct{Source Source; Feeds []reader.Source; FetchedAt time.Time; Stale bool}`, `func (c *Client) List(ctx, src Source, refresh bool) (List, error)`. Cache `<Dir>/<id>.opml`, fetch time = file mtime. Tests (httptest): fresh fetch caches; within TTL no request; expired refetches; server 500 with cache → Stale list; 500 without cache → error; oversize → error and no cache file; entries without feed address dropped.

### Task 3: Standard.site directory — `core/explore/directory.go`
Produces `type Publication struct{Name, Description, SiteURL, Address string}` (Address = `at://<did>/site.standard.publication/<rkey>`), `type Directory struct{HTTP *http.Client; Relay string; Resolver reader.Resolver}`, `func (d *Directory) Page(ctx, cursor string) (pubs []Publication, next string, err error)`. Relay `…/xrpc/com.atproto.sync.listReposByCollection?collection=site.standard.publication&limit=50`; per DID resolve PDS then `com.atproto.repo.listRecords`; resolve concurrently (cap 8). Tests with httptest relay+PDS: opt-out hidden, missing flag hidden, failing DID skipped, cursor returned.

### Task 4: API — `core/api/reader_explore.go`
`ListExploreSources() []ExploreSource`, `GetExploreSource(ctx, id string, refresh bool) (ExploreList, error)` (feeds carry `followed`), `ExploreDirectory(ctx, cursor string) (ExplorePage, error)` (publications carry `followed`), `FollowFeeds(ctx, in []FollowItem, folder string) (int, error)` via `editSubscriptions`, no fetch. Tests: follow adds, repeat follow adds 0, `followed` flags update.

### Task 5: Bridge + bindings — `pnpm bindings`, `ui/bridge`, `wails.ts`, `fakeBridge.ts` (+ fake seeds `exploreLists`, `directory`).

### Task 6: UI — `ui/app/src/reader/explore/`, route `/reader/explore`, sidebar row, `explore.css`. Tests against fake bridge: list, search, follow one, follow selected, offline stale notice, directory more.

### Task 7: ADR 0043, AGENTS.md focus, plan.md.
