# 0021: Inferring a schema from a site's files: generator adapters

- Status: accepted (the adapters pass pressroom's tests and its inference snapshots unchanged)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0007 (schema loading and inference adapters), ADR 0020 (the config readers this falls back from)

## Context

Many sites have no config file. The app still needs a schema to show their content, so it guesses one from the
files: which folders hold entries, and which frontmatter keys each folder uses. Guessing differs by generator
(Hugo's `content`, Jekyll's `_posts`, Astro's `src/content`), so the guess is made by one adapter per generator,
with a generic one for everything else.

## Decision

1. **`Adapter` is an interface**: `Name`, `Detect(site fs.FS) bool`, and `Collections(site fs.FS)`. `InferWith`
   uses the first adapter that detects the site. If that adapter finds no collections, or none detects the site,
   the generic adapter answers. The order is astro, eleventy, jekyll, zola, hugo, generic.
2. **Two helpers do the shared work.** `ScanCollections` walks the root folders breadth-first (depth 4, at most 50
   collections, at most 5,000 folders read) and proposes a collection for each folder that directly holds content.
   A folder whose only content is an `index.md` is a page bundle of its parent. `SampleFields` reads up to 20 files
   per collection (newest names first, at most 256 KiB each) and proposes a type for each key. Values it cannot type
   become `raw` with a warning. `select` is never inferred.
3. **Adapters are sure before they claim.** Each adapter's marker is narrow: Astro and Eleventy have config names
   nobody else uses; Zola is checked before Hugo, because both use `config.toml`, and Zola needs a `base_url` key or a
   `templates` folder.
4. **An inferred schema is a proposal.** The result is validated, and an invalid proposal is `ErrInfer`, not
   `ErrConfig`, because there is no config file to blame.
5. **The media folder is guessed** when the config names none: an existing `images` folder under `static`,
   `public`, `assets`, or at the root, else one inside the generator's static folder. The guess is marked `Inferred`.
6. **Single files with no config** are proposed for the generator's own pages (`inferFiles`).

## Consequences

- A site with no config shows a proposed schema with its warnings. The shell can offer to save it.
- Adapters that read a generator's own source of truth (Astro's Zod schemas, Hugo archetypes, Jekyll `defaults`)
  plug in behind the same interface later. Astro already warns when its content config exists and is not read.
- Saving the proposal as `omasiv.yml` (`SaveSchema`) is not ported yet. Until it is, the proposal lives only in memory.

## Verification

- `go test ./schema`: the adapter tests, the `testdata/inferred` snapshots for each generator (compared against the
  fixtures under `spec/fixtures`), the scanner's budget and order rules, and the inference of odd keys.
