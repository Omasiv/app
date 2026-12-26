# 0239: The sites list syncs every site

- Status: accepted
- Date: 2026-12-26
- Deciders: the maintainer
- Supersedes: none whole. The Refresh button of the sites list in 0103
- Related: 0003, 0103, 0109, 0169, 0220, 0236, 0238

## Context

A site was synced only from its own Overview (0220). The sites list had a Refresh button that read the counts and the deploys
again, and no pull to refresh. On a phone nothing on the list sent or fetched anything for all sites.

## Decision

1. **The list's button and pulling the list down sync every downloaded site**: first the list of sites through iCloud when this
   device uses it, then each site as its own Sync does (0220), three at a time, then the counts and the deploys are read again.
   Drafts are sent and nothing is published.
2. **One site's failure or clash does not stop the others.** Each site keeps its own, and its Overview shows it too. The list
   does not open the versions sheet by itself; the button's menu offers Choose Versions, one site at a time.
3. **The button is the Library's `SyncMenu`** (0169): the arrows say what waits over all sites, and its menu names the sites that
   need the user. The bubble on iOS does too. To know what waits, the list asks each host when it opens, at most every two
   minutes, with the incoming check.
4. **On the open Duo the button goes while a site is open**, as Add Site does (0238), since the rail then has the site's own.
   Pulling the list down still syncs every site.
5. **Sync Now (⇧⌘S) on the sites list is the same sync. Refresh (⌘R) still only reads** and sends nothing.

A site that is not downloaded is left alone: a sync never clones.

## Consequences

- One pull sends the unsent drafts of every site.
- With many sites, opening the list makes one small request per site.
- Revisit when a user has so many sites that a sync of all takes minutes.

## Alternatives considered

- **Keep the list's action a refresh**: it sends nothing, but the user then has to open each site to sync it.
- **Open the versions sheet after the sync**: with clashes in several sites it would be one sheet after another.

## Verification

`SiteSyncTests` covers the button's state and the words over several sites, a failure that does not stop the next site, and a
site that is not downloaded.
