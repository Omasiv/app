# 0024: Entries in drafts: draft rows, edits and deletes over the site's drafts

- Status: accepted (pressroom's rules ported; tests cover them against an in-memory store and a real site)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0008 (drafts and the site's sync, from pressroom), ADR 0023 (the content reads this builds on),
  ADR 0007 (the site's drafts, `core/site`), pressroom's `content_save.go` and `entry_ops.go`

## Context

The editor shows the publish branch with each entry's draft applied, opens an entry from its draft, saves edits
into the draft, and deletes entries by drafting their removal. The drafts live in `core/site` as branches with
trailers (ADR 0007). Before this slice `core/site` could save and list drafts but could not show their files, and
`core/content` could read only the publish branch.

## Decision

1. **`core/site` gives read-only views.** `Draft(name)` returns a `View`: the draft's tip, the publish commit it
   started from, the touched paths, the save time, and its files (`repo.FS` at the tip). `Drafts()` lists them.
   `Published()` returns the publish branch as of the last sync, and `Revision(rev)` any revision the clone holds.
   These are reads: nothing is written and no network is used.
2. **A snapshot is what one operation reads.** `content.Snapshot` holds the publish files, their revision and the
   drafts. Listing, opening, saving and deleting all take one, so the conflict checks compare with the state the
   entry was listed from. `content.Current(site)` builds it.
3. **Rows and opens show the draft.** An entry with a draft shows the draft's version and `HasDraft`, with
   `EditedAt`. A draft that creates a file adds a `DraftOnly` row. A draft that deletes an entry shows it as on the
   publish branch with `Pending: "delete"`, read-only. Opening reports `Source` ("main" or "draft") and `Base`, the
   revision to pass back with an edit.
4. **Saves go to the entry's draft, and conflicts are refused.** An entry with a draft must be edited from the
   draft's tip (`ConflictStale` otherwise). An entry without one starts a draft named `<collection>/<slug>`, made
   unique against existing drafts, and must be unchanged on the publish branch since it was opened (`ConflictPath`
   otherwise). An edit that changes no bytes writes nothing. JSON frontmatter and MDX files are refused.
5. **Field edits follow pressroom.** Date fields are written unquoted, whole numbers as integers, schema fields in
   schema order, unknown fields after them sorted. Unchanged values are left alone, so a save touches only what the
   editor changed.
6. **Deletes are drafts too.** Deleting an entry records a draft that removes its file, or a bundle's whole folder.
   An entry that a draft already changes is refused (`ConflictHasDraft`): publish or discard that draft first.
7. **Writes go through `Store`.** `*site.Site` satisfies `content.Store` (checked at compile time). A test store
   records the calls. A real-site test covers an edit, a read back through a new snapshot, a stale save, a refused
   delete, and a delete that leaves a pending row.

## Consequences

- Between reading a snapshot and saving, another edit can land. The save then fails with the draft's own
  fast-forward rule from `core/site`, or the same check of the base. A single device is the common case; two
  devices editing one entry get a conflict, not a silent overwrite.
- A blob-free clone lists entries with their slugs as titles until the files are fetched. Opening an entry needs its
  file fetched first, which is the shell's job, as with the publish branch.
- Moves, new entries and the entry's history are still to come. A draft that renames an entry is not shown as a move
  yet, so it appears as a delete plus a draft-only row.

## Verification

- `go test ./site -run "TestDraftView|TestDrafts|TestPublished"`: the draft view (tip, base, touched, save time,
  files), the draft list, the publish view and the revision view on a real origin.
- `go test ./content`: listing rows for drafts, draft-only entries and pending deletes; opening from a draft and
  from a pending delete; saves into a new draft and into an existing one; stale and path conflicts; refused JSON and
  MDX; no-op saves; deleting an entry and a bundle; refusing an entry that has a draft; and the end-to-end test on a
  real site.
