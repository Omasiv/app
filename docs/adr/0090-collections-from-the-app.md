# 0090: Creating and editing collections from the app

- Status: accepted
- Date: 2026-12-18
- Related: pressroom ADR 0018 (editing collections from the app), ADR 0020 and ADR 0022 (reading the config and writing
  omasiv.yml without touching the rest of the file), ADR 0081 (the publish gate), ADR 0088 (the build marker). Omasiv's
  per-collection settings are `.omasiv/bluesky.yml`, `devto.yml`, `fediverse.yml` and `micropub.yml`.

## Context

A site's collections are read from its config (omasiv.yml, Decap, Pages CMS, or inferred from its files). Until now the
app could read them and show them, but not change them. The schema writer (ADR 0022) can already replace the collections
block of omasiv.yml and leave the rest of the file alone.

## Decision

**`SaveCollections` writes omasiv.yml as a draft** (`site-files/collections`), like the feed and SEO drafts (ADR 0083,
ADR 0089). The shell publishes it, as for any config change.

- A site that already uses omasiv.yml keeps every other line, through `schema.WriteOmasiv`.
- A site whose collections come from another config, or are inferred, gets a new omasiv.yml holding its collections and
  its configured media. Inferred media is left out. That file then takes precedence (ADR 0004). The other config stays.
- If the collections are unchanged, nothing is written and the reply has no draft.
- The result is validated (`schema.Schema.Validate`) before it is written, and read back after. It must give exactly the
  collections saved.

**What can be edited:** a collection's name, label, folder, file-name pattern and format, and its fields. Fields are
added, removed, reordered and changed in the same way the schema allows.

**Stale check.** The editor sends the collections it opened with. If the site's collections have changed since, the save
fails as stale and nothing is written.

**Renames and removals.** Each collection is sent with the name it had when the editor opened (`from`). A collection
whose name changed, or that was removed, is refused if any of the four `.omasiv` settings files names it under its old
name. The reply says which settings to remove first. A settings file that can't be read also refuses the change. This
keeps settings from pointing at a name that no longer exists, and keeps a new collection from inheriting an old one's
settings. Pressroom rewrites the settings in the same commit; that is left for a later decision.

**Entry files are never moved or changed.** Renaming a collection or changing its folder only changes the config.
Removing a collection keeps its files.

## Consequences

- Sites that use an inferred or Decap schema get an omasiv.yml the first time collections are saved.
- A collection with settings can't be renamed or removed until those settings are removed. The editor shows this.
- Changing a collection's folder or file name does not move existing entries; the editor says so.

## Verification

- `go test ./collections`: validation of new and changed collections; refusal of a rename or removal while a settings
  file names the old name; refusal when a settings file can't be read; allowed changes when nothing names the collection.
- `go test ./bridge -run SaveCollections`: a new collection is written to a draft and published; an unchanged save makes
  no draft; a stale save is refused; a rename with settings is refused; an inferred site gets a new omasiv.yml.
