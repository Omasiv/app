# 0019: Frontmatter line patching, and an entry's atproto link

- Status: accepted (ported from pressroom, its suite passes unchanged; the entry link is tested against it)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0006 (frontmatter line patching), ADR 0018 (the product layer that uses the link)

## Context

Publishing an entry to atproto writes the document's record URI into the entry's frontmatter before the
publish commit, and the Bluesky post's reference after the post. The file must stay byte-identical apart from
those keys: a re-serialised file would churn every line of a user's content on each publish. Pressroom's
`frontmatter` package does the reading and the patching; the core needs it for the same reason.

## Decision

1. **Port `frontmatter` into `core/frontmatter` unchanged.** The package is YAML, TOML and JSON-object aware, and
   it patches only the lines of the key that changed. Its suite, its fuzz targets and its golden tests come with it.
   The new dependency is `github.com/pelletier/go-toml/v2`, which the package already used.
2. **The shared fixtures move to `spec/fixtures`.** The golden tests read the same sample sites that pressroom's do
   (Jekyll, Hugo, Zola, Astro, Eleventy, Decap, Pages CMS and edge cases). They are the conformance data for the
   format, so they live at the repo root, not inside one package.
3. **An entry's link is one map under the site's key** (default `atproto`): `uri`, optional `publish`, and whatever
   else the app writes (the Bluesky reference). `ReadLink` keeps keys the app does not own so write-back does not
   drop them.
4. **`PlanEntry` decides an entry's atproto state from its file.** A new key is minted from the TID clock and
   written before the publish commit. An existing URI keeps its key when it names this site's document record; a
   URI of another repo is replaced. An explicit opt-out is recorded so later publishes keep it, and it writes no
   record.

## Consequences

- Entry files are only edited on the key the app owns; the rest of each file is untouched byte for byte.
- A retry after a failed write uses the same key, so no duplicate document record is made.
- Still to build: wiring `PlanEntry` into `core/site` Publish (the write goes into the publish commit), the pending
  and retry states, the Bluesky post's write-back, and the well-known file's commit.

## Alternatives considered

- **Parse and re-serialise with a YAML encoder.** It reorders keys and changes quoting across the whole file.
  Rejected: the byte-identical guarantee is the reason the package exists.
- **Keep the frontmatter in the shell.** The publish plan needs it in the core, where the git work happens.
  Rejected.

## Verification

- `go test ./frontmatter`: pressroom's suite, including the golden round trips over `spec/fixtures`, edit
  behaviour, the TOML and YAML readers, and fuzz seeds.
- `go test ./standardsite`: link reading and writing, key minting and reuse, foreign-URI replacement, explicit
  opt-in and opt-out, and unchanged read-only files.
