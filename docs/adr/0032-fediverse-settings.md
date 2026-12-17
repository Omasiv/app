# 0032: The fediverse settings flow, and where the sign-in lives

- Status: accepted (tested against a real origin and the in-memory provider)
- Date: 2026-12-17
- Related: ADR 0031 (posting), ADR 0027 (settings and config fetch), pressroom ADR 0054 and `fediverse_site.go`,
  `fediverse_identity.go`

## Context

A site posts to the fediverse once `.omasiv/fediverse.yml` exists. Pressroom writes that file in a commit to the
publish branch and does not talk to the server; the account it names is chosen from the identities the device has
signed in to. Pressroom also keeps those identities, and their tokens, on the device.

## Decision

1. **The settings file is written as one publish-branch commit** (`fediversepost.SaveSettings`), on the revision the
   caller read, with the base check every publish-branch write has. It is checked the way `schema.Load` checks it
   (`ParseFediverse`, `CheckFediverse`, then the key against every other feature's key, via `Schema.KeyOwner`). An
   unchanged save commits nothing.
2. **Account and instance come from the shell.** `SettingsInput` names the account (`Acct`, `Instance`) the shell
   signed in to. When a provider is given, the core checks that its account is that one (`ErrWrongAccount`). The core
   keeps no list of accounts.
3. **The key is fixed once posting is on**, as pressroom has it: changing it would orphan every entry's link.
4. **Disable removes the file** in one commit and leaves the entries' links to their posts (`ErrSettingsOff` when the
   site is already off). An invalid file can be turned off too.
5. **Status** (`fediversepost.SiteStatus`) returns whether posting is on, the settings, the problem if the file is
   invalid, and a suggestion for turning it on: the atproto address and URL patterns where the site has them, else each
   collection's folder, with every collection off.
6. **Sign-in is the shell's job, with the core's protocol.** `core/fediverse` already has the OAuth steps (app
   registration, PKCE authorization URL, code exchange). The shell runs them, stores the app and the session in its
   secrets (ADR 0011) and its list of identities, and passes the chosen account to `SaveSettings`.

## Consequences

- The core can turn posting on, change it and turn it off, with the same guarantees as the atproto settings.
- The shell owns the sign-in state. Pressroom's `fediverse_identity.go` (identity list, grace period on sign-in,
  wait-for-code) is therefore not ported: it is interface behaviour for the shell, not core logic.

## Not included

- The sign-in orchestration for the shell (waiting for a code, the grace period). Recorded here for the Swift slice.
- Micropub and Devto settings flows (the same pattern; their posting is later).

## Verification

- `go test ./fediversepost`: a first save writes the file on the publish branch; an unchanged save commits nothing;
  another account is refused; a key that clashes with Bluesky's is refused; the key is fixed once on; disable removes
  the file and leaves the entries alone, and disabling again says the site is off; the status suggests every
  collection off with its folder's URL.
