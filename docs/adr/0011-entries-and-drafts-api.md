# 0011: Entries and drafts in the API

- Status: accepted (2026-11-16)

## Decision

**Entries are named by path.** `EntryRef{Collection, Path}`, e.g. `content/posts/2026-01-05-hello.md`. The slug is derived from the path, never used as a key, because two files can share one (Jekyll dates).

**What counts as an entry:** `.md`, `.markdown` and `.mdx` files directly in a collection's folder, plus `<dir>/index.md` or `<dir>/_index.md` one level down (page bundles). Hidden files and `_`-prefixed names are skipped, except `_index.md`. A listing reads at most 5,000 entries and says `Truncated`.

**Paths from the interface are untrusted.** `checkEntryPath` refuses anything not already clean (`..`, `.`, `//`, a leading `/`, backslashes, NUL and control characters), anything outside the collection's folder, and anything that is not an entry file by the rule above. A refusal is `ErrNotFound`, before anything is read or sent.

**Reading needs no network.** `ListEntries`, `GetEntry` and `ListDrafts` read the clone at the last synced revisions (ADR 0008): the publish branch, plus every fetched draft branch. `GetEntry` opens an entry from the newest draft that touches it, else from the publish branch, and returns the revision it read as `Base`. Listings include new entries that exist only in a draft.

**Drafts are per entry: `<collection>/<slug>`**, on `<prefix>/drafts/<collection>/<slug>` (ADR 0002). Entries sharing a slug get `-2`, `-3`… in sorted path order, and a name another draft already uses is skipped the same way.

**Saving patches, never rewrites.** `SaveDraft` takes the fields to set, the keys to delete and an optional body, and edits the file with `core/frontmatter` (ADR 0006), so other keys, comments, order and line endings stay byte-identical. Unknown keys are kept. A string for a `date` or `datetime` field is written unquoted, so it stays a date. A save that changes no byte makes no commit and no network call (`Changed: false`).

**Conflicts are refused, not merged.** The save names the revision the entry was opened at. If the entry has a draft whose tip is not that revision, or it was opened from the publish branch and the file there has changed since, the save is `ErrConflict` and nothing is written; the interface reloads. gitsync's own fetch-and-compare before push (ADR 0005) catches a draft moved by another device since the last sync, also as `ErrConflict`.

**Read-only:** JSON frontmatter (ADR 0006) and `.mdx` files are shown but refused on save with `ErrReadOnly`.

**New entries** get their path from the collection's `filename` pattern (`{slug}`, `{year}`, `{month}`, `{day}`, default `{slug}.md`), in the collection's format (YAML unless TOML). The same path on the publish branch or in a draft is `ErrExists`. [ADR 0066](0066-pattern-driven-entry-filenames.md) extends this with time and field tokens and makes the new-entry slug input conditional on the pattern.

**Commit author** is the site's account: a GitHub sign-in commits as its login with GitHub's noreply address `<id>+<login>@users.noreply.github.com`; a token account as its user name (or label) at its host; a site with no account as a fixed placeholder.

## Consequences

- The interface keeps `Base` from `GetEntry` and sends it back; that is the whole concurrency protocol.
- A two-device edit of the same entry is never silently lost, at the cost of a reload on the second device.
- Deep folder trees inside a collection are not entries until a collection's config says otherwise.
