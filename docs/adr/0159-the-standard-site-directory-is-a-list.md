# 0159: The Standard.site directory is a list in Add a feed

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: 0151 (point 6 only)
- Related: 0091, 0151, 0155

## Context

ADR 0151 left the Standard.site directory out of "Add a feed" until the Reader could read those publications. ADR 0155
made them feeds. `explore.Directory` already pages through the publications that asked to be listed
(`showInDiscover`), through the relay, and `ExploreDirectory` exposes it. But `ExploreFollow` made every item a web feed, so
a publication's `at://` address could not be followed through it.

The relay lists accounts 50 at a time, in its own order, with no search. Many accounts list no publication.

## Decision

1. **The directory is one more list**, "Standard.site publications", after the curated lists. It opens in the same screen,
   and its publications are searched, selected and followed together into a folder named after it, as in ADR 0151.
2. **It is read page by page.** Opening it reads pages until 20 publications are found, at most 5 pages, or the end. A
   "Load more" row does the same from where it stopped. A search covers only what has been read.
3. **A row shows the publication's name and its site.** The search also looks in its description.
4. **An item of a list has a kind.** `wire.ExploreFeed` has `kind`: `feed` (also when it is empty) or `standard-site`.
   `ExploreFollow` follows each item as its kind and refuses any other kind as `invalid`, changing nothing. Curated lists
   say `feed` for each item.

## Consequences

- Publications can be found without knowing their address.
- The order is the relay's. Search can't find a publication on a page that has not been read.
- Opening the directory asks the relay, and each listed account's server, so they know someone looked.
- The shell needs the rebuilt core framework for the new kind.
- Revisit trigger: when Standard.site or the relay offers search or ranking.

## Alternatives considered

- **A section of its own in Add a feed**, following one at a time: a second way of adding that works differently.
- **Matching in the address field**: weak without server-side search, as only read pages could match.

## Verification

- `TestExploreFollowTakesADirectoryPublication` (`core/bridge`): both kinds are followed, other kinds are refused.
- `theDirectoryIsReadPageByPageAndFollowedAsPublications` (`OmasivUITests/ReaderTests`): empty pages are skipped, 20 is
  enough, a publication seen twice is added once, a new page keeps the search, and a follow keeps the kind.
