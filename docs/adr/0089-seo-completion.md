# 0089: SEO completion: sharing tags, the Astro sitemap and collection SEO fields

- Status: accepted
- Date: 2026-12-18
- Related: pressroom ADR 0021 (single files, value suggestions and SEO), ADR 0083 to 0086 (feeds, robots.txt and sitemaps,
  which already cover the sitemap for Hugo, Zola, Jekyll and Eleventy), ADR 0022 (the schema writer keeps the file), ADR
  0088 (the build marker), ADR 0011 (the core does no OS work of its own).

## Context

Omasiv writes or reports the feed, robots.txt and sitemap for every generator (ADR 0083 to 0086). Three parts of search
and sharing setup are still missing:

1. **Sharing tags** (Open Graph and Twitter card tags), so a shared link shows a title, a description and an image.
2. **The Astro sitemap.** Astro's sitemap comes from the `@astrojs/sitemap` integration, which is a dependency.
3. **Collection SEO fields.** The sharing tags read a description and an image from each entry. A collection without those
   fields can't supply them.

## Decision

### Sharing tags

- **Hugo** (written by the app). Hugo's built-in templates `_internal/opengraph.html` and `_internal/twitter_cards.html`
  give the tags. The app inserts `{{ template "_internal/opengraph.html" . }}` and the Twitter line before `</head>` in the
  site's head template. Only when exactly one file under `layouts/` (not `themes/`) contains `</head>`. Otherwise the app
  reports the lines to add and the file where they belong. The site's own head template is edited only by inserting those
  lines; every other byte stays the same, and the edit is checked by reading it back.
  - Status is "on" when any file in the site (layouts or themes) contains `_internal/opengraph`. Those are the site's own,
    and the app changes nothing.
- **Jekyll, Astro, Eleventy, Zola** are reported, not written. Jekyll's tags need the `jekyll-seo-tag` plugin, a Gemfile
  line and a layout edit together, and the Gemfile change leaves `Gemfile.lock` stale (ADR 0085). That is a larger change
  and is left for a later ADR. Astro, Eleventy and Zola depend on each site's own layout props (ADR 0084 and ADR 0086), so
  they get guidance only.
- The status says per generator what is present, what is missing, and what to add.

### Astro sitemap

- Reported, never written. The status is "on" when `package.json` lists `@astrojs/sitemap` in its dependencies and an
  `astro.config.*` file calls `sitemap(`. The guidance is `npx astro add sitemap`.
- The app does not touch `package.json` or a lockfile (ADR 0083). It only reads them.

### Collection SEO fields

- The fields the sharing tags read are:
  - Hugo: `description` (text) and `images` (list of images).
  - Jekyll, Astro and Eleventy: `description` (text) and `image` (image).
  - Zola: `description` (text).
- `SEOStatus` lists the collections missing those fields for the site's generator.
- Adding them writes the collection's `fields` in `omasiv.yml` through `schema.WriteOmasiv`. The change goes to the draft
  `site-files/seo`, which is published like the feed (ADR 0083).
- **Only sites whose schema comes from `omasiv.yml` can get the fields.** For an inferred schema the status lists the
  missing fields and says they can't be added here; the save skips them and still writes the Hugo tags. Creating an
  `omasiv.yml` for an inferred site would change how the whole site is read, and that needs its own decision.
- One action, "set up sharing", writes whatever applies in one draft: the collection fields (omasiv.yml sites) and the
  Hugo head lines. Each part is idempotent, so a second save changes nothing.

## Consequences

- Jekyll, Astro, Eleventy and Zola sharing tags are reported only. The collection fields are still added for them, since
  they are read by the layouts the site builds.
- Hugo's `_internal` template names are the long-standing ones. Newer Hugo versions still accept them.
- A site with several head templates, or none, gets the lines to add and no edit.

## Verification

- `go test ./seo`: the status per generator; the Hugo head insertion (one head, several heads, none, and a theme that
  already has the tags); the Astro sitemap detection; the collection fields each generator needs.
- `go test ./bridge -run SEO`: a collection gains its fields in a draft, the draft publishes, and an inferred site is
  refused.
