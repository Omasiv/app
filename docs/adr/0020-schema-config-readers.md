# 0020: Reading the site's config: omasiv.yml, .pages.yml and Decap

- Status: accepted (the readers pass pressroom's tests, minus the writer tests)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0007 (schema loading and inference), ADR 0006 (frontmatter), ADR 0019 (frontmatter
  patching, the other half of reading entries)

## Context

A site describes its content in one config file: the app's own `omasiv.yml`, Pages CMS's `.pages.yml`, or Decap's
(and Sveltia's) `admin/config.yml`. The app turns that into one `Schema` (collections, fields, single files, media)
that every other layer reads. Without it the core cannot list entries, show a form, or publish. Pressroom's schema
package also infers a schema from a site's files when no config exists, writes `omasiv.yml` back, and carries the
product sections (atproto, Bluesky, fediverse, Micropub, dev.to). Those are separate concerns with their own slices.

## Decision

1. **`core/schema` reads the three config sources and nothing else.** `Load` takes the first config file in
   precedence order (`omasiv.yml`/`.yaml`, `.pages.yml`/`.yaml`, then the Decap paths) and parses it with
   `ParseOmasiv`, `ParsePagesCMS` or `ParseDecap`. The walker in `yamlnode.go` enforces the limits: five levels of
   fields, 10,000 fields, alias bombs and alias cycles refused, merge keys followed, and a 1 MiB file limit.
2. **Load never falls through.** A config that exists but is invalid is an error that names the file. A config that
   is valid but defines no collections is returned as it is, with a warning that names the file.
3. **Single files** (`files:` in omasiv.yml and Decap, `type: file` in Pages CMS) are completed from the file itself
   when the config gives no fields, using the sampler. A file that does not exist yet keeps no fields and says so.
4. **`core/datafile` is the YAML, TOML and JSON editor for data files**, ported with its tests. Single-file fields
   need it.
5. **Inference comes in ADR 0021.** With no config, or a config with no collections, `Load` infers a schema.
   Writing `omasiv.yml` (`SaveSchema`) is not ported yet.
6. **Product sections are out of the struct.** `Atproto`, `Fediverse`, `Bluesky`, `Micropub` and `Devto` are not in
   `Schema` yet. Each comes with its own ADR, and each has its own `.omasiv/*.yml` file read through the same
   pattern: a valid file sets the section, an invalid one sets its error, and content keeps working.
7. **Media falls back to a guess** (ADR 0021) when the config names none.

## Consequences

- A site with a config file can be listed and edited without the inference code.
- The shared fixtures under `spec/fixtures` are now read by the config tests as well as the frontmatter tests.

## Verification

- `go test ./schema`: the precedence of the config files; invalid configs as errors that name the file; empty,
  media-only and file-only configs as warnings; alias bombs, alias cycles and merge keys; path and filename rules;
  body fields; Decap and Pages CMS mappings; the view and rule parsing.
- `go test ./datafile`: the data file editor's tests as ported.
- `golangci-lint run ./...` reports 0 issues.
