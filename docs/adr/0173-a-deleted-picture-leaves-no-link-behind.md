# 0173: A deleted picture leaves no link behind, and placeholders are told apart by a tag

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: 0171 point 3 (only Markdown pictures were taken out), 0170 point 4 (placeholders were numbered)
- Related: 0166, 0170, 0171

## Context

ADR 0171 took a deleted picture's Markdown pictures out of the notes, but a plain link to it or an HTML `<img>` stayed
and pointed at nothing. ADR 0170's placeholders were numbered from 1 each time a note opened, so one left in a note
could be taken for a new one.

## Decision

1. **Deleting a used picture also takes out plain links and HTML pictures.** `[words](pictures/<name>)` keeps its words
   and loses the link; `<img ... src="pictures/<name>" ...>` goes whole. The line rules of 0171 stay: a line left blank
   goes, and every other byte is kept.
2. **A placeholder carries a random tag**, `![Adding picture 3f9a2c…]()`, so it matches only the picture it waits for.

## Consequences

- No link in a note points at a deleted picture, unless written in a form not listed here (a reference definition).
- Revisit trigger: notes that link to pictures in other ways.

## Alternatives considered

- **Leave plain links**: the note would keep a link to nothing (0171's consequence, which the user asked to fix).

## Verification

`TestUnlinkingAPictureChangesOnlyItsLines` (core/library) and `NotePicturePlaceholderTests` (OmasivUI).
