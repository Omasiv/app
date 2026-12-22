# 0184: A new post starts as a blank page and is made on its first save

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0179, 0182; Pressroom `ui/app/src/content/NewEntry.tsx`, `content/EntryList.tsx` (New entry)

## Context

Pressroom's entry list has a primary New Entry button. It opens a blank editor: the title on the page, the text under
it, the fields beside it. The file name comes from the title (a slug), and the entry is made in a draft when it is first
saved. Our core had `NewEntry`, but its reply did not say which file it made, and the editor needs that path for every
save after the first.

## Decision

1. **On the Mac and the iPad a collection's header has New Post** (⌘N), which opens the post editor on a blank post of
   that collection. The phone and the Duo get it later.
2. **Nothing is written until the post has a title.** The first save makes the entry with `NewEntry`, its slug made from
   the title as Pressroom's `slugOf` does (accents dropped, other runs of characters become `-`). Every later save is a
   `SaveEntry` on the path it made, as an opened post's are (ADR 0179).
3. **`Saved.Path` is the file a write made**: the new entry of `NewEntry`, the copy of `DuplicateEntry`, empty for other
   writes.
4. A collection with no title field is made on its first change, and the core names its file; a pattern that needs a
   slug then refuses, and the status line says so.

## Consequences

- Leaving a blank new post writes nothing.
- The slug is not shown or edited yet; renaming comes with the editor's ⋯ menu in the publishing round.
- A collection whose file names do not use `{slug}` (a timestamp) still waits for a title, which Pressroom did not;
  the shell does not read the file name pattern yet.
- Revisit trigger: a collection whose pattern needs fields besides the slug and date, or one named by time alone.

## Verification

`TestNewDuplicateAndDeleteEditTheDraft` (core/bridge) checks the paths; `PostDraftTests` (OmasivUI) checks that the
first save makes the post and the next ones save it.
