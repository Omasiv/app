# 0091: Reader Explore: curated lists and the Standard.site directory, fetched at runtime (core)

- Status: accepted
- Date: 2026-12-18
- Related: pressroom ADR 0043 (Reader Explore), ADR 0066 and ADR 0067 (the Reader and its discovery), ADR 0077 (subscriptions
  in the Reader repository), ADR 0079 (OPML import), ADR 0076 (the Reader repository). This is the core side only: the
  shell screen is a later slice.

## Context

Following a feed needs finding one. The Reader can follow a feed it is given, and can discover feeds on a page, but it
has no list of places to look. Pressroom's Explore fills that gap with curated OPML lists and a directory of Standard.site
publications.

## Decision

**`core/explore` holds the sources and fetches them when they are opened.** Nothing is copied into the repository.

- **Sources.** Kagi's Small Web list, the Hacker News views (built in, with nothing to fetch), and 41 topic lists from
  `plenaryapp/awesome-rss-feeds` (CC0). Kagi's licence is not confirmed, so its list is fetched at runtime and never
  committed.
- **Lists.** A list is fetched when it is opened and cached for 24 hours under the Reader's data directory
  (`<dataDir>/reader/explore/`). When the network fails, an older cached copy is served and marked stale. A list over
  12 MB, or one that is not OPML, is refused and never cached.
- **Directory.** Accounts that hold a `site.standard.publication` record are listed from an atproto relay
  (`com.atproto.sync.listReposByCollection`). Each account's DID is resolved to its PDS (`atproto.Client.ResolveDID`), and
  its publication records are read. Only records that set `preferences.showInDiscover: true` and have a name are listed.
  An account that cannot be resolved is skipped; the page still returns.
- **Following.** `explore.Follow` adds several feeds to a list of subscriptions without fetching them. The background
  refresh fetches them later (ADR 0068). A feed already followed is skipped. The folder is given by the caller. Following
  one feed and fetching it first uses the Reader's existing calls. The subscriptions are saved in the Reader repository
  (ADR 0077), never in a local file.
- **Bridge.** `ExploreSources`, `ExploreList(dataDir, id, refresh)`, `ExploreDirectory(cursor)` and
  `ExploreFollow(dataDir, feedsJSON, folder)` are the shell's calls. The wire types are in `core/wire/explore.go`.

**Differences from pressroom:** the Reader's source types are Omasiv's (`reader.Source`, `reader.KindStandard`), and
the DID resolver is an interface the shell's atproto client satisfies. The HTTP client, the cache directory and the clock
are passed in.

## Consequences

- Exploring needs a connection the first time a list or the directory is opened.
- A moved list shows as stale or unavailable; it is not replaced with another source.
- The relay is one configured host (`explore.DefaultRelay`). Changing it is a change to this file.
- The directory is available to the core and the API, but the shell has no screen for it yet.

## Verification

- `go test ./bridge -run Explore`: the built-in lists and the source count need no network; a topic list is cached and
  not fetched twice; the directory pages through a fake relay; following goes into the Reader repository, a repeat adds
  nothing and a refused address changes nothing.
- `go test ./explore`: the source registry (ids unique, 43 sources, URLs encoded); a list fetched, cached, served fresh,
  refetched after 24 hours, and served stale when the network fails; a non-OPML or oversized list refused and not cached;
  the directory paged, with hidden, unnamed and unresolvable entries left out; `Follow` skipping feeds already followed.
- All tests use `httptest` and a fake resolver. No network is used in unit tests (AGENTS.md rule 6).
