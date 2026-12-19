# 0115: The Mac's settings pages are grouped forms, and the action on a settings row uses glass where macOS 26 provides it

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Related: ADR 0112, 0113, 0114. Glass use follows the Liquid Glass guidance: glass for controls that float over content,
  never on content.

## Context

The Mac's settings pages (Accounts, Sync & offline) were plain lists in the detail column. They read as a list of text
rows with no grouping, and the actions looked like links. Apple's own settings (System Settings) lay each page out as a
grouped form: a card per group, a header above it, a footer under it, and controls on the right of their labels.

## Decision

1. **The Mac's settings pages are grouped forms** (`Form` with the grouped style). Each group is a section with a header
   and, where it helps, a footer. Values sit on the right of their labels (`LabeledContent`). The sync switch is a switch
   (`.toggleStyle(.switch)`).
2. **The page keeps the app's palette.** The page background is `Palette.page`, and the rows are `Palette.sunk`.
3. **The action on a settings row is a glass button** where macOS 26 is available (`.buttonStyle(.glass)`), and a
   bordered button on older systems. Glass is on the control, not on the content behind it.
4. **The iPhone and iPad keep their lists.** This ADR covers the Mac only; their pages are unchanged.

## Consequences

- The Mac's settings read as System Settings does, with the app's colours.
- The sign-in rows and the token row remain links that push their page.
- A later pass can put the Mac's settings into a sidebar-and-page layout like System Settings. That is not part of this
  decision.

## Verification

- `swift test` in `OmasivUI`: 92 tests pass.
- Builds: the Mac (with signing on, as Xcode builds it), the iPad Air 11-inch (M4), the iPhone 18 Pro Max and the iPhone Duo.
- On device: check the Mac's Accounts and Sync & offline pages (grouped cards, headers and footers, the switch, the glass
  "Sync now" button), and that the iPhone and iPad lists are unchanged.
