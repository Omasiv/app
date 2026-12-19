# 0110: iCloud sync is a per-device choice, and onboarding restores from iCloud explicitly

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Narrows ADR 0099 (device state synced through iCloud): sync now happens only on devices where it is turned on.

## Context

The app merged the site list and the accounts list with iCloud on every launch, with no choice. A new device
therefore began with an empty list, and the first iCloud pull could finish after onboarding had already
started. A user who had the app on one device and installed it on another went through adding sites again, which
created duplicates (ADR 0109 fixes the ids; this ADR fixes the decision).

## Decision

1. **Sync is a device-level setting**, stored in `shell/device-settings.json` in the data folder. It is local and is
   never synced. Its value is `iCloudSync: Bool?`.
2. **When sync is off, the app never reads or writes the iCloud key-value store.** The site list and the accounts
   list stay on the device. The cloud observer does nothing while sync is off.
3. **Existing devices keep syncing.** When the setting is unset and a device-state file already exists, the first
   launch of this build sets it to on. A new device starts with the setting unset, which means off.
4. **Onboarding offers an explicit "Restore from iCloud" action.** It turns sync on for the device, merges what
   iCloud holds, and shows the list if iCloud had sites. If iCloud has none, it says so and stays on onboarding.
   The sign-in and add-site actions do not turn sync on.
5. **The sites screen's account menu has a "Sync with iCloud" switch**, so the setting can be changed after
   onboarding. Turning it off keeps what the device has and stops further changes from moving; it does not delete
   what iCloud already holds.

## Scope

- The gate covers the key-value store (sites and the list of accounts) and the sign-in tokens, which are
  synchronizable keychain items (ADR 0099, `SynchronizableSecrets`). One setting covers both (amendment below).

## Amendment (2026-12-19): sign-ins follow the same setting

The first version of this ADR left the tokens out, because iCloud Keychain carries them whatever the app says.
A site without its token fails with a sign-in error on another device, so the two are one choice: sites and
sign-ins sync together. The switch and the restore caption name both.

What a device can and cannot do with the Keychain:

- **Turning sync on** converts this device's local tokens to synchronizable items. A token that iCloud already
  holds is not duplicated.
- **While sync is off**, a sign-in saves its token as a local item. If iCloud already holds a copy of that
  token, the save updates the shared copy and does not create a local one.
- **Turning sync off** stops this device from creating synchronizable tokens. It does **not** delete tokens that
  are already shared. A synchronizable item belongs to the Apple ID, not to one device, so deleting it here would
  also remove it from the other devices that still sync. Removing a host's sign-in on any device still removes its
  shared copy, as before.

This is a real limit of the setting. The switch is labelled "Sync sites and sign-ins with iCloud". The note that
turning it off keeps sign-ins already shared with other devices is not yet shown in the UI; it is a follow-up.
Other devices that still sync keep their tokens.

## Consequences

- A new device no longer depends on iCloud timing. The user chooses between restoring and setting up here.
- A device with sync off can hold sites that iCloud does not, and the reverse. Turning sync on merges the two by
  the rules of ADR 0099 and 0109.
- Clone folders stay per device in every case, as before.

## Alternatives considered

- **Keep syncing on every device and only wait on onboarding**: rejected. Sync would still happen without the user
  choosing it.
- **Ask on first launch with a sheet**: rejected for now. The welcome screen already has the decision, and a sheet
  would add a second screen before the first one.
- **Gate the keychain too in this change**: deferred, as above.

## Verification

- Amendment checks: `ICloudSyncGateTests` (`OmasivUI`) asserts that the sign-in flag follows the setting: a new
  device keeps sign-ins local, restoring syncs them, turning sync off stops new sign-ins syncing, and an existing
  device syncs them.
- Keychain conversion: `SecretMigrationTests` and `SynchronizableSecretsTests` (`OmasivSync`) run only in a signed
  host with `OMASIV_KEYCHAIN_TESTS=1`. An unsigned run fails with errSecMissingEntitlement (-34018), as it did before
  this change. They have not been run in a signed host yet, so the keychain path is unverified.
- `DeviceSettingsTests` (`OmasivSync`): the setting round-trips through the file; a missing file reads as unset.
- `ICloudSyncGateTests` (`OmasivUI`): a new device leaves the key-value store alone; restoring turns sync on,
  reports whether iCloud had sites, and writes the merged state; an existing device with a state file starts on;
  with sync off a change stays local and the store is not written.
- Results on 2026-12-19: `swift test` in `OmasivSync` 28 tests pass (keychain tests skipped unless signed);
  `swift test` in `OmasivKit` 26 tests pass; `swift test` in `OmasivUI` 85 tests pass; the iOS Simulator (iPhone 17)
  and macOS builds succeed.
- On device: not yet. Follow-up: on a new install, choose Restore with the Mac's sites in iCloud, check they appear
  and nothing is duplicated; turn sync off in the account menu on the iPad and check a site added on the Mac does
  not appear there.
