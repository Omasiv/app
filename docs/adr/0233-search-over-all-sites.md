# 0233: The Sites page searches all sites, and opens a post it finds

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose a search field on the Sites page, one ranked list, and searching only this device)
- Supersedes: in 0064, the separate hits for entries and tags, and the kinds in a query
- Related: 0064, 0106, 0152, 0178, 0230; Pressroom ADR 0037

## Context

The core could search one site (ADR 0064), and only the collection's list on the phone and the Duo used it. Pressroom
searches all sites from its command palette, with separate searches for posts, tags and sites.

## Decision

1. **The Sites page has the search field, on every device**: in the bar on the Mac, the iPad and the phone, and over the
   list on the open Duo. Results take the place of the sites while there are words. ⇧⌘F goes to it from the app's own pages
   on the Mac and the iPad; on a site's pages that is still the post's focus mode.
2. **Matching sites come first, then one list of posts, best first**: a title that is the words, one that starts with them,
   one that has them, a tag, then the text. Equal ones keep the order of the sites. The best 50 are shown.
3. **A post is there once.** Its row names the site, the collection and the tags that match, and shows the text around the
   match. This replaces a hit for the post and one for each tag.
4. **A tap opens the post on its site**, the way a copy opens (ADR 0230). The words stay, so going back shows the results.
5. **The search reads only this device** and takes no sign-in. A site that is not on this device, or was not searched
   whole, is named under the results. Clones have held every file since ADR 0106, so a cloned site is searched whole.
6. **There is no index.** The core reads the posts at each search, four sites at a time, after a pause in the typing.
7. **A collection's own search asks the core for that collection only**, and gets every match.

## Consequences

- A search over 1,000 posts takes 0.13 seconds in a test on a Mac. Revisit an index when a phone is slow.
- Searching a collection on the phone and the Duo found posts only by their tags, and only among a site's first 30 hits.
  Points 3 and 7 fix that.
- The Library and the Reader keep their own searches.

## Alternatives considered

- **A ⌘K palette**, as in Pressroom: no place for it on the phone. One made later for the Mac can use the same call.
- **Posts under each site**: tidier with a site in mind, but the best match can be far down.
- **Downloading what is missing**: a search should not wait for the network or use mobile data.

## Verification

`core/search` tests, `TestSearchFindsPostsAndRefusesBadQueries` and `TestSearchSitesReadsOnlyThisDevice` in `core/bridge`,
`SitesSearchTests`. Not yet checked on a device.
