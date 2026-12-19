# 0120: Removing a site deletes its clone folder too, after an explicit confirmation

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: ADR 0119, decision 2 ("the clone folder stays") and decision 3 (the confirmation text that says the folder stays).
  ADR 0119's other decisions stand: the removal is a tombstone that syncs, and re-adding wins over it.

## Context

ADR 0119 kept the clone folder when a site was removed, because the folder can hold commits and drafts that were never
published. The owner then asked for the removal to delete everything: keeping the folder left nothing that removing
the site could meaningfully remove.

## Decision

1. **Removing a site deletes its clone folder** (`shell/clones/<site id>` under the data folder) on this device, as well
   as marking the site removed in the device state (ADR 0119, decision 1).
2. **The folder is deleted before the removal is recorded.** If the folder cannot be deleted, the site stays on the list
   and the problem is shown, so a site is never marked removed while its folder is still there.
3. **The confirmation says what is lost.** It names the site, says its folder on this device is deleted with any commits
   or drafts that were not published, and says the site leaves the other devices that sync. The button is "Delete
   Everything", and it is destructive. The confirmation is an alert in the centre of the window, not a popover from the
   control that opened it.

## Consequences

- Unpublished commits and drafts in the deleted clone are lost. The confirmation says so before the user confirms.
- Adding the repository again clones it fresh (ADR 0109).
- Turning iCloud sync off on the device still keeps the removal on the device only (ADR 0110).

## Verification

- `RemoveSiteTests`: a removed site's clone folder is deleted, and the site is recorded as removed.
- Builds: the Mac, iPad and iPhone.
