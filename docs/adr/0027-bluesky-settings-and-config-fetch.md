# 0027: Bluesky cross-posting settings in the schema, and fetching config before it is read

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0025 (the Bluesky reference carry), ADR 0026, pressroom ADR 0055 (cross-posting) and 0056
  (per-entry skips)

## Context

ADR 0025 carried a Bluesky post reference from the record, because the frontmatter key that holds it is named in
Bluesky settings that the core did not read. Two things were needed to read them:

1. The Bluesky settings file (`.omasiv/bluesky.yml`) and its checks, which pressroom keeps in its schema package.
2. A way to read the config files at all. The publish branch is a blob-free clone, and the schema reads its
   config through the lazy file system: a config file that is not local fails with `blobNotLocal`. Until now the
   tests fetched those files by hand, so the gap did not show. Production would have hit it on every snapshot.

## Decision

1. **Bluesky settings are part of `schema`.** `Schema.Bluesky` is loaded with the config, in the same way as the
   rest of the site's schema. `ParseBluesky`, `MarshalBluesky` and `CheckBluesky` follow pressroom's rules: the DID
   must be `did:plc` or `did:web`, the URL https, the key a usable frontmatter key, each collection's mode explicit,
   auto or off, its URL pattern and its template tokens valid against the collection.
2. **Key ownership.** A feature's key may not be `crosspost` (reserved for per-entry skips, ADR 0056) and may not be
   another feature's key. `CrossKeys` lists the keys the schema knows. ADR 0029 completes the list with the other
   sections; the rule is checked once after every section loads.
3. **Skips.** `CrosspostSkips` reads an entry's `crosspost:` map: destinations set to `false`.
4. **Config is fetched when a snapshot is taken.** `site.Fetch` makes named files of a revision local, skipping
   those the revision lacks. `content.Current` fetches `schema.ConfigPaths()` (the config files and the Bluesky
   file) and the atproto settings file on every snapshot. A caller of `Current` can read the schema without
   fetching anything.
5. **Publish uses the Bluesky key.** A document record's reference is read from the entry's frontmatter under the
   key the site's Bluesky settings name (`bskyKey` in publish). When the site has no Bluesky settings the key is
   empty and the reference is carried from the record, as ADR 0025 describes.

## Consequences

- A site with Bluesky settings and an entry that carries its post reference gets that reference on the document
  record at publish, not only the reference that was already there.
- Every snapshot now fetches a few small files. Those files are read on every request anyway, so the cost is one
  fetch per file per revision, after which they are local.

## Not included

- The Bluesky post itself (ADR 0028, next).
- The atproto, fediverse, Micropub and Devto sections (ADR 0029).

## Verification

- `go test ./schema`: loading the Bluesky settings with defaults and their rules; each bad setting is `ErrConfig`;
  a `crosspost` key is refused; the settings survive a marshal and parse; skips are read.
- `go test ./publish`: a publish of an entry whose frontmatter has a Bluesky reference writes it to the document
  record, on a clone where no config file was fetched by hand.
