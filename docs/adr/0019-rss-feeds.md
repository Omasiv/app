# 0019: RSS feeds

- Status: accepted (2026-11-17)

## Context

RSS is the oldest way readers follow a site. The app has no server, so a feed has to be a file the site itself builds and serves. People should be able to see whether their site has a feed, change its essentials, and turn one on when it has none.

## Decision

**The feed is built by the site's generator, in that generator's own way.** The app does not write `feed.xml` on publish. So the feed stays right however entries reach the repository, including through other tools.

`core/feed` detects the generator, using the same detection as schema inference (ADR 0007), and reports the site's feed:

| Generator | How the feed is made | What the app edits | Feed |
|---|---|---|---|
| Hugo | built-in RSS | `disableKinds` (on/off), `title`, limit (`services.rss.limit`, or `rssLimit` if the site uses it) | `/index.xml` |
| Zola | built-in feed | `generate_feeds` (or `generate_feed` if the site uses it), `title`, `description`, `feed_limit` | `/atom.xml` or `feed_filenames` |
| Jekyll | `jekyll-feed` | `plugins`, plus `gem "jekyll-feed"` in the Gemfile when it has one and doesn't use `github-pages`; `title`, `description`, `feed.posts_limit`, `feed.excerpt_only` | `/feed.xml` or `feed.path` |
| Astro | a feed endpoint the app writes: `src/pages/rss.xml.js` | everything (the app owns the file) | `/rss.xml` |
| Eleventy | a JavaScript template the app writes: `<input>/feed.11ty.cjs` | everything | `/feed.xml` |

- **Config edits go through `core/frontmatter`'s line patcher.** Only the changed keys' lines change, and the result is verified by parsing it back (hard rule 5). A key the patcher can't edit safely, such as a TOML table, is shown read-only with the reason.
- **The Astro and Eleventy files use no dependencies.** They build plain RSS 2.0 with the generator's own APIs (`getCollection`, `collections.all`). So `package.json` and lockfiles are never touched, and a CI `npm ci` can't break. The settings are a JSON line inside the file. The app rewrites the file only if it is exactly what the app would write from those settings. If someone edited it by hand, it becomes the site's own feed.
- **The feed file is versioned.** Templates from earlier app versions stay embedded, so a file that matches one is still the app's, and the next save updates it.
- **The site address is the site's root, including any folder it is served from** (an Astro `base`, an Eleventy `pathPrefix`, a GitHub Pages project). Entry and feed addresses are resolved relative to it.
- **Feeds the site already has its own way are reported as the site's own and are not edited.** They are shown read-only, with whatever their files plainly say (title, item limit, collections, site address), their address for the live check, and the start of the file. A `jekyll-feed` loaded through the Gemfile's `jekyll_plugins` group counts as on, and turning it off removes that line. Theme RSS templates count for Hugo. That covers a custom Hugo or Zola template, a `feed.xml` in Jekyll without the plugin, an Astro or Eleventy feed file, or the Eleventy RSS plugin. Turning a built-in feed on or off still works when the site uses its own template.
- **Settings are only offered where the generator has them.** Hugo's built-in feed always uses summaries and every section. Zola's always uses full content. Jekyll's covers posts only. These show as fixed facts, not as controls.
- **Titles and descriptions in Hugo, Zola and Jekyll are the site's own.** Changing them changes the site title, and the form says so.
- **Saving commits straight to the publish branch,** with a stale check against the settings the form opened with.
- **A live check fetches the feed from the deployed site.**

## Consequences

- The Astro feed's full content uses `entry.rendered.html`. Astro 5's glob loader provides it; older content collections fall back to the description.
- Adding `jekyll-feed` to a Gemfile leaves `Gemfile.lock` stale until someone runs `bundle install`, and the app says so.
- Other generators, and sites the app can't recognise, show "no feed found" with no setup offered.
- `examples/` has one site per generator for checking that the written feeds really build.
