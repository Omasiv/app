# 0092: Feed item limits for Hugo and Jekyll

- Status: accepted
- Date: 2026-12-18
- Related: pressroom ADR 0019 (RSS feeds, which lists the item limit per generator), ADR 0084 (Hugo's feed settings; this
  ADR changes its read-only limit for a top-level `rssLimit`), ADR 0085 (Jekyll's feed settings), ADR 0086 (JSON configs are read only), ADR 0083 (the
  Astro and Eleventy feed files, which already take a limit of 1 to 100), ADR 0022 (the section editor keeps the file).

## Context

The site feed holds a fixed number of items. Astro and Eleventy write the limit into the feed file the app owns (1 to 100).
Hugo and Jekyll build their feeds from the config, and the app did not offer that limit: ADR 0084 showed Hugo's as
read-only, and Jekyll had no limit at all.

The limit sits in a nested key in both generators:

- Hugo: `services.rss.limit`, or the top-level `rssLimit` on sites that use it.
- Jekyll (jekyll-feed): `feed.posts_limit`, inside the `feed:` mapping.

The section editor (`core/datafile`) changes one top-level key of a section, or one key of a flat mapping. It refuses a
nested table with an error rather than rewrite it (tested). So Hugo's `services.rss.limit` can't be edited safely, and
Jekyll's `feed.posts_limit` can.

## Decision

**Jekyll.** `feed.posts_limit` is edited through `datafile` with section `feed`. If the file has no `feed:` section, the
edit adds one at the end, as the section editor does for any new section. The rest of the file is unchanged, and the
result is read back.

**Hugo.** The top-level `rssLimit` is edited, when the site has it. The nested `services.rss.limit` is shown read-only,
with a note to set it by hand. If the site has neither, the limit is shown as unset and not editable; the app does not
create `rssLimit`, since Hugo's current key is the nested one.

**Values.** A limit is from 1 to 100, as for the generated feeds. A save sends the limit with every save; 0 means "leave as
it is", since a limit of 0 is not valid. A value outside 1 to 100 is refused as invalid.

**JSON configs** stay read only (ADR 0086), so a limit change in one is refused.

**Zola** is not changed here. Its `feed_limit` is a separate decision.

## Consequences

- Hugo sites that use `services.rss.limit` see the limit but can't change it in the app until a later slice handles nested
  tables. The note says so.
- The Jekyll save adds a `feed:` section to a config that has none, only when the limit is changed.
- The limit applies to the site's own feed. It does not change the feed file the app writes for Astro or Eleventy.

## Verification

- `go test ./sitefeed -run Limit`: Hugo `rssLimit` is read and edited with other lines kept; the nested Hugo limit is read
  only with its note; Jekyll `posts_limit` is read and edited; a missing `feed:` section is added; a 0 or 101 value is
  refused; an unchanged limit leaves the file as it was.
- `go test ./bridge -run ConfigFeedLimit`: a Jekyll limit is saved to a draft and published, and the status reads it back;
  a Hugo site with the nested key refuses a limit change.
