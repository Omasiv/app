# 0083: Site feed and robots.txt for Astro sites

- Status: accepted
- Date: 2026-12-18
- Related: pressroom ADR 0019 (RSS feeds, the generator builds the feed) and ADR 0021 (SEO: sitemap, robots.txt and
  sharing tags). ADR 0007 and ADR 0021 here (schema inference adapters, which detect the generator). ADR 0024 (drafts), ADR
  0045 (publish). ADR 0011 (the core does no OS work).

## Context

A site built with a generator needs an RSS feed and a robots.txt file so readers and search engines can find it. Omasiv
has neither: the core never writes a file the site's generator uses, and the only SEO check is "an entry with no
description" (ADR 0080's overview).

Pressroom's ADRs 0019 and 0021 cover five generators (Hugo, Zola, Jekyll, Astro, Eleventy), edits to their config files,
a live check of the deployed feed, and sharing tags inserted into templates. That is too much for one step, so this ADR
takes the smallest part that works on its own.

## Decision

1. **Scope: Astro only.** Astro is the generator whose feed and robots.txt are plain files at fixed paths, with no config
   file the app would have to parse. Other generators report "not supported" and are offered no setup. Sitemap, sharing
   tags, the live feed check, and Hugo, Zola, Jekyll and Eleventy are later ADRs.
2. **Detection** reuses the schema's adapters (ADR 0021): `schema.DetectGenerator(site)` returns the first adapter's name
   that detects the site, `astro` for an Astro site.
3. **The feed is an Astro endpoint at `src/pages/rss.xml.js`,** written by the app. It builds RSS 2.0 from one content
   collection with `getCollection`, and it has no dependencies, so `package.json` and the lockfile are never touched.
4. **robots.txt is `public/robots.txt`,** written by the app. It allows every crawler.
5. **The settings are stored in the feed file itself.** The first line is `// omasiv-feed: {json}` with the title,
   description, site URL, collection and item limit. The app reads them from that line, and this is how it recognises its
   own file. It never parses the Astro config. The robots file's first line is `# omasiv-robots`.
6. **A file is the app's only if it is exactly what the app would write from its own settings.** Anything else at that
   path is the site's own: it is reported with its first line and is never written. This keeps a hand-edited feed.
7. **Writes go to a draft, not straight to the publish branch.** The save is a draft named `site-files/feed` (drafts
   are named `<collection>/<slug>`, ADR 0024; `site-files` is not a collection a site is likely to use), so the publish path
   (ADR 0045) and its rules check apply. The shell then publishes it as for any change.
8. **Settings are checked before a write:** the title is not empty; the URL is an absolute http or https address; the
   collection is one of the schema's collections; the item limit is 1 to 100.
9. **Item links** are the site URL joined with `/<collection>/<entry id>/`. This assumes the site's routes follow that
   pattern; a site that routes differently gets feed items with the wrong links until a route setting is added.

## Consequences

- An Astro site can have a working feed and robots.txt from the app, with the site address and collection chosen by the
  user.
- The feed draft shows in the drafts list as a pending change to `site-files/feed`, until it is published.
- Feeds for other generators and sitemaps are not offered. A site with its own `rss.xml.js` or `robots.txt` keeps them:
  they are reported as the site's own.
- The feed template uses Astro's `getCollection` and the entry's `id` and `data` fields as Astro 5 provides them. This is
  checked for JavaScript syntax with Node. It is not built with Astro here, so a real Astro build is still to be checked.

## Verification

- `go test ./sitefeed`: the rendered feed and robots file, the ownership rule (an edited file is the site's own), the
  settings checks, and a golden check that the rendered feed passes `node --check`.
- `go test ./bridge -run SiteFeed`: a draft is saved, published, and then reported as the app's own.
