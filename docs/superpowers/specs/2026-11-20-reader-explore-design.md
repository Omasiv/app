# Reader: Explore

Status: proposed (2026-11-20), for approval before building. Builds on ADR 0042 (Reader).

## Intent and why
The user finds feeds today from personal sites and social media, one at a time. Explore is a place inside the Reader to find more: ready-made lists of feeds, and a browsable list of Standard.site publications. Fetched at runtime (chosen over bundling): always fresh, nothing copied into the app.

## Goals
- Reader sidebar gets an **Explore** entry. It lists *collections* (curated lists) and a *Standard.site* directory.
- Open a collection, see its feeds (grouped by the OPML's categories when it has them), follow one feed, follow selected feeds, or follow a whole category.
- Browse Standard.site publications (name, description, site) and follow one.
- Already-followed feeds are marked; following never duplicates.
- Works offline from the last fetch; says plainly when it is stale or unavailable.

## Non-goals
- Our own hosted directory, ratings, search ranking, or recommendations from reading history.
- Following 4,000 feeds in one click (see Constraints).
- Mastodon, podcasts or other discovery sources.

## Anti-goals
- Listing a publisher who opted out of discovery.
- Surprising network use: nothing fetches until Explore is opened, and a followed feed is never fetched in bulk without the user choosing it.
- A "recommended" list full of dead feeds presented as if checked.

## Verified today (2026-11-20, by request from this machine)
- Kagi Small Web OPML `https://kagi.com/smallweb/opml`: 200, about 7 MB, a flat list of ~4,000+ feeds (no categories). MIT per third-party metadata; not confirmed against the licence file.
- `plenaryapp/awesome-rss-feeds`: CC0. 41 topic files at `recommended/with_category/<Topic>.opml` (about 6 KB each), e.g. Photography, Programming, Science, Books, News. It is old (2020 era), so some feeds will be dead.
- Standard.site: the relay `https://relay1.us-east.bsky.network/xrpc/com.atproto.sync.listReposByCollection?collection=site.standard.publication` pages accounts with a publication (1,000 per page, cursor). A DID resolves through `plc.directory` to its PDS; `com.atproto.repo.listRecords` on that PDS returns `site.standard.publication` records with `name`, `description`, `url` and `preferences.showInDiscover`. Many records are tests ("test", `showInDiscover: false`).

## Approaches considered
1. **Fetch at runtime (chosen).** A small registry of sources in `core`; Explore fetches and caches each on demand. Fresh, no redistribution, tiny app. Trades off: needs a connection the first time; a moved or changed source breaks its list (shown as unavailable, never a crash).
2. Bundle snapshots: works offline and can be vetted, but goes stale and means redistributing other people's lists.
3. Both: more machinery than a first slice needs. Revisit if a source proves flaky.

## Design
**Core (`core/explore`, pure Go, no cgo).**
- `Sources`: static registry: id, title, description, OPML URL, licence note. First slice: Kagi Small Web, plus the plenary topic files (Photography, Programming, Web Development, Science, Books, Tech, Cyber security, Gaming, Space, History, Food, Music, News and the rest of the 41 as one "Topics" group). Adding a source is a one-line change.
- `Fetch(source)`: HTTP GET with a size cap (12 MB) and timeout, `reader.ReadOPML` to parse, drop entries with no feed address. Cached under `<dataDir>/reader/explore/<id>.opml` with the fetch time; served from cache when fresh (24 h) or when the network fails (marked stale, with its age).
- `Directory`: Standard.site. `Page(cursor)` asks the relay for the next page of DIDs, resolves each (concurrently, capped) through the PDS lookup the core already has, lists its `site.standard.publication` records, keeps only records whose `preferences.showInDiscover` is true (my call: missing counts as not listed), drops empty names and tests. Returns entries and the next cursor. Cached per page.
- Following reuses what exists: one feed is `Subscribe` (fetches first); several are a new `FollowFeeds(items, folder)` that adds them to the OPML without fetching (the background refresh does that later), like `ImportSubscriptions`.

**API (`core/api`).** `ListExploreSources()`, `GetExploreSource(id, refresh)` (feeds with `followed` flags, categories, fetched time, stale flag), `ExploreDirectory(cursor)`, `FollowFeeds(items, folder)`. Bindings, `ui/bridge`, Wails adapter and fake bridge in the same change.

**UI (`ui/app/src/reader/explore/`).** Route `/reader/explore` (+ `?source=<id>` or `?directory=1`). Sidebar: an Explore row under the Reader rows. Screen: left, the sources and "Standard.site"; right, the open list: search box (needed for the 4,000-entry list; list is windowed), category chips when present, rows with a feed tile, name, site address and Follow / Following; checkboxes plus "Follow N selected" (folder field); "Follow all in <category>" only for categories, never for a flat list over 200 feeds. States: loading, offline with cache ("last fetched 3 days ago"), unavailable, nothing found. No board exists for this; I will build it from the existing Reader boards' parts (shared `ctl-*` controls, panes) and ask for a board before polishing.

## Constraints
- `core/` stays cgo-free and OS-free; no network in unit tests (httptest servers, `fakepds`/`testgit` patterns).
- The Kagi file is 7 MB: parse once, cache the parsed result, window the list in the UI, search on the client.
- Respect `showInDiscover`; send a plain User-Agent with no personal details.

## Left to the builder
Exact cache TTLs, page sizes, relay fallback list, how many DIDs to resolve per page, wording of empty states.

## Calls I made (change any of these)
- Missing `showInDiscover` means "not listed".
- Kagi Small Web and the plenary topics are the first sources; the licence of Kagi's list is unconfirmed, so it is fetched from Kagi, never copied into the repo.
- Following many feeds does not fetch them immediately.
- Standard.site browsing starts with the first relay page only and loads more on demand.
