# 0249: A list of words offers what the collection already uses

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (asked for it from the parity list)
- Supersedes: nothing; adds to 0179
- Related: 0179, 0228, 0232, Pressroom 0021

## Context

Tags were typed from memory, so "git" could become a second tag beside "Git". Pressroom offers the values a collection
uses, and gives a typed one the spelling that is there. The core has listed a field's values since ADR 0232.

## Decision

1. **A list of words has "Used in this collection" under its Add field**: the words its posts have, the most used first,
   each with its number of posts. Typing narrows them, and a tap adds one. A word the post has is not offered.
2. **A typed word takes the spelling that is there.** One that is there exactly as typed is kept; otherwise the most used
   one that differs only in capitals is taken. Changing the capitals everywhere is a rename (ADR 0232).
3. **It is read when the field's page opens**, not with the post: the core opens every post of the collection for it.
4. **Any word can still be typed**, also when the list could not be read, which the page says.
5. **Only a collection's own lists of words.** A single file has no collection, and the core does not read the values
   of a list inside an object.

The core is unchanged. The list is one more source of `PostChoices`, shown with `PickerRow`.

## Consequences

- Tags stay alike without a visit to the Tags sheet.
- Short text fields, such as a category, are not offered values yet, though Pressroom does so.
- Revisit when a collection is so large that the page's list is slow to come.

## Alternatives considered

- **A sheet to choose from, as for posts**: a new tag would need another way in.
- **Reading the words with the post**: every opened post would pay for it.

## Verification

`PostChoicesTests`: where words come from, their order, what is offered while typing, and the spelling taken. How it looks
on each device is the user's check.
