# 0140: Text shared from another app becomes a quote, a note or scratchpad text

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0074, 0133, 0135, 0138; changes point 5 of 0139

## Context

The share extension took only a page's address (ADR 0139). The user wants to share a selected passage too, and to choose where it goes.
The log of the iPhone Duo simulator
shows that Safari sends only the words from its selection menu, with no address.

## Decision

1. **The user chooses in the extension**: Quote, New note, Scratchpad, or Link only. Quote and Link only need a page's address. Quote is the
   first choice when there is an address, and Scratchpad when there is none. A page with no passage is saved as before.
2. **A quote is a saved link with the passage as a highlight** (ADR 0133), and the user's words are the highlight's note. In the core, a
   highlight with the same text is not added again, and a new note takes the place of the old one only when it is not empty.
3. **A new note** has the user's words, the passage, and a link to the page at the end. Its title is the passage's first line.
4. **Scratchpad text goes after what is there**, through the same session as the editor, so text that is being written is never lost.
5. **Safari's own Share button works too.** A small script in the extension reads the page's address, title and selection. It sends nothing.
6. **The inbox stays the only way in.** Notes and scratchpad text do not wait for a network. Links and quotes do.

## Consequences

- From Safari's selection menu there is no quote, because there is no address. Safari's own Share button, with the text still selected, gives
  one.
- The extension shows in other apps that share plain text.
- A quit between saving a note or scratchpad text and emptying the inbox can save it twice. It never loses it.
- A file that the first version of the extension wrote is read as a link.

## Verification

`go test ./library` (a quote is kept once), `ShareInboxTests` and `SharedContentReadTests` (OmasivInbox), `SharedItemTests` (OmasivUI). What each app sends is checked by
the user on the devices.
