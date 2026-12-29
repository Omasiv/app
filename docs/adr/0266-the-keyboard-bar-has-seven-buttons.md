# 0266: The bar above the keyboard is a glass pill of seven buttons, with menus for the rest

- Status: accepted
- Date: 2026-12-29
- Deciders: Siddharth Mittal
- Supersedes: none. Changes what the phone's bar of 0136 (point 4) and 0215 (point 6) shows
- Related: 0136, 0187, 0215, 0265

## Context

A post's bar above the keyboard had twelve buttons: seven for formatting, ⋯, a picture, a file, a saved item, and Hide the Keyboard. On
an iPhone 375 points wide each had about 30 points, and Apple asks for 44. Only the symbol could be pressed, not the space round it.

It was a strip over the whole width with a line on top, over a keyboard that has round corners since iOS 26. Pressroom's was a pill.

## Decision

On the iPhone and the Duo the bar has, in this order:

1. **+** with what the page can insert: a picture, a file and a saved item in a post. Where there is one thing to insert, as in a note, its
   own button is there and not a menu (as in ADR 0265).
2. **Text style** (Aa): Heading 1 to 3, Quote, Code block, Strikethrough and Code. It is lit while one of them is on, and says H1, H2 or
   H3 in a heading. The headings in it have H1, H2 and H3 as their symbols, which we draw, since the system has none.
   The `/` menu, the selection's bar and the right-click menu have the same. It takes the place of the heading menu and ⋯.
3. **Bold, Italic and Link**, one tap each.
4. **Lists**: Bulleted, Numbered and Task. It shows the kind of list the cursor is in.
5. **Hide the Keyboard.**

A button can be pressed over its whole share of the bar.

**The bar is one glass capsule over the text**, 44 points high, 12 from the sides and 8 above the keyboard, on the glass the selection's bar
has. The text scrolls on behind it, and keeps 60 points clear at its foot, so the line being written is never behind the pill. Focus
mode centres the line in what is left. The Mac and the iPad do not change.

## Consequences

- Each button of a post has about 49 points on that iPhone.
- The text has 16 points less above the keyboard.
- A quote, a bulleted list and a task list take two taps, not one.
- A new command must go in one of the two menus or the bar; a test checks that each can be reached.
- Revisit trigger: undo and redo are wanted in the bar (ADR 0215), or a list is missed as one tap.

## Alternatives considered

- **A bar that scrolls**: all is one tap away, but what a post inserts starts off the screen.
- **Other buttons while text is selected**: the fewest buttons, but they move while the user writes, and Bold can't be turned on before
  typing.

- **A pill lower than 44 points, or Hide the Keyboard in a circle of its own**: both make the buttons too small to press well.

## Verification

`MarkdownCommandTests` (each command is in the bar once, and what the two menus show), and the iOS and Mac builds. The user checks the bar
in a post, a note and the scratchpad on the phone: the last line of a long text, and focus mode.
