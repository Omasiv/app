# 0094: Reading collection definitions for the editor

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0090 (creating and editing collections, whose save takes the definitions this ADR returns), ADR 0022 (the
  schema writer), ADR 0031 (entries cross the bridge as JSON strings where the shape is not a wire type).

## Context

The collection editor needs each collection's full definition: its fields, their types and rules, and the options a
field takes. ADR 0090's save compares the editor's copy with the site's collections, so the editor has to start from the
same definitions. The existing `Collections` call returns only names, labels, paths, formats and page addresses, so the
editor has nothing to open.

A typed wire model would have to flatten the optional numeric rules (`Min`, `Max`), which are pointers, and the nested
field types, which is where a model can drop a property a save then loses. The collection definition is also already
JSON (the save takes it that way).

## Decision

**`CollectionDefinitions` returns the site's collections as JSON**, in the bridge's `Value` as a JSON string, the same
shape `SaveCollections` takes as its `opened` argument. It is a read: nothing is written.

- The JSON is the schema's own encoding of `[]schema.Collection`, so a round trip (read, edit, save) loses nothing.
- An empty site returns `[]`, never `null`.
- The Swift shell decodes it with its own model. The wire generator doesn't produce that model, by choice: a generated
  model would be a second, lossy copy of the definition.

## Consequences

- The Swift shell has a hand-written definition model that must match the schema's JSON. Changes to the schema's JSON
  tags are a shell change too.
- The stale check in `SaveCollections` compares the editor's copy with the site's, so the read and the save must use the
  same encoding. A test covers a round trip.

## Verification

- `go test ./bridge -run CollectionDefinitions`: the read returns the site's collections with their fields; an empty site
  returns `[]`; the value read back into `SaveCollections` as `opened` is accepted, and an unchanged save writes nothing.
