# 0043: The read API for the shells

- Status: accepted (tested against a real partial clone over the in-process git server)
- Date: 2026-12-17
- Related: ADR 0010 (basic types, typed errors, JSON for structure), ADR 0023 (content layer), ADR 0024 (drafts),
  ADR 0041 (links), ADR 0008 (drafts as branches), pressroom `core/api` (about 130 files)

## Context

The bridge exposed only `Clone` and `Fetch`. The shells cannot yet list collections, entries, drafts or links, so they
cannot show a site. Pressroom's `core/api` covers the whole app through one layer. Omasiv's shells call the core
through `core/bridge` (ADR 0010), so the layer is built there, in slices: this ADR covers the reads.

## Decision

1. **Every operation is stateless.** It takes the clone's directory and the site's publish branch and draft prefix,
   opens the clone, and returns a `Reply`. The shell keeps the site list and the settings, as it keeps accounts and
   tokens (ADR 0032). The core keeps no handle between calls.
2. **Structured results are JSON in `Reply.Value`**, with shapes defined in `core/wire` (`wire/read.go`). The Swift
   models are generated from that package (`cmd/gen-swift`), so a shape cannot drift. An entry's fields are a JSON
   object string (`fieldsJSON`), because their types vary by collection.
3. **Errors use the existing codes** (ADR 0010): an unknown collection or entry is `notFound`, an unreadable file is
   `unknown`, and a repository problem keeps its repo code. Nothing new is invented.
4. **Entry lists come with titles and dates.** `content.Entries` reads titles from files already local and does not
   fetch (ADR 0023). A fresh clone would show slugs, so the bridge fetches the listed entries and lists again. The
   cost is one fetch of each listed entry on first open, capped by `content.MaxEntries` (5000). Later reads of a
   fetched entry are local.
5. **Read operations do not write.** They may fetch the blobs they read from origin; they never change the clone's refs
   or drafts.

The operations: `Collections`, `Entries` (with `limit`, 0 for the default), `Entry`, `Drafts`, `EntryLinks` (a missing
entry is `notFound`), and `BrokenLinks`.

## Correction (ADR 0044)

The first version opened the clone without credentials, so reads of a private site failed with `auth` once a blob was
fetched. Every read now takes a username and a token (see ADR 0044).

## Consequences

- The shells can show a site from a clone with no write path, which makes the first slice of a shell testable.
- External link status is "unchecked" until the shell runs the check (ADR 0042). The shell fills it in.
- Every read call opens the repository again. That costs a small amount per call; a session cache belongs in the shell
  if it matters.
- The first list of a large collection downloads up to 5000 entry files. Pressroom reads these on the device too; the
  size measurement (ADR 0004) should include a list.

## Not included (later slices)

- **Writes:** saves, deletes, moves, duplicates, restores, publish and discard. These use the content layer's existing
  checks and get their own ADR.
- **Posting and settings operations** for Bluesky, the fediverse, Micropub and dev.to, which need the shell's accounts.
- **The site-level overview, stats, search, media and reader** areas of pressroom's `core/api`. Each is a separate
  slice.

## Verification

`go test ./bridge`, against a bare repository seeded with a collection, two entries and their links:

- collections are listed with their page address rule and format;
- entries are listed with the front matter title (not the slug), and an unknown collection is `notFound`;
- an entry is read with its body and fields as JSON, and a missing entry is `notFound`;
- an entry's outgoing and incoming links are listed, with the broken link marked and the good one linked;
- the broken list has the one missing target;
- a draft saved through the content layer is listed with its touched path, base and time.

`go test ./cmd/gen-swift` passes against the regenerated `apple/MyApp/Generated/Models.swift`.
