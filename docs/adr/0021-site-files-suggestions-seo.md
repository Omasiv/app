# 0021: Single files, value suggestions and SEO

- Status: accepted (2026-11-17)

## Context

Collections cover posts and pages that share fields. Real sites also have one-off files an editor needs: an About page, a site title, navigation links and social links in a data file or in the generator's config (Hugo's `[params]`, Zola's `[extra]`). Tag and category fields drift when people type values freely. And sharing a site needs a sitemap, a robots.txt and social sharing tags.

## Decision

### Single files

- **Schema.** `Schema.Files` lists single files: `{name, label, path, section, format, fields}`.
  - A `.md` path is a page: fields plus a body.
  - A `.yml`/`.yaml`, `.toml` or `.json` path is a data file: fields only.
  - `section` edits one top-level key of a data file: a TOML `[table]` or a YAML mapping.
  - Fields left out are inferred from the file's values.
- **Where files come from.**
  - pressroom.yml has `files:`. Pages CMS's `type: file` and Decap's file collections are read too; they used to be skipped.
  - A config that lists no files, and a site with no config, gets proposals from its generator:
    - Hugo: the site title and `[params]`, plus `data/*`.
    - Zola: the title, description and `[extra]`.
    - Jekyll: the title, description, author and email, plus `_data/*`.
    - Eleventy: `_data/*`.
    - Astro: `src/data/*`.
  - Collection names may not start with `_`. `_files/<name>` is reserved for file drafts.
- **`core/datafile`** edits data files without mangling them (hard rule 5).
  - YAML and TOML go through the frontmatter line patcher. The file, or the section's lines, are wrapped as a frontmatter block. A YAML section is de-indented first and re-indented after.
  - Every edit is checked by reading the whole file back: it must parse, keys outside the section must be unchanged, the section's sub-tables must be unchanged, and the section must hold what was written. If not, nothing changes.
  - A section the file doesn't have yet is added at the end on the first edit.
  - JSON is edited only when re-encoding the file reproduces it byte for byte: key order kept, its own indent, `<>&` not escaped. Otherwise it is read-only.
  - Dotted keys, inline tables, flow mappings and uneven indentation are read-only, with the reason shown.
  - A TOML section's sub-tables (`[params.social]`) are shown as notes; they aren't editable through the section.
  - Lines of only spaces inside a YAML section are put back byte for byte.
  - Data files whose top level isn't a mapping (a list, as Jekyll's `_data/navigation.yml` often is) aren't proposed.
- **API.** `GetFile` and `SaveFile` work like entries. A save goes to a draft named `_files/<name>`, which is published, discarded and restarted with the existing calls. `DraftSummary.File` says which file a draft changes, matched by draft name first.
  - Files that share a path (Hugo's `site` and `params`) share its draft, and the screen says so.
  - When the file changed on the publish branch since the draft began, the file's screen offers to keep the draft (`RestartDraft`) or discard it.
  - The collections editor writes a Decap or Pages CMS site's single files into the new pressroom.yml, so their names and drafts stay.

### Suggestions

`SuggestValues(site, collection)` returns, from the publish branch:

- every value of the collection's list-of-text fields;
- values of text fields that two or more entries share.

Results are cached per site, publish-branch revision and collection. Values are ordered most used first, and matched ignoring case. The form offers them in a `<datalist>`. A list value typed in another case takes the existing spelling, so "Git" and "git" don't become two tags.

### SEO

Package `feed` reports three parts of a site's search and sharing setup per generator, the same way it handles the feed (ADR 0019). For each part it can also set it up.

| | Hugo | Zola | Jekyll | Astro | Eleventy |
|---|---|---|---|---|---|
| Sitemap | built-in, on/off with `disableKinds` | always on | `jekyll-sitemap` plugin, on/off | reported; `npx astro add sitemap` suggested | a dependency-free `sitemap.11ty.cjs` the app owns |
| robots.txt | `enableRobotsTXT` | always on | `robots.txt` written | `public/robots.txt` written | `robots.11ty.cjs` written |
| Sharing tags | Hugo's internal Open Graph and Twitter templates, inserted before `</head>` | reported | `jekyll-seo-tag` plugin, plus `{% seo %}` before `</head>` unless the minima theme places it | reported | reported |

- Tags are inserted only when exactly one of the site's own templates closes `<head>`. Theme files are never edited. Otherwise the app shows the line to add and where.
- Anything the site already has (its own template, a plugin, a file) is shown as the site's own and not changed.
- Settings › SEO also lists collections missing the fields the tags read, and adds them through `SaveCollections`:
  - Hugo: `description`, `images`.
  - Jekyll, Astro and Eleventy: `description`, `image`.
  - Zola: `description`.
- Saving commits straight to the publish branch, with a stale check (`SEOStatus.Key`).

## Consequences

- Moving a collection to pressroom.yml (the collections editor) keeps the inferred single files, because a config without `files:` still gets proposals.
- Hugo's `_internal/...` templates are the long-standing names. Newer Hugo versions also accept them.
- Astro, Eleventy and Zola sharing tags depend on each site's own layout props, so they are reported with guidance rather than written.
