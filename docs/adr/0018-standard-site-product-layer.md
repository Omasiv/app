# 0018: The standard.site product layer: settings, records and Bluesky posts, above the protocol client

- Status: accepted (verified against the in-process fake PDS; the git and frontmatter side is not yet built)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0017 (the protocol client this sits on), ADR 0014 and 0016 (the same split: a provider below,
  the product above), pressroom ADR 0016 (the product decision this implements in part)

## Context

Pressroom publishes a site to atproto as a `site.standard.publication` record, with one
`site.standard.document` record per entry, and can post an entry to Bluesky. Its product code is spread across
the settings file, the schema, the frontmatter, the git publish pipeline and the Bluesky post path, and about
1,700 lines of it. Most of the logic is not tied to git: the settings rules, the record shapes, the text limits and
the post builder can be stated on their own. The git side (writing an entry's record URI into its file before the
publish commit, the pending state, retry, offline publish) depends on the frontmatter and site packages that the
core does not have yet.

## Decision

1. **`core/standardsite` holds the product rules and their records, and takes plain values.** It does not read
   frontmatter, content files or git. The caller supplies an entry's title, slug, dates, text and tags.
2. **Settings are `.omasiv/atproto.yml`, parsed with `gopkg.in/yaml.v3`** (the new dependency, already used by
   pressroom). `ParseSettings` applies defaults; `Validate` checks the DID, the publication URI, the https address,
   the frontmatter key, the well-known path, and each collection's publish mode and URL pattern (a path with
   `{slug}`). Validation takes collection names, not a schema type.
3. **Records are built from one place.** `PublicationRecord`, `DocumentRecord` (its path from the collection's
   pattern, its dates in UTC, its text limited to the lexicon's sizes, its tags cleaned, and `bskyPostRef` only
   when the post has both a URI and a CID) and `PostRecord` (the Bluesky post).
4. **Bluesky posts** are limited to 300 graphemes and 3000 bytes, carry link facets with byte offsets, and take
   either an images embed (up to four, which replaces the card) or an external card with a thumbnail. Thumbnails
   must be images of at most 1 MB.
5. **Grapheme counting is an approximation** of Unicode segmentation (combining marks, skin tones, ZWJ sequences
   and flag pairs), as pressroom's is. Adding `rivo/uniseg` would make it exact; that is a dependency decision, and
   Bluesky checks the limit again on its side.
6. **Calls return the session.** `PutPublication`, `PutDocument`, `PutPost` and the deletes pass through the
   protocol client, and each returns the updated session.
7. **Record keys are the caller's.** A key comes from the TID clock once, and is kept with the entry, so a retry
   writes the same record and a post replaces rather than duplicates.
8. **The fake PDS moves to `core/internal/fakepds`,** so the atproto and standardsite tests share one. It takes no
   import of `core/atproto`, which keeps the test build free of cycles.

## Consequences

- The settings rules, record shapes and post limits are tested without a network.
- Still to build, in a layer above this one: reading and writing an entry's frontmatter (`atproto` key with `uri`,
  `publish` and `bluesky`), the publish flow that writes the URI into the publish commit and then the record (with
  pending state and retry), the well-known file and its commit, and the enable and disable flows that commit the
  settings. Those need `core/site`'s publish path and a frontmatter package.
- The Bluesky reference is written back to the entry through the same layer, so the post, the document and the
  entry stay in step.
- A session still has to be refreshed once at a time per account; that rule stays with the shell, as ADR 0017 says.

## Alternatives considered

- **Port the whole product layer at once.** It would pull the frontmatter, schema and publish pipeline in with it,
  before any of them are designed for the core. Rejected: the parts above are independent of them.
- **JSON for the settings file.** The ADR of pressroom names YAML, and a committed, hand-edited file reads better
  in YAML. Rejected.
- **`rivo/uniseg` for graphemes.** Exact, but a dependency for a counter that Bluesky re-checks. Deferred.

## Verification

- `go test ./standardsite`: settings parsing and defaults; validation cases; a settings round trip; the UTC date
  pattern; the well-known body; publication and document record shapes, fallbacks and limits; Markdown to text;
  grapheme counts; link facet byte offsets; the post limits and embed choice; thumbnail checks; and a lifecycle
  against the fake PDS (publication, document written twice under one key, Bluesky post with an uploaded thumbnail,
  deletes).
