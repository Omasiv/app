# 0084: Feed, robots.txt and sitemap settings for Hugo and Zola

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0083 (the Astro feed and robots.txt, the first slice of pressroom ADRs 0019 and 0021), pressroom ADR 0019
  (Hugo and Zola feeds are built by the generator and set in its config) and ADR 0021 (their sitemap and robots.txt).
  ADR 0007 and 0021 here (the adapters detect the generator). ADR 0006 (the frontmatter editor and its line patcher).

## Context

Hugo and Zola build their own feed, and their config file says whether it is on. The app should show that state and
change it, without writing a file the generator already makes. Both generators keep their settings in a TOML file at the
site root, which the frontmatter editor can change one key at a time, so the rest of the file stays as it was.

Jekyll (a Gemfile plugin and YAML) and Eleventy (a JavaScript template and a config that the app would have to parse) need
more work and are the next slice.

## Decision

1. **Scope: Hugo and Zola, TOML config only.**
   - Hugo: `hugo.toml` or `config.toml`. Hugo's YAML and JSON configs are reported as not supported.
   - Zola: `config.toml`.
2. **Reading the config.** The TOML is decoded with the core's TOML library (`go-toml/v2`) to read the values. Nothing is
   written from the decoded form.
3. **Writing the config.** An edit wraps the file's text in TOML front matter delimiters (`+++`), sets only the changed
   top-level keys with the frontmatter editor, and removes the wrapper. Keys it does not touch keep their lines. The result
   is read back and must decode to the old values plus the change, or the save is refused (ADR 0006).
4. **Hugo settings:**
   - Feed on or off: the RSS kind is in or out of `disableKinds`. Hugo's feed is at `/index.xml`.
   - Sitemap on or off: the sitemap kind is in or out of `disableKinds`.
   - Robots.txt on or off: `enableRobotsTXT`.
   - Title: `title`. The form says that this changes the site's title.
   - The feed's item limit is shown read-only (it is set under `services.rss.limit`, a nested key the editor does not change).
5. **Zola settings:**
   - Feed on or off: `generate_feeds`, or `generate_feed` if the site uses that key. The feed is at `/atom.xml`.
   - Title and description: `title` and `description`.
   - Robots.txt and the sitemap are always on in Zola, so they are shown as on and not editable.
6. **Saving** takes the desired values for every setting. Only the values that differ from the file are changed. Saving
   goes to the `site-files/feed` draft (ADR 0083), so it publishes like any other change. A setting the generator does not
   offer (for example Zola's sitemap) is refused if the request changes it.
7. **Refusals:** a config that does not decode, a site with no config file, and a request that changes a setting the
   generator does not offer.

## Consequences

- A Hugo or Zola site can turn its feed, robots.txt and sitemap on or off, and set its title, from the app.
- The app does not write feed or robots files for these generators, so a site with a custom template keeps it.
- Jekyll and Eleventy still show no setup. Hugo's feed item limit and its YAML and JSON configs are not offered.
- Hugo's `disableKinds` names are the ones Hugo documents ("RSS", "sitemap"). They are checked here against the
  documented names only, not against a running Hugo or Zola build.

## Verification

- `go test ./sitefeed -run Config`: reading a Hugo and a Zola config, the on and off changes, a save that changes only the
  named keys (the other lines are byte-identical), and a refused change to a setting the generator does not offer.
- `go test ./bridge -run "Hugo|ConfigFeed"`: a Hugo save goes to the draft, is published, and reads back; a non-config site and bad JSON are refused. Zola is covered in the core tests only.
