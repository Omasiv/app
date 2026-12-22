# 0198: A feed the site made its own way is found, shown and kept

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("on Pressroom we didn't edit RSS settings set up by the site")
- Supersedes: none (widens ADR 0083 and 0085's rule that a site's own feed file is not changed)
- Related: 0083, 0085, 0196; Pressroom `core/feed/app.go` (`ownFeed`), `ui/app/src/settings/Feed.tsx` (`OwnFeed`)

## Context

ADR 0083 keeps a feed the site wrote itself, but the core looked for it only at the path the app writes,
`src/pages/rss.xml.js` (and Eleventy's own template path). A site whose feed is `src/pages/rss.xml.ts`, as Astro's own
guide writes it, read as having no feed: the Feed page offered to set one up, and saving would have added a second page
at `/rss.xml`, which Astro refuses to build. Pressroom searched for the site's own feed first.

## Decision

1. `sitefeed.OwnFeed` looks in the folder of the app's feed file, at most two folders down (not hidden folders,
   `node_modules`, `_site` or `dist`), for a file named like a feed: `rss`, `feed` or `atom`, with or without `.xml`,
   as `.js`, `.ts`, `.mjs`, `.mts`, `.cjs`, `.astro`, `.njk`, `.liquid` or an Eleventy `.11ty.*` file, or an `index.*`
   in a folder named `rss.xml`, `feed.xml` or `atom.xml`. An `.njk` or `.liquid` template counts only when its
   permalink is an `.xml` file. For Eleventy, the RSS plugin in `package.json` is one too.
2. `SiteFeedStatus` reports it as `own`, with `ownAddress`, the address an Astro page serves (`/rss.xml`).
3. `SiteFeedSave` refuses, as for the site's own file at the app's path, when the site has its own feed.
4. The Feed page shows such a feed read only, as Pressroom did: that the site already has a feed and which file makes
   it, its address, and that the app does not change it. The live check still runs.

5. The same holds for SEO on an Astro site: a page under `src/pages` that serves `sitemap*.xml` is a sitemap the site
   makes itself (on), and an `.astro` file under `src` (not content) with an `og:title` meta tag is the site writing its
   own sharing tags (on, naming the file). Neither is changed. Which fields such tags read is the site's choice (a `summary`, an `seo`
   object, a picture made at build time), so no collection is reported as missing SEO fields and Set Up adds none.

## Consequences

- A site's own feed is never doubled by the app.
- Settings the site's own code holds are not read; the page names the file to edit.

## Verification

`TestOwnFeedFindsTheSitesFeedBesideTheApps`, `TestOwnFeedOfEleventyNeedsAnXMLTemplateOrThePlugin`,
`TestAstroRouteIsTheAddressThePageServes` (core/sitefeed);
`TestSiteFeedReportsAndKeepsAFeedTheSiteMadeItsOwnWay`, `TestSEOStatusListsAreNeverNull` (core/bridge);
`TestAstroSitesOwnSitemapAndTagsAreOn` (core/seo).
