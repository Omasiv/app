# 0085: Feed, robots.txt and sitemap for Jekyll and Eleventy

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0083 (Astro: the app writes the feed file, with its settings on the first line), ADR 0084 (Hugo and Zola:
  settings in the config). Pressroom ADRs 0019 (the feed is built by the generator) and 0021 (sitemap and robots.txt, and
  what each generator's own way is). ADR 0007 and 0021 here (the adapters detect the generator).

## Context

Jekyll and Eleventy are the last two generators from pressroom's feed and SEO table. They work differently from each other:

- **Jekyll** has its feed, sitemap and tags as plugins listed in `_config.yml`, and the feed plugin also needs a Gemfile
  line. Its robots.txt is a plain file.
- **Eleventy** has no built-in feed. The feed, sitemap and robots.txt are JavaScript templates in the input folder.

## Decision

### Jekyll (`_config.yml`, `Gemfile`)

1. **Feed on or off** is the `jekyll-feed` plugin in `plugins`. The feed is at `/feed.xml`. It lists posts only, so there is
   no collection setting.
2. **When the site has a Gemfile without `github-pages`,** the feed plugin's `gem "jekyll-feed"` line is added or removed
   too. The app does not change `Gemfile.lock`; when a gem line is added, the app says that `bundle install` is needed.
3. **Sitemap on or off** is the `jekyll-sitemap` plugin in `plugins`.
4. **Title and description** are `title` and `description`.
5. **robots.txt** is `robots.txt` at the site root. The app writes it when robots is on, and deletes it when robots is off,
   but only a file the app wrote (the ADR 0083 rule: its first line is `# omasiv-robots` and the rest matches what the app
   writes). A site's own robots.txt is shown and never changed.
6. **Config edits** use the same wrapping and read-back as ADR 0084, with `---` delimiters for YAML. Only the changed keys
   are written.
7. **Sharing tags** (`jekyll-seo-tag`) are not in this slice, as for the other generators.

### Eleventy (`.eleventy.js` and the input folder)

8. **The input folder** is the `input` value under `dir` in the Eleventy config file (`.eleventy.js`,
   `eleventy.config.js`, `.cjs` or `.mjs`), when it is a plain quoted string. The default is `.`. A config whose input is
   not a plain string is refused, because the app will not guess it.
9. **The app writes three files in the input folder,** each a plain CommonJS template with no dependencies:
   - `feed.11ty.cjs`: RSS 2.0 at `/feed.xml`, from `collections.all` items whose input path is in the chosen folder.
   - `sitemap.11ty.cjs`: a sitemap at `/sitemap.xml`, on or off.
   - `robots.11ty.cjs`: robots.txt at `/robots.txt`, on or off.
   Each file's first line carries its settings (`// omasiv-feed:` for the feed and the sitemap, `# omasiv-robots` for
   robots), and a file is the app's only if it matches what the app writes from those settings (ADR 0083).
10. **Settings** are the title, description, the site URL, the folder (checked against the schema's collections), the item
    limit (1 to 100), and whether the sitemap and robots files are on.
11. **Item links** are Eleventy's own `item.url`, so the app does not assume routes.

### Shared

12. **Saves** go to the `site-files/feed` draft (ADR 0083). A save that turns a file off deletes it, only if the app wrote it.
13. **Status** for Jekyll and Eleventy is reported per file, as for Astro and the config generators, and each generator that
    the app does not support says so.

## Consequences

- Jekyll and Eleventy sites can turn feed, sitemap and robots.txt on or off from the app. Eleventy's files are real
  templates in the site, so they can be read and edited by hand; a hand edit makes the file the site's own.
- Jekyll's Gemfile changes are not reflected in `Gemfile.lock` until someone runs `bundle install`.
- Eleventy input folders written in a computed or templated way are refused, not guessed.
- Neither generator's output is built here. Syntax is checked with Node for the Eleventy templates, and the Jekyll
  config with the YAML decoder only.

## Verification

- `go test ./sitefeed -run "Jekyll|Eleventy|Gemfile"`: the Jekyll plugin, Gemfile and robots changes, each keeping the other lines;
  the Eleventy input folder (literal, default, and refused when computed); the feed, sitemap and robots templates pass
  `node --check`; a hand-edited template is the site's own.
- `go test ./bridge -run "Jekyll|Eleventy"`: a save goes to the draft, is published, and reads back; a site's own sitemap is left alone; a computed Eleventy input folder is refused.
