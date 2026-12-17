# 0034: The dev.to settings flow

- Status: accepted (tested against a real origin; no dev.to API is contacted)
- Date: 2026-12-17
- Related: ADR 0032 (fediverse settings), ADR 0033 (Micropub settings), ADR 0019–0022 (the schema's dev.to section),
  pressroom ADR 0059 and `devto_site.go`

## Context

A site posts articles to dev.to once `.omasiv/devto.yml` exists. The schema already reads that file (ported with the
other product sections). Pressroom writes the file as a commit to the publish branch and does not contact dev.to. The
account is a dev.to username, and each device keeps its own API key for it. Pressroom's `devto_identity.go` keeps the
key list on the device.

## Decision

1. **`core/devto` writes the settings file** as one publish-branch commit (`devto.Save`), on the revision the caller
   read, with the base check every publish-branch write has. The settings are checked as `schema.Load` checks them, and
   the key is checked against every other feature's key through `Schema.KeyOwner`. An unchanged save commits nothing.
2. **The account comes from the shell.** `devto.Input.Account` is the username the shell signed in to; a leading `@` is
   stripped, as pressroom does. An account is required: pressroom's fallback to "the device's only account" needs the
   device's list, which the core does not have, so the shell always supplies the name.
3. **No key is stored in core.** The API key stays in the shell's secrets (ADR 0011).
4. **The key is fixed once posting is on**, as for the other destinations. A later save keeps the account already on
   file when the input names none.
5. **Disable removes the file** and leaves the entries' links to articles already made. An invalid file can be turned
   off too; a site that is already off gets `ErrOff`.
6. **Status** (`devto.SiteStatus`) returns whether posting is on, the settings, the problem if the file is invalid, and
   a suggestion: the address another destination already has, else each collection's folder, with every collection off.

## Consequences

- All four destination settings flows (atproto, Bluesky, fediverse, Micropub, dev.to) now share one shape. The
  Bluesky and atproto flows predate this pattern and are unchanged.
- The next slice is sending articles. Pressroom's `devto_post.go` is the reference, and it needs a dev.to client and
  the cover image handling.

## Not included

- Posting articles (`devto_post.go`), the cover image, and dev.to's draft and publish options in the client.
- Sign-in and key storage (`devto_identity.go`): the shell's job.
- Auto posting on publish (held).

## Verification

`go test ./devto`: a save writes the file on the publish branch and an unchanged save commits nothing; a later save
keeps the account and accepts an `@` prefix; a missing account, an http site, an unknown collection and a bad key are
each refused; a key the Micropub section owns is refused; the key cannot change once on; an invalid file is reported,
can be turned off, and disabling again says the site is off; the suggestion keeps every collection off.
