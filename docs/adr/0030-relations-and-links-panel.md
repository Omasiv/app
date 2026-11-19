# 0030: Relation and ref fields, and the entry's links

- Status: accepted (2026-11-19)

## Context

The build list (`docs/plan.md` section 11, items 8 and 9) asks for fields that point at other things, and for a side panel that shows what an entry links to and what links to it.

## Decision

- **Two field types.** `relation` points at an entry of another collection (`to` names the collection). `ref` points at a record in a data file (`file` is its path, `key` the top-level key that holds the records, empty for the file itself). Several of either is a `list` with `of: relation` or `of: ref`; `to`, `file` and `key` sit on the list field. They are written to `pressroom.yml` and edited in Settings > Collections ("Collection", "Data file", "Records under").
- **What is stored.** A relation stores the target entry's repository path (what `relref`-style links use; it cannot be ambiguous). A ref stores the record's key in the data file (an author id). Moves and renames do not rewrite either.
- **Records of a data file** are a mapping (each key is a record; at the top level in file order) or a list whose items are mappings with `id`, `slug` or `key`, or plain strings. The label is the record's `name`, `title` or `label`, else its key; a key whose value is a string is labelled with it. `DataRefOptions(file, key)` and `RelationOptions(collection)` return `Option{value, label}`; the app picks, it never types a path.
- **Health catches what breaks.** A relation whose target is not in its collection is a "Broken relation" issue (a Relations tab and tile). Refs are not checked yet.
- **`EntryLinks(ref)`** returns the entry's outgoing links (internal ones that reach an entry carry `Target`; external ones show the device's cached result, or `unchecked`) and the links in other entries that reach it (a `#fragment` counts; a link from the entry to itself does not). It reads the last synced revision, like the link check; edits in a draft are not seen until published. No network.
- **The outline and the status line are TypeScript, not core services.** They work on the text in the editor, which is not saved yet; a core call per keystroke would be wrong. `outline()` and `readingStats()` live in `ui/editor`.

## Left out

Checking refs in Health; renaming a collection that a relation points to (the save fails with "no collection named …" until the field is updated); relation widgets from Decap and Pages CMS configs; backlinks from frontmatter relations; a draft-aware `EntryLinks`.

## Consequences

- A config that uses `relation` or `ref` is rejected by older builds ("unknown type"). There are no users yet, so no fallback.
- A moved target shows up in Health as a broken relation rather than being fixed silently.
