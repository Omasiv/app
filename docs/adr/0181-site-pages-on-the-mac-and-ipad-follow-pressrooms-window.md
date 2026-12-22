# 0181: Site pages on the Mac and the iPad follow Pressroom's window

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: 0178 (the list | post split on the Mac and the iPad only)
- Related: 0107, 0108, 0178, 0179, 0182; Pressroom `ui/app/src/shell/useSidebarLayout.ts`, `content/EntryList.tsx`,
  `content/EntryScreen.tsx`

## Context

ADR 0178 showed a collection on the Mac and the iPad as a list beside the open post, inside the split view's detail
column. With the sidebar that made three columns (sidebar | list | post) and the fields inspector a fourth, so the post's
text had about half the window. Pressroom's desktop app, which the user asked the site pages to match, does it another
way: a collection's list fills the page, opening an entry replaces the list with the editor, and while the editor is
open the sidebar folds away (its `useSidebarLayout` folds it for the entry editor; ⌘\ opens it for that visit only).

## Decision

On the Mac, and on the iPad in its sidebar layout (ADR 0107, 0108):

1. **A collection's list fills the detail column.** There is no post pane beside it.
2. **Opening a post pushes it over the list**, full width, with a back button to the list.
3. **While a post is open the sidebar is hidden.** The split view's own sidebar button shows it again for that visit;
   going back to the list puts it back as it was.
4. The fields stay in the inspector at the window's right edge (ADR 0179, 0180).

The phone and the open Duo are unchanged.

## Consequences

- The text gets the whole window less the inspector, as in Pressroom.
- `EntriesView` no longer has a split shape; the Library keeps its own (ADR 0107).
- Revisit trigger: the Mac grows Pressroom's right rail of panels (preview, links, checklist), which would sit where the
  inspector is.

## Alternatives considered

- **Keep the split and hide the sidebar while a post is open**: still squeezes the post beside a list the writer is not
  using.

## Verification

`EntriesLayoutTests` (OmasivUI): the Mac and iPad push a post and hide the sidebar while it is open. The user checks the
window.
