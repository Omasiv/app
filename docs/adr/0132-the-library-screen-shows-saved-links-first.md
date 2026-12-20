# 0132: The Library screen starts with saved links, and shows a copy as native text

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Amends: decision 2 of [0074](0074-library-saved-items.md) (an Ask HN item has no copy)
- Related: 0071, 0074, 0078, 0105, 0130, 0131

## Context

The core keeps saved links, notes, a scratchpad and maps. The app had a settings page for the Library and no screen for what is
in it. A saved copy is Markdown taken from a page someone else wrote.

## Decision

1. **The Library is built in parts**: saved links, then highlighting in a copy, then notes and the scratchpad, then maps. Saving
   from other apps is a separate app extension.
2. **It is a place of its own**: a tab on the iPhone and the Duo, and a sidebar item on the Mac and the iPad. The list and the open
   item are side by side where the registry says so and there are 640 points, and one column elsewhere (ADR 0105).
3. **The user chooses where the Library is kept before anything is saved.** Pressroom starts one by itself. Here that copy would
   have to be removed before a repository the user already has could be used (ADR 0131).
4. **A copy is shown as native text**, read by the system's Markdown parser. It follows the text size and colours. Only web and
   mail links can be opened, and a picture is a link, so opening a copy contacts nobody.
5. **Changes are made on the device and wait for a sync** (ADR 0003). The screen counts them and has the sync button. The core
   already makes a save wait for a sync that is running.
6. **A Hacker News post with no article is copied as its own text**, without its comments. Fetching again follows the same rules
   as saving. When Hacker News does not answer, there is no copy: its page is never read as if it were the article.

## Consequences

- No new dependency, and nothing in a saved page can run.
- Tables are lines of text, and raw HTML in a copy shows as it is written.
- Every read of the list reads each item's file. Revisit if a large library is slow.

## Alternatives considered

- **A web view for the copy**, as Pressroom has: closer to the page, but it needs its own styles and protection from the page's
  content.

## Verification

`LibraryTests` (OmasivUI), `SavedItemTests` (OmasivKit, the real core with no network) and
`TestAPrivateLibraryIsReadOffline` (core/library): a downloaded private library is read with no sign-in and no requests.
