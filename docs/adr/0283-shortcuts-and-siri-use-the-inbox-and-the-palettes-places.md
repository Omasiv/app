# 0283: Shortcuts and Siri add through the inbox, and open what the palette opens

- Status: accepted
- Date: 2027-01-01
- Deciders: the user
- Supersedes: none
- Related: 0139, 0140, 0236, 0237, 0258, 0259, 0261, 0284

## Context

On the iPhone and the iPad a thought reached the Scratchpad only from inside the app or by sharing something (ADR 0261 named this as its reason
to be looked at again). The inbox that the share extension and the Mac's capture window use already keeps what can't be saved yet, and the command
palette already opens a note, a link, a map, a site and a post.

The app runs on iOS 17 and macOS 14. App Intents are there on both.

## Decision

1. **Five actions**: Add to Scratchpad, New Note, Save Link, New Post and Open. The first three work without opening the app.
2. **What is added goes through the inbox**, so nothing is lost without a Library, without a network or when a page is slow. The action waits up to 20
   seconds and then says whether it was saved or waits.
3. **New Post and Open open the app**, and go where the palette would. Unsaved edits are asked about first, as for any other move.
4. **New Post takes one choice**, a collection with its site's name, and not a site and then a collection.
5. **Nothing is published by an action.** A phrase that Siri hears wrong must not put a post live.
6. **The actions are in the app's target and only call the model**, so that what they do is tested in `OmasivUI`.

## Consequences

- The iPhone's Action button, Siri, Spotlight and the Shortcuts app can all capture.
- A page for New Post on the iPhone opens its collection first, as a pinned collection does.
- A Control Center button and widgets need an extension of their own, and are not in this.
- Revisit trigger: widgets, or a wish to publish from an automation.

## Alternatives considered

- **Saving straight to the Library**: an action has about 30 seconds, and a page or a sync can take longer.
- **Apple's schemas for notes and documents**: they start at iOS 18.

## Verification

`ShortcutTests` (OmasivUI). Siri, the Shortcuts app and the Action button are checked by the user on a signed build.
