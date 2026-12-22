# 0188: Focus mode centres the line and dims the rest, as Pressroom's did

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("focus mode like Pressroom: centred caret, dimmed surroundings and paragraphs")
- Supersedes: none (ADR 0186 left focus mode for later)
- Related: 0185, 0186, 0187; Pressroom `ui/editor/src/editor/focus.ts`, `EntryScreen.tsx` (`focus`, `focus-exit`), `.pr-focus` and `.cm-dim` styles, `FocusPill.tsx`

## Context

Pressroom's post editor had a focus mode: ⇧⌘F turned it on and Escape left it; the cursor's line stayed in the middle
of the text (typewriter scrolling, with half a screen of room under the last line); every line outside the cursor's
paragraph, the run of non-blank lines around it, was dimmed to 32 %; the panels around the text went, a scrim dimmed the
page and a "Focus mode · Exit" pill showed at the top.

## Decision

The Mac and iPad post page has the same focus mode:

1. **In and out.** "Focus Mode" in the ⋯ menu and ⇧⌘F turn it on; the pill's Exit, ⇧⌘F and Escape (when no `/` menu
   is open) leave it.
2. **The line in the middle.** After every move of the cursor and every edit, the text scrolls so the cursor's line is
   at its middle; while focusing there is a third of a screen of room above the first line and below the last (half
   was too much above the title).
3. **The other paragraphs dimmed.** The colours of the text's styling outside the cursor's paragraph are faded to
   32 %, and styled afresh when the paragraph changes. Only display attributes change: never the words, and not a step
   to undo.
4. **The surroundings go or dim.** The sidebar folds away, the bar's buttons and the fields inspector hide, the title
   is dimmed, and a glass pill at the top says "Focus mode" with Exit. Leaving puts the sidebar back.

The phone keeps no focus mode for now.

## Consequences

- Dimmed paragraphs keep their Markdown colours, faded.
- The editor package gains `isFocusing` and `onEscape` on its controller; the host decides what else hides.
- Revisit if centring fights the user's own scrolling (Pressroom re-centred only on cursor moves and edits, as here).

## Alternatives considered

- **TextKit 2 rendering attributes:** tried first; the text view did not redraw them when the paragraph changed, and
  asking the layout to validate them again cleared them.
- **An editor library like CodeMirror (CodeEditTextView, Runestone, STTextView):** none covers both the Mac and the
  iPad, STTextView is GPL (ADR 0158), and the dimming needs none of them.
- **A full-window scrim over the sidebar:** folding the sidebar away gives the text the room and the quiet.

## Verification

`FocusParagraphTests` (OmasivEditor): the paragraph is the run of non-blank lines, or the blank line itself. The user
checks the centring, the dimming and the way in and out.
