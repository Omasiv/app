# 0270: Sign-ins on the Mac use the data protection keychain, never the login keychain

- Status: accepted
- Date: 2026-12-29
- Deciders: Siddharth Mittal
- Supersedes: none. Answers the open question of 0121 (the cause of the -50) and changes its note
- Related: 0011, 0099, 0101, 0110, 0121, 0128

## Context

The Mac has two keychains. iOS has only the newer one, the data protection keychain. On the Mac an item that is not synchronized goes to
the older login keychain, unless the app asks for the newer one. Omasiv did not ask, and that caused two faults, both seen on 2026-12-29 in the
App Store build:

- **macOS asked for the login password:** "Omasiv wants to use your confidential information stored in app.omasiv.git". The login keychain
  asks when a build with another signature reads an item. The words are the system's.
- **Sign-ins never moved to iCloud Keychain.** Moving them asks for all local items with their secrets. The login keychain refuses that
  with -50, whatever it holds: a query for a service that doesn't exist gets -50 too. The data protection keychain answers it.

The note about the second fault said to sign in again. That would not help: the item is updated where it is. The note also stood above the
list, so the list did not reach the bar, and the bar lost the page's colour.

## Decision

1. **Every keychain query asks the data protection keychain** (`kSecUseDataProtectionKeychain`). `SynchronizableSecrets` makes all of them from
   one function, so that a new query has it too. Access goes by the access group in the entitlements, which the app has in every configuration.
2. **Items in the login keychain are left there, unread.** Reading them would bring the password prompt back.
3. **The note says what is so and has a button:** "Your sign-ins are still only on this device.", with Try Again. It goes when the sign-ins have
   moved.
4. **The note is part of what scrolls**, so the list always reaches the bar.

## Consequences

- The direct download and the App Store app read the same sign-ins, with no prompt.
- A Mac with sign-ins in the login keychain needs them once more, unless iCloud Keychain has them. This app has had no release, so that is only
  its developers. The old items can be deleted in Keychain Access.
- A Mac build without a signature can't keep sign-ins at all: the keychain answers -34018.
- Revisit trigger: a sign-in must be shared with a program that is not in the team's access group.

## Alternatives considered

- **Move the old items over:** each one could ask for the password, for the good of a few development Macs.
- **Read the items one by one from the login keychain:** it avoids the -50, but not the prompt.

## Verification

- `DataProtectionKeychainTests`: each kind of query asks for the data protection keychain.
- `SignInSyncNoteTests`: Try Again keeps the note while the step fails, and removes it when it works.
- To do in a signed Mac build, by the user: sign in, turn iCloud sync on, and see no prompt and no note. The bar with the note showing.
