# 0018: Editing collections from the app

- Status: accepted (2026-11-17)
- Builds on ADR 0004 (config precedence) and ADR 0007 (schema adapters).

## Context

A site's collections come from `pressroom.yml`, `.pages.yml`, a Decap config, or are inferred from its files. Until now they could only be changed by editing those files by hand.

## Decision

**The app always writes `pressroom.yml`.**
- On a site already using `pressroom.yml`, only its `collections:` block is replaced. Every other line stays byte-identical, including comments, media and keys the app doesn't know, and comments above the next key. CRLF files stay CRLF.
- On a site whose collections come from `.pages.yml`, Decap or inference, the first save creates `pressroom.yml` with the current collections and any configured media. Media the app guessed is left out. The new file then takes precedence (ADR 0004). The other config is left untouched, so tools that read it keep working.
- If the collections are unchanged, nothing is written.
- The block's end is found from its own lines (indented lines and `- ` items), so comments, blank lines, `...`/`---` markers and later documents after it are kept even when `collections:` is the last key.
- The app refuses to edit a file whose collections block defines a YAML anchor, or that mixes LF and CRLF line endings, rather than risk changing other lines.
- The written file is parsed back and must give exactly the collections saved.
- Defaults are left out of the file: a label that is just the name, `{slug}.md`, YAML frontmatter, and the item type a list implies.

**What can be edited:**
- collections: add, remove, reorder, name, label, folder, file-name pattern, format;
- fields, nested up to the schema's depth limit (5): name, label, type, required, select options, list item type, object sub-fields, and the media target for image and markdown fields.

**`SaveCollections` commits straight to the publish branch**, like a direct save.
- The editor sends the collections it opened with. If the site's collections changed since, the save is a stale conflict.
- Each collection carries the name it had when the editor opened, so a rename can be followed. In the same commit, `.pressroom/atproto.yml` renames that collection's settings, and drops the settings of a removed collection.

Removing a collection and adding a new one with the same name counts as a new collection: its atproto settings are dropped.

**Entry files are never moved or changed.** Renaming a collection or changing its folder only changes the config. The editor warns that files must be moved by hand. Removing a collection keeps its files.

## Consequences

- Sites adopt `pressroom.yml` the first time they edit collections in the app. Precedence makes that switch explicit, and it can be undone by deleting the file.
- A `.pages.yml` or Decap config stops being read once `pressroom.yml` exists, even though it stays in the repository.
