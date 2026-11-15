# fixtures

Small real-world-shaped sites used by golden tests (frontmatter round trips, schema parsing, inference). One folder per generator: `hugo/`, `jekyll/`, `astro/`, `eleventy/`, `zola/`, plus `pages-cms/` and `decap/` with their config files. Add files exactly as real projects write them (comments, odd quoting, TOML `+++`), because byte-stable round trips are the point.

Each generator folder also has the marker files schema inference detects it by: `hugo/hugo.toml`, `jekyll/_config.yml` (which declares the `recipes` collection in `_recipes/`), `astro/astro.config.mjs` and `astro/src/content.config.ts`, `eleventy/.eleventy.js`, `zola/config.toml` and `zola/templates/`. The schemas inferred from these sites are snapshotted in `core/schema/testdata/inferred/`.
