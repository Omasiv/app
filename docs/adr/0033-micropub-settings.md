# 0033: The Micropub settings flow

- Status: accepted (tested against a real origin; no Micropub endpoint is contacted)
- Date: 2026-12-17
- Related: ADR 0032 (the fediverse settings flow, which this follows), ADR 0019–0022 (the schema's Micropub section),
  pressroom ADR 0058 and `micropub_site.go`

## Context

A site posts to a Micropub endpoint once `.omasiv/micropub.yml` exists. The schema already reads that file (ported
with the other product sections, ADR 0029). Pressroom writes the file in a commit to the publish branch, and it does
not contact the endpoint. The endpoint is one the device has signed in to, and pressroom keeps that account, and its
token, on the device.

## Decision

1. **`core/micropub` writes the settings file** as one publish-branch commit (`micropub.Save`), on the revision the
   caller read, with the base check every publish-branch write has. The settings are checked as `schema.Load` checks
   them, and the key is checked against every other feature's key through `Schema.KeyOwner`. An unchanged save
   commits nothing.
2. **The endpoint comes from the shell.** `micropub.Input.Endpoint` names the account the shell signed in to. The
   core holds no account list and no token. Unlike the fediverse, there is no provider here to check the account
   against: the core has no Micropub client yet, so the check is left to the shell's sign-in.
3. **The key is fixed once posting is on**, as the fediverse's is.
4. **Disable removes the file** and leaves the entries' links to posts already made. An invalid file can be turned
   off too; a site that is already off gets `ErrOff`.
5. **Status** (`micropub.SiteStatus`) returns whether posting is on, the settings, the problem if the file is invalid,
   and a suggestion: the address another destination already has, else each collection's folder, with every
   collection off.

## Consequences

- Micropub's settings now follow the same flow as the fediverse and Bluesky: one commit, one file, checked the way
  loading checks it.
- Sending entries to an endpoint is the next slice, and it needs a Micropub client in the core (the post, the
  photo URLs, and the title and tags options). Pressroom's `micropub_post.go` is the reference.

## Not included

- The posting itself (`micropub_post.go`), and the photo URLs Micropub needs (`photoURL` in pressroom).
- Sign-in for the endpoint (`micropub_identity.go`): the shell's job, as ADR 0032 describes for the fediverse.
- Devto's settings flow.

## Verification

`go test ./micropub`: a save writes the file on the publish branch and an unchanged save commits nothing; the status
reflects it; an http endpoint, a missing endpoint, an http site, an unknown collection and a bad key are each refused;
a key another feature owns (the fediverse's default) is refused; the key cannot change once on; an invalid file is
reported and can be turned off, and disabling again says the site is off; the suggestion keeps every collection off
with its folder's URL.
