# 0043: Reader Explore: lists and the Standard.site directory, fetched at runtime

- Status: accepted (2026-11-20)

## Context
Following feeds needs finding them. Design and plan: `docs/superpowers/specs/2026-11-20-reader-explore-design.md`, `docs/superpowers/plans/2026-11-20-reader-explore.md`.

## Decision
- **Fetch at runtime, copy nothing.** `core/explore` holds a registry of sources (Kagi Small Web, plus 41 topic lists from `plenaryapp/awesome-rss-feeds`, CC0). A list is fetched when opened and cached under `<dataDir>/reader/explore/` for 24 hours; offline, an older copy is served and marked stale. Lists over 12 MB or not OPML are refused and never cached.
- **Directory** from an atproto relay (`com.atproto.sync.listReposByCollection` for `site.standard.publication`), each account resolved to its PDS and its publication records read. Only records with `preferences.showInDiscover: true` and a name are listed; accounts that fail to resolve are skipped.
- **Following:** one feed uses `Subscribe` (fetched first, so a dead feed says so); several use `FollowFeeds`, which adds them without fetching (the background refresh does), skips ones already followed, and can put them in a folder.
- **UI:** `/reader/explore?source=<id>` (`directory` = Standard.site), an Explore row in the Reader's sidebar and the palette.

## Consequences
Needs a connection the first time. A moved source shows as unavailable. Kagi's licence is unconfirmed, so its list is never committed to the repo. The relay is a single configured host (`explore.DefaultRelay`).

## Update (2026-11-20)
The screen shows RSS lists only. The Standard.site directory stays in `core/explore` and the API (`ExploreDirectory`) but has no UI for now.

## Update (2026-11-22)
A source can carry its feeds (`Source.Feeds`) instead of a URL: nothing is fetched or cached. **Hacker News** is the first: Front page, Newest, Best, Ask HN, Show HN and Jobs from hnrss.org, in the Hacker News group. The lists column has a search box that matches a list's name, description or group.
