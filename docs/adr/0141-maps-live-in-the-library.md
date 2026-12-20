# 0141: Maps live in the Library

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Supersedes: the storage, scope and node kinds of 0059, 0060, 0061 and 0062. The map file, the layers, the edits and the renders stay
- Related: 0072, 0074, 0132. In pressroom: ADR 0068, `core/api/maps*.go`, `core/maps/discover.go`

## Context

The core kept maps in a site's repository and drew them from the site's entries. The user decided that maps belong to the Library and are not
put in a site, as in pressroom. No screen used the site maps yet.

## Decision

1. **A map is a folder in the Library**, `maps/<id>/`, with the same files as before. A change is one local commit under the Library's write
   lock, and a sync sends it. The bridge calls take the data directory, as the calls for notes do.
2. **The scope is pressroom's**: `library.notes`, `library.saved`, `tags` and `seeds`, and `sites`, which is read and kept. Keys, reasons and
   the input digest are pressroom's too, so both apps write the same bytes for the same map.
3. **Lines are found, never guessed**: a note links to a note, a note cites an address, and a note has a tag. An address that is a saved link
   is drawn as that link.
4. **Live titles come from all notes and saved links**, whatever the scope. One that is gone is `missing`.
5. **Site entries are not read yet.** A map whose scope names sites keeps what was found before: a refresh writes nothing and says why, and its
   scope cannot be changed here. An entry keeps its stored title and is not called missing.
6. **Notes and saved links can be added by hand.** Reader items wait for the Reader's screens.

## Consequences

- The code that read a site's entries for a map is removed. Entries can come back as another input of the same discovery.
- Maps that were made in a site's repository by an earlier build are not moved. No released build made any.
- Two devices that refresh a map differently before a sync get a conflict on `discovered.yml`. Either side is right, and a refresh builds it
  again.

## Verification

`go test ./maps ./library ./bridge`: pressroom's discovery, merge and file tests; the map operations; discovery from real notes and saved links;
a map with sites is kept as it is.
