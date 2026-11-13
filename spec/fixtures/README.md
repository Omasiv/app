# fixtures

Small real-world-shaped sites used by golden tests (frontmatter round trips, schema parsing, inference). One folder per generator: `hugo/`, `jekyll/`, `astro/`, `eleventy/`, `zola/`, plus `pages-cms/` and `decap/` with their config files. Add files exactly as real projects write them (comments, odd quoting, TOML `+++`), because byte-stable round trips are the point.
