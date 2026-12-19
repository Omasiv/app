# 0125: Several git accounts per host, each with a derived id, and each site names its account

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Amends ADR 0099 (one account record per host) and ADR 0122 (the record's name).
- Related: ADR 0011, 0109, 0110, 0113, 0115. Design: `docs/superpowers/specs/2026-12-19-git-accounts-design.md`

## Context

`DeviceState` keeps one account per host, and the keychain keeps one token per host. A second GitHub account replaces the
first. Pressroom gives each account an id and each site an account. Its settings (who is signed in, which sites use it,
the commit identity) rest on that.

Sign-ins already exist on people's devices and sync between them, so the change has to move them without a new sign-in.
Devices do not update at the same moment. A build without this change merges accounts by host, so it would drop the second
account when it saved the shared list.

## Decision

1. **An account's id is derived** from its host and username, both in lower case, as a version 5 UUID with its own
   namespace. The same sign-in has the same id on every device.
2. **The account record** gains the id, a label, an author name and an author email. Records merge by id, with the rules of
   ADR 0099. No record holds a secret.
3. **The token is kept per account** in the keychain, under `git:<account id>`. Deploy tokens keep their own keys.
4. **A site may name its account.** With none named, the site uses the only account on its host. With several, it uses none
   until the person chooses. An account is never used for a different host.
5. **A site keeps the account it uses when the accounts on its host change.** Before a second account is added, before the
   only one is signed out, and before two lists merge, the account in use is written down on the sites that name none. A
   merge does not change a site's update time for this, so it never wins over a person's edit.
6. **Existing sign-ins are moved once per device.** The token is copied to its new key when that key is empty, and read back.
   The old item stays until the person signs out of the account, because older builds still read it. A copy that fails
   does not stop the sites, and is tried again on the next launch.
7. **The synced list moves to a `v2` record.** The `v1` record is merged in on a device's first run and is never written again.
8. **Signing out is allowed while sites use the account**, after a confirmation that names them. It removes the token and
   marks the record removed, which reaches the other devices that sync. The sites and their clones stay. A token that was
   shared through iCloud Keychain stays shared when sync is turned off, so the confirmation looks at the token, and not
   at the setting, to say whether other devices are signed out too.
9. **The core gains a call per host (GitHub, GitLab) that returns the account a token belongs to**, with its picture. The
   shell uses it to tell an expired sign-in from a working one. An unreachable host is not an expired sign-in.
10. **One place refreshes, saves and removes an account's token.** A refresh that is still running when the person signs in
    or out does not undo what they did.
11. **The identity is saved now and used when the app makes commits.** No screen makes one yet.

## Consequences

- A person can keep work and personal accounts on one host.
- Signing in again to the same account reconnects its sites, because the id is the same.
- A person who renames their account on the host signs in as a new account and picks it for their sites.
- A device that has not been updated stops seeing changes from those that have, until it is updated.
- While updated and older devices are both in use, a host that replaces refresh tokens can sign one of them out. Signing in
  again fixes it.
- Another device that syncs stops using a signed-out account, but a token it saved while its own sync was off stays in that
  device's keychain, unused. Signing in to it there again and then out removes it.
- Code that changes a site record must copy it and change the copy, so that its account is kept.
- Revisit if hosts' renames turn out to be common, or when every device is known to be updated and the old keychain items can go.

## Alternatives considered

- **A random id per account:** two devices moving the same sign-in would make two accounts.
- **The host's user id:** the saved sign-ins do not have it, and a pasted token has none.
- **Keep the `v1` record and add fields:** an older build removes what it does not know when it saves.
- **Delete the old keychain item after copying:** it is shared through iCloud Keychain, so it would sign out older devices.
- **Refuse to sign out while a site uses the account, as Pressroom does:** with one account, signing out would mean
  removing every site.

## Verification

2026-12-19:

- `pnpm core:test`: 44 packages pass. Format, vet, lint, the generated Swift and the module files are clean.
- `swift test`: OmasivSync 46, OmasivKit 40, OmasivUI 162, all pass. `swift-format lint --strict` is clean.
- The Mac and iOS Simulator builds succeed.
- Faults put into the sign-in code on purpose were caught by the tests.
- One independent review found three important problems: a merge could leave sites with no account, a refresh could bring
  back a token after signing out, and the confirmation did not always mention other devices. All three are fixed, each with
  tests that fail without the fix.

Not verified: the real keychain, CloudKit between two devices, real GitHub and GitLab accounts, and how the screens look
and navigate.
