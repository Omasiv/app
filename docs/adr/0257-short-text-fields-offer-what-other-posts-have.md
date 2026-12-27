# 0257: A short text field offers what other posts have in it

- Status: accepted
- Date: 2026-12-27
- Deciders: the user (asked for it from the parity list)
- Supersedes: nothing; adds to 0249
- Related: 0179, 0228, 0232, 0249

## Context

A list of words offers what its collection uses (ADR 0249). A short text field, such as a category or an author, did not, and
Pressroom's does.

## Decision

1. **A menu at the end of the field** has the values that two or more posts have, the most used first. One that a single post
   has is a title, not a shared value. Values that differ only in capitals are one, in the most used spelling.
2. **What is typed narrows it.** Once the text is one of the values, the others are offered. A choice replaces the text.
3. **It is read when the field is first typed in**, not with the post, as the core opens every post for it.
4. **The menu keeps its room while it is empty**, so the form does not move. When the values can't be read, it says why.
5. **Only the collection's own `string` fields**, as in 0249. Any text can still be typed, and it is not respelled.

The core is unchanged.

## Consequences

- A category stays alike over a collection.
- The menu is not there before the field has been typed in once.

## Alternatives considered

- **Rows under the field**: they would push the other fields down each time.
- **The system's text suggestions**: not on every device the app runs on.
- **Reading the values with the fields**: every opened post would pay for it.

## Verification

`PostChoicesTests`: which fields have them, what is offered while typing, and spellings. How it looks is the user's check.
