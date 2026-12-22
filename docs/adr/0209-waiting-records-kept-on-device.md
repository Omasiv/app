# 0209: Waiting Standard.site records are kept on the device across restarts

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0207

## Context

ADR 0207 notes each post whose Standard.site record could not be written at publish time (the PDS was down, or Bluesky was signed out), so the post's card says so and offers to write it again. The note lived only in memory: after a restart the card showed nothing, and the record stayed missing without anyone knowing.

The shell's `device-state.json` syncs through iCloud, but a waiting record belongs to the device that published it.

## Decision

We will keep the waiting records, keyed by site and path, in `records-waiting.json` in the shell folder of the data directory, apart from `device-state.json`. The file is read at launch, written whenever the set changes, and removed when it is empty. It holds paths and reasons only, never tokens.

## Consequences

- A card still says its record is waiting after the app restarts, until the record is written or left out.
- Other devices don't see the note; they can still write the record from the post's card.
- An entry for a removed site lingers in the file, unseen. That is harmless.
- Revisit trigger: if records need to wait across devices, move the note to the core.

## Alternatives considered

- **device-state.json**: iCloud would show the note on devices that didn't publish.
- **The site's repository**: this is device state, not site content.

## Verification

The iOS and Mac builds, and the OmasivUI tests.
