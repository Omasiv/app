# 0121: A sign-in that cannot move into iCloud Keychain is a note, not a failure; the sites still sync and restore

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Amends: ADR 0110 (explicit iCloud restore). Restoring and turning sync on no longer stop when the keychain step fails.

## Context

Turning iCloud sync on, and restoring from iCloud, first moved the device's sign-ins into iCloud Keychain. On the Mac that
step failed with -50, so the whole restore failed and no sites were read, even though the sites come from iCloud's
key-value store and do not depend on the keychain. The error was a small caption under the button, which was hard to read.

## Decision

1. **The site sync never waits for the sign-in step.** `setICloudSync` records a failed keychain step as `signInNote` and
   carries on: it saves the setting, merges the sites, and publishes them.
2. **A failed sign-in step is a note.** It says the sign-ins did not move to iCloud on this device and that the user should
   sign in again here. It is information, not an error. It shows at the top of the sites list until the next sync setting
   change.
3. **Errors in onboarding are a status card**, with an icon and the message at callout size, not a caption. Problems use the
   warning icon and the red colour; information uses the info icon.
4. **Each sync step logs** under the subsystem `app.omasiv`, category `sync`, so a failure can be read from the device log.

## Considered

- **Keep the keychain step first and report it.** Rejected: it blocks the sites on a step they do not need.
- **Skip the keychain step entirely.** Rejected for now: sign-ins are meant to sync (ADR 0110). The note keeps that
  behaviour, and the cause of the -50 is still open.

## Verification

- `SignInSyncNoteTests`: with a keychain step that always fails, turning sync on still turns sites sync on and records the note.
- The cause of the -50 on the Mac is not yet known. The next step is the device and Mac logs for the `sync` category.
