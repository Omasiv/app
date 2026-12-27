# 0258: Several posts of the Reader are saved to the Library together

- Status: accepted
- Date: 2026-12-27
- Deciders: the user (asked for it from the parity list)
- Supersedes: nothing; adds to 0250
- Related: 0132, 0139, 0216, 0250

## Context

Several posts can be picked in the Reader to mark them (ADR 0250). Saving them to the Library was one at a time. Each save reads a
page, so several take a while, and the app can be closed meanwhile.

## Decision

1. **"Save to Library" is in the capsule of the picked posts**, when the Library is set up. It is off when the Library has them all.
2. **The pages go through the inbox that other apps' links use** (ADR 0139), and are saved one after another. What can't be saved
   now, without a network or because of an error, waits in the Library's list and is tried again. Closing the app loses nothing.
3. **Each page is saved once**: posts without a page, and pages the Library has, are left out.
4. **A bubble says that it runs and how it ended.** Read marks do not change.

## Consequences

- Lists of people the user follows have no selection, so nothing is saved from them together.
- A build without the shared folder has no such button.

## Alternatives considered

- **Saving them directly**: what is left when the app closes would be lost without a word.
- **Several pages at once**: each save is a commit under one lock, and hosts would get many requests together.

## Verification

`LibraryTests` (`SharedItemTests`): their order, what is left out, and waiting for a network. How it looks is the user's check.
