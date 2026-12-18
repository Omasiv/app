# 0087: Old versions are read with the current schema

- Status: accepted
- Date: 2026-12-18
- Related: pressroom ADR 0008 (reading a schema from a git revision, which Omasiv does not do), ADR 0081 (the publish gate
  checks against the current schema), ADR 0040 (moving entries between collections).

## Context

Omasiv reads the schema from the publish branch's tip (`schema.Load(snap.Main)`). Viewing an entry's history opens an old
version (`OpenAt`) and restores one (`Restore`). Those paths parse the old file with the current collection. A reader could
expect an old version to be read with the schema that was in force then. Pressroom's ADR 0008 reads schemas from a
revision for a different reason (to serve the schema of a clone's revision), so it does not settle this.

Reading the code, the current schema shapes an old version in two places only:

1. `CheckPath(c, p)` decides whether the path is an entry of the collection. The path is the entry's current path, so an
   entry that is in the collection today passes.
2. `entryFiles(c, tree, p)` decides which files a page bundle holds, from the path's shape under the collection folder.
   The folder is the current one, and it already matches the path.

`readEntry` keeps every frontmatter key the file has, whether or not the schema declares it, so an old version does not
lose fields the schema has since dropped.

## Decision

Old versions are read with the current schema. Schemas are not read from revisions.

- Viewing an old version shows all its frontmatter fields, including ones the schema no longer declares.
- Restoring an old version writes its files back as they were, so no field is lost on restore.
- Publishing a restored version is checked against the current schema (ADR 0081). A restore that breaks a current rule is
  refused until the entry is fixed. This is intended.

## Consequences

- No change to the code. The check found no bug in this path, and the two behaviours above are now covered by tests.
- Not covered: history is path-based. An entry moved to a new path (by a collection's folder or filename rule changing, or
  by a move) shows history only for its current path. Reading old names would need a rename-aware history, which is a
  separate decision.

## Verification

- `go test ./content -run "OldVersion|RestoringABundle"`: an old version shows a field the schema no longer declares; a
  bundle restored from an older revision gets back a file the current tree no longer has.
