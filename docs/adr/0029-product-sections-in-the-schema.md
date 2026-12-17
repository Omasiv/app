# 0029: The product sections in the schema

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0019–0022 (the schema readers and writer), ADR 0027 (Bluesky settings), ADR 0028 (Bluesky posting),
  pressroom's `schema/atproto.go`, `fediverse.go`, `micropub.go`, `devto.go` and their tests

## Context

The schema describes the site's content: its collections, files and media. Each destination the app posts to has
its own settings file in `.omasiv/` (atproto, Bluesky, Fediverse, Micropub, Devto). Pressroom reads all of them into
its schema, so the editor, the publish code and the settings screens see one description of the site. Bluesky was
the first section ported (ADR 0027); this ADR ports the rest.

Atproto's settings file was already read by `standardsite`, which owns the publication record and the entry
records. Two parsers for one file would drift.

## Decision

1. **Five sections on `Schema`:** `Atproto`, `Bluesky`, `Fediverse`, `Micropub`, `Devto`. Each is nil when its file is
   absent, and each has a `*Error` string when the file exists but is invalid. An invalid file never stops the
   schema from loading, so the editor still opens; the section is off and the error says why.
2. **Atproto is read by `standardsite`.** `loadAtproto` calls `standardsite.LoadSettings` and checks the result
   against the site's collections with `Settings.Validate`. The schema holds `*standardsite.Settings`, so the file
   has one parser.
3. **The other four sections are pressroom's readers,** ported as they are: parse, validate, marshal, and load. The
   shared checks (DID and key patterns, URL patterns, template tokens, post modes) are in `patterns.go`, once.
4. **Keys are claimed in a fixed order** (atproto, fediverse, bluesky, micropub, devto). After every section loads,
   `checkKeys` drops a section whose key is `crosspost` (reserved for skips, ADR 0056) or is already claimed by an
   earlier section. The dropped section's `*Error` says which key it clashed on. The outcome does not depend on the
   order the files are read in.
5. **Load never fails for a section.** Only the main config (`omasiv.yml` and the others the schema reads) can make
   `Load` return an error, as before.

## Consequences

- `Schema.CrossKeys` lists every feature's key, so a settings screen can show which key each feature owns.
- A site with an invalid Micropub file still gets its Bluesky posting and its editor; the Micropub error is shown.
- The schema now reads five settings files on every load. Each is small and is fetched with the config (ADR 0027).

## Not included

- Micropub and Devto posting; only their settings are read here. Their flows are later slices.
- The schema's JSON for the interface: the new fields are in the JSON, but the Swift model is not regenerated here.
  That needs the Xcode build, which is not run in this environment.

## Verification

- `go test ./schema`: the sections load with their defaults and their own rules (ported from pressroom's tests,
  including the fediverse round trip against pressroom's fixture); an invalid file is reported and the schema still
  loads; the atproto section loads from `standardsite`'s file; two features sharing a key drop the later one.
