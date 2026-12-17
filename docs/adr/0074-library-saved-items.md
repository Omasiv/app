# 0074: Saved items in the library

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0069 (readable copies, which a saved item's copy is made with), ADR 0070 (Hacker News items and their
  discussion), ADR 0071 (the library repository), ADR 0072 and 0073 (notes and the scratchpad, which share the library's
  write rules). In pressroom: `core/api/saved.go` (the operations), `core/clip/hn.go` (`ResolveHN`), `docs/adr/0022-saved-items.md`.

## Context

A saved item is a link the reader wants to come back to: its title and site, a copy of its text so it can be read offline
and survives the page going away, a note, and highlights, which are passages kept with what the reader thought of them.
Saving a link is the library's main act, so it must work when the page is slow, gone or refuses to be read.

## Decision

1. **One folder per saved item:** `saved/<id>/item.yml` (YAML, with the link, title, site, the discussion for a Hacker News
   item, the note, when it was saved, the copy's state, any copy error, and the highlights), and `saved/<id>/copy.md` when
   there is a copy. The id is `YYYYMMDD-<slug>-<4 hex>`, the slug from the title and at most 48 characters.
2. **A link's copy is its readable Markdown** (ADR 0069). A Hacker News item resolves to its article through the Hacker News
   API; an Ask HN item has no article, so it is saved with its discussion and no copy.
3. **A failed fetch never stops a save.** The link is saved with no copy and the reason in `copyError`. Refetching later
   replaces the copy, or keeps the old copy and records the failure if the page is gone.
4. **Saving a link that is already saved updates it.** The note, when given, replaces the old one; highlights are added. A
   link is matched on its address after resolution, so the same article is not saved twice.
5. **The network is used before the library is locked.** Fetching a page can take seconds, so the fetch runs first and the
   write lock (ADR 0073) covers only reading the item and committing it.
6. **Copies come in three states:** `fetched`, `pasted` (text the reader gave), and `none`. Pasting an empty copy removes it.
7. **Only http and https links are saved.** Anything else is `invalid`. An id that could name a path outside the item's folder is
   `notFound`.
8. **Deleting removes the item and its copy** in one commit.
9. **No credential is used to fetch a page.** A saved link is a public page, and the core never stores or sends a token for it.

## Consequences

- A saved item keeps its text when the page disappears, and the reason it has no text when the fetch failed.
- Highlights carry their own time and note, so the reader's thinking about a passage stays with it.
- A repeated save is an update, so the library holds one entry per article.

## Not in this slice

- **Sync.** Saved items commit locally; sync sends them (ADR 0071's sync slice).
- **Interface.** Showing saved items and reading the copy is the shell's work; UI is last.
- **Retry and backoff for a failing page.** A failed fetch is recorded once; recovery is for a later slice.

## Verification

- `go test ./library -run "Save|List|Update|Refetch|Delete"`: a save keeps the copy and a repeat save updates the same item;
  a failed page is saved with its reason and an `ftp` link is refused; the list is newest first; an edit sets the note,
  highlights and a pasted copy, and an empty copy removes it; a refetch replaces the copy, and a failed refetch keeps it with the
  reason; delete removes the item and its copy; a path id is not found.
- `go test ./clip -run ResolveHN`: a Hacker News item resolves to its article, an Ask HN item has no article, and a missing item is
  an error.
- `go test ./bridge -run SavedItems`: the same lifecycle through the bridge, with reply codes (`invalid`, `notFound`).
