# 0128: Accounts on outside services are one kind of synced record, and a Bluesky session stays on its device

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Amends ADR 0126 (Deploy hosts moves to the Services group).
- Related: ADR 0011, 0015, 0050, 0051, 0052, 0053, 0110, 0115, 0125, 0129. Design: `docs/superpowers/specs/2026-12-19-services-design.md`

## Context

A site can name an account on Bluesky, the fediverse, a Micropub server or dev.to, and its media can be in object storage. The core
takes the secret for each on every call and keeps none. The app has nowhere to add these accounts.

## Decision

1. **One synced record type covers all five services:** the service, the account's identity there, a label, and for storage the
   endpoint and region. It never holds a secret.
2. **An account's id is derived from its service and identity.** Bluesky's identity is the DID, because a handle can change. A
   storage has no identity, so its id is random.
3. **Secrets are in the keychain, one item per account**, under `service:<id>`. A Bluesky
   session is under `session:<id>`, and turning iCloud sync on never moves such an item.
4. **A Bluesky session is never shared between devices.** Its refresh token works once, so two devices using one session would end
   it. The account is listed everywhere, and each device signs in.
5. **A pasted token or key is checked before it is saved.** Storage keys cannot be checked without a bucket, so they have a test of
   their own that only reads.
6. **An account can be removed while sites use it**, after a confirmation that names them. Each device deletes its own secret when
   the removal arrives, but leaves one that is in iCloud Keychain: the removing device deleted that one, so a secret there now is
   newer. Turning sync on therefore merges the list before it moves any secret to iCloud Keychain.
7. **The sites that use an account are read from the sites' own settings**, from the clone, without the network.
8. **The synced list stays at `v2`**, for the reason in ADR 0126.
9. **Settings gains a Services group**, with a page per service and Deploy hosts.

## Consequences

- A new service needs a value, a form and a check. The merge, the list and the removal are there.
- Accounts can be added before any screen posts with them.
- Two storages with the same keys can exist. Removing one is safe.
- A site that is not on the device is not counted as using an account.
- Revisit if a service needs fields the record does not have.

## Alternatives considered

- **A record type per service:** five copies of the same merge rules.
- **Share the Bluesky session and lock its renewal across devices:** there is no lock between devices that are offline.
- **Refuse to remove an account in use, as Pressroom does:** the git accounts and deploy tokens already ask instead.
- **One Services page with every account:** Pressroom had it and split it, because the services have different forms.

## Verification

2026-12-19, with fake services and an in-memory keychain and iCloud: core tests (44 packages), OmasivSync 71, OmasivKit 49 and
OmasivUI 246 tests pass; the Mac and iOS Simulator builds succeed. They cover the merge, the removal on another device, an account
added again, a removal that arrives when sync is turned on, and that a session is never shared.

Not verified: real accounts on any service, a real storage, the real keychain, iCloud between devices, and how the pages look.
