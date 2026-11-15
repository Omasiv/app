# 0007: Schema loading and inference adapters

- Status: accepted (2026-11-15, revised the same day after review)

## Decision

`core/schema` turns a site's files into one `Schema` (collections and their fields). It reads the site through `io/fs.FS`, so it knows nothing about git or the OS.

**Loading.** `Load` uses the first config file found, in the order of ADR 0004: `pressroom.yml` or `.yaml`; `.pages.yml` or `.yaml`; a Decap or Sveltia config at `static/admin/config.yml`, `public/admin/config.yml`, `admin/config.yml` or `src/admin/config.yml`. With no config file the schema is inferred. A config file that exists but is invalid is an error that names the file and, where the parser knows it, the line. `Load` does not fall through to the next source: a silent fallback would show a different schema with no explanation. A config that is valid but defines nothing this app can edit (an empty file, media settings only, single-file entries only) gives an inferred schema with a warning that names the file, so the app is not empty.

**Config files are untrusted input.** They come from whatever repository the user opens. Fields may nest five levels and one file may define 10,000 fields; both are checked while walking, because YAML aliases let a small file describe a huge or endless tree. Merge keys (`<<`) are followed. A collection's `path` and `filename` must be valid slash-separated paths with no `.`, `..` or empty parts and no backslashes; they are refused, not cleaned.

**What the Decap and Pages CMS parsers decide beyond the type table.** A top-level field named `body` is the file body whatever its widget. A select that takes several values is a list of selects. Decap lists with `types`, and Pages CMS fields with no type, are `raw`. Collections that store data files (YAML, JSON or TOML without frontmatter, by `format` or by extension) are skipped with a warning. Decap's `path` template becomes part of the filename (`{slug}/index.md`). Filename tokens other than `{slug}`, `{year}`, `{month}` and `{day}` are kept and warned about.

**Inference is an adapter framework.** An adapter knows one site generator:

```go
type Adapter interface {
	Name() string
	Detect(site fs.FS) bool
	Collections(site fs.FS) (collections []Collection, warnings []string, err error)
}
```

`InferWith` uses the first adapter whose `Detect` is true. If that adapter finds no collections, or no adapter detects the site, the generic adapter answers. What an adapter returns is finished (labels, defaults) and validated; an invalid proposal is `ErrInfer`, not `ErrConfig`, because there is no config file to blame. What content files hold cannot cause it: keys that cannot be fields are skipped with a warning.

Detection order is astro, eleventy, jekyll, zola, hugo, generic. Astro and Eleventy have config file names nobody else uses. Zola comes before Hugo because both use `config.toml`; Zola's check (a `base_url` key, or a `templates` folder) is the narrower one.

**Two helpers do the shared work**, so an adapter only adds what its generator defines:

- `ScanCollections` walks the given root folders breadth-first and proposes a collection for each folder that directly holds content files. A folder whose only content file is `index.md` or `index.mdx` is an entry of its parent (a page bundle). A folder reached from two roots is proposed once. The site root can be a root but is never a collection. With `Flat`, each root is one collection and its sub-folders hold its entries; the Jekyll adapter uses it, because year and category folders under `_posts` are still posts.
- `SampleFields` reads a collection's files and proposes a type for each frontmatter key from its values. Values it cannot type become `raw` fields with a warning. `select` is never inferred. A key is `required` when every sampled file has it and at least two were sampled.

**Limits**, all named constants: 20 sampled files per collection (file names sorted descending, so dated names give the newest), 256 KiB per sampled file, folder depth 4 below a root, 50 collections, 5000 folders read per scan (when the budget runs out, folders already read are still proposed and a warning says the rest were not scanned), 1 MiB per config file.

**What each adapter reads today**

| Adapter | Detected by | Content |
|---|---|---|
| astro | `astro.config.*` | folders under `src/content` |
| eleventy | `.eleventy.js`, `eleventy.config.*` | `src`, `content`, `posts`, `blog`, then the rest of the site; not `_includes`, `_data`, `_layouts` |
| jekyll | `_config.yml`, `_config.yaml` | `_posts` (dated file names) and each collection named in `_config.yml`, under `collections_dir` if set |
| zola | `config.toml` with `base_url` or next to `templates/` | folders under `content`, not `_index.md` |
| hugo | `hugo.*`, `config.*`, `config/_default/` | folders under `content`, not `_index.md` |
| generic | always | `content`, `_posts`, `src/content`, `posts`, `blog`, `docs` |

Every adapter still takes its fields from sampled files. The generator's own source of truth plugs in behind the same interface later: Astro's Zod schemas in the content config, Hugo archetypes and `cascade`, Jekyll front matter `defaults`. The Astro adapter already warns when a content config exists and is not read.

## Adding an adapter

1. Implement `Adapter` in `core/schema/adapter_<name>.go`. Use `ScanCollections` for the folders and replace or adjust the fields where the generator defines them.
2. Add it to `Adapters()` before `Generic()`, ahead of any adapter whose marker files it shares.
3. Add a fixture site under `spec/fixtures/<name>/` with the marker file, and a snapshot in `core/schema/testdata/inferred/` (`go test ./core/schema/ -run TestInferFixtures -update`, then read it against the fixture).

## Consequences

- An inferred schema is a guess from at most 20 files. It is meant to be shown as a proposal the user can save as `pressroom.yml`, not treated as the truth.
- Nested keys come out in first-seen order across files but alphabetical within one map, because decoded frontmatter maps have no order.
- Lists of numbers, mixed lists and objects nested more than three deep are `raw`.
- Single-file entries (`files:` in Decap, `type: file` in Pages CMS) are skipped with a warning.
- `Collection` does not say whether entries may live in sub-folders. Jekyll collections are proposed as one collection per root, but whoever lists entries (`core/content`) has to decide how sub-folders are read; a Markdown file inside a Hugo page bundle still shows up as its own collection.
- Not checked against the tools' current docs: Pages CMS's default filename, its `options.multiple`, and that it picks a data format from the file extension.
- Not done here: wiring into `core/api` (`GetSchema`, `ProposeSchema`), which needs an `fs.FS` view of a git revision from `core/gitsync`; writing `pressroom.yml` (`SaveSchema`).
