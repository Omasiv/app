# 0136: One Markdown editor of our own, for every device

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0133, 0134, 0135

## Context

Notes need formatting commands on the Mac and the iPad as well as over a phone's keyboard, and a site's posts will need the same
editor. The user asked for a reusable component, or a widely used Swift package.

## Decision

1. **`OmasivEditor` is a package of its own** with no dependencies. It takes a text, a theme and the screen's own buttons, and knows
   nothing about notes or where they are kept.
2. **The text view is the system's.** Typing, selection, spelling and undo are the system's work. The package adds the styling of
   ADR 0135 and the commands.
3. **One set of commands**: headings, bold, italic, strikethrough, code, link, bulleted, numbered and task lists, quote and code
   block. Each takes itself off where it is on, and is one step to undo. A command is a plain function from a text and a selection
   to one edit, so it is tested without a screen.
4. **The bar is above the text on the Mac and the iPad**, and above the keyboard on the iPhone and the Duo. Command-B, I and K work
   while the cursor is in the text.
5. **Return goes on with a list or a quote**, and ends it on an empty item.

## Consequences

- On the Mac, a TextKit 2 text view does not report the changes that undo and redo make (macOS 27.3, found by a test). The editor
  listens to the undo manager and reports them, or the text that was undone would be saved.

## Alternatives considered

Their code, licences and activity were compared on 2026-12-20. None of them was run.

- **swift-markdown-engine** (Apache-2.0, the most used): for the Mac only, so a phone would need a second editor.
- **markdownkit** (Apache-2.0) and **swift-markdown-view** (MIT): for both, but with almost no users. The first is large and by one
  person, and the second brings a design system.
- **STTextView** (GPL or paid): a general text view with no Markdown commands.
- **CodeMirror in a web view**, as Pressroom has: widely used and complete, but selection, the keyboard and text sizes are the
  web's and not the system's.

## Not in this slice

Tables, a "/" menu, a bar over selected text, and indenting a list with Tab.

## Verification

`swift test` in `apple/Packages/OmasivEditor`: the commands, the syntax, and typing and undo in the Mac's real text view.
