# 0222: A post's history, rename and duplicate are in its ⋯ menu, and a restore keeps its cross-post links

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose the ⋯ menu and sheets for all three)
- Supersedes: none
- Related: 0037, 0039, 0040, 0044, 0046, 0186, 0215, 0221

## Context

The core lists, opens and restores earlier versions of an entry, moves it and copies it, and Pressroom had screens for
all of these. The Swift shell had none. Two things in the core did not fit a screen: a move did not say where the entry
went, and a restore wrote the old bytes, without the links to posts made since. The next publish would have posted the
entry again.

## Decision

1. **History, Rename or Move, and Duplicate are items in the post's ⋯ menu**, each with one sheet, on every device.
2. **History lists the published versions, as of the last sync**; it does not fetch. A version opens in the same sheet, as
   the post was or as the lines and fields changed since. Restore puts it in the draft, and asks first when that
   replaces unpublished changes.
3. **A restore keeps the entry's links to its cross-posts and its skips as they are now** (`content.withLinksOf`). Every
   other line is the old version's. This changes point 3 of ADR 0037.
4. **A move into the entry's own collection is a rename** (`content.MoveTo`): the file keeps its folder, a leading date
   and its extension, and a page bundle keeps its index file. Into another collection it is named by that collection's
   pattern (ADR 0040). The reply's `path` says where the entry went.
5. **Rename needs a post with no draft**, as the core does; the item is disabled otherwise. Discarding a rename opens the
   post at its old place.

## Consequences

- Links to the old address are not rewritten and there is no redirect; the sheet says so.
- A renamed post's history starts at the rename, since history follows a path.
- A restore of a post in JSON front matter is refused when its links differ, since that format is not edited.

## Alternatives considered

- **A History tab in the post's sidebar**: quicker on the Mac and the iPad, but the phone's switch has five already.
- **Actions in the post lists too**: more to build; can come later.
- **Restore the old bytes and warn about the links**: leaves the person to repair the front matter by hand.

## Verification

`core/content/moveto_test.go` (renames), `core/content/ops_test.go` (a restore keeps the links), `core/bridge/write_test.go`
(the new path) and `PostHistoryTests`.
