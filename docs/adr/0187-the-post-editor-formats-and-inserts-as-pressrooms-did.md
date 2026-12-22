# 0187: The post editor formats and inserts as Pressroom's did

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (chose the slash menu, the selection bar and the right-click menu; Format and Add were tried in the window bar and taken out)
- Supersedes: none (amends ADR 0136's top bar for the Mac and iPad post page)
- Related: 0136, 0179, 0185, 0186; Pressroom `ui/editor/src/editor/` (`slash.ts`, `SelectionBar.tsx`, `EditorPill.tsx`, `ContextMenu.tsx`, `actions.ts`)

## Context

The post editor showed a fixed row of format buttons over the text (ADR 0136). Pressroom's editor formatted and inserted
in four places: a `/` menu at the start of a line, a small bar over selected text, a Format and Add pill, and the
right-click menu with a "Turn into" submenu. The post page now follows Craft's layout (ADR 0185) with a bar of Publish,
⋯, Aa and Fields (ADR 0186), and the row over the text sat between the title and the text.

## Decision

On the Mac and the iPad the post editor has no row over the text. Instead:

1. **Slash menu.** A `/` at the start of a line, outside code, opens a list of blocks under the cursor, filtered as the
   user types by name and keywords (Pressroom's list): Heading 1 to 3, Bulleted, Numbered and To-do list, Quote, Code
   block, Divider, Link and Table. Up and Down move, Return or Tab inserts, Escape closes; a click inserts. The inserted
   text replaces the `/query`, with the cursor where Pressroom's put it.
2. **Selection bar.** Selected text gets a small glass bar just above it (below it near the top): Bold, Italic,
   Strikethrough, Code, Link, then Heading, Quote and Bulleted list, lit for what the selection already has.
3. **Right-click menu.** Format items and a "Turn into" submenu of the block types come before the system's items.

The phone keeps its bar over the keyboard (ADR 0136). Media and Reference, which Pressroom offered when the host could
take them, are left out until the post page takes pictures and saved items.

## Consequences

- The text starts under the title, as Craft's does; formatting is where the hand already is.
- The editor package gains a way to run the slash inserts and to say where the selection and the slash query are on
  screen; the host draws nothing of it.
- The notes editor keeps its top row; it can move to this later.
- Revisit when the post page takes pictures (Media) or saved items (Reference), or if the floating bar gets in the way of
  selecting text.

## Alternatives considered

- **Format and Add menus in the window bar:** built and tried the same day. They repeated what the `/` menu and the
  selection bar already offer, and two more icons beside Aa crowded the bar; taken out.
- **Floating Format and Add pill over the text, as Pressroom:** a second bar beside the window's; the user chose the
  window bar.
- **Keep the row over the text:** it sits between the title and the text, which Craft's layout avoids.

## Verification

`SlashCommandTests` (OmasivEditor): the query at a line's start and never in code, the matching, and each insert's text
and cursor. The user checks the menus and the bar.
