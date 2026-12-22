# 0206: Standard.site on the Open web page

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (both halves, in two steps; the Bluesky sign-in as the account)
- Supersedes: none
- Related: 0018 (the Standard.site product layer), 0025 (publishing with records), 0026 (turning it on and off),
  0192 and 0197 (the settings pages, which left it out); Pressroom `ui/app/src/settings/StandardSitePanel.tsx`

## Context

`atprotosite` turns a site's Standard.site publishing on and off, changes it and checks the deployed well-known file
(ADR 0026), but no bridge call reached it, so the app could not. This is the first of two steps: the settings. The
second writes each post's document record when it is published.

## Decision

1. Standard.site uses the signed-in Bluesky account: it is an atproto account already, so there is no second sign-in.
2. Four bridge calls: `StandardSiteStatus` (on or off, the settings, a suggestion, and the publication's name and
   description read from the account's server, best effort), `StandardSiteSave` (turns it on, or changes it),
   `StandardSiteDisable`, and `StandardSiteCheckLive`. Save and Disable return the account's tokens as they are after
   the call, set even when it failed, and the app stores them again, as posting to Bluesky does.
3. `atprotosite` keeps the session its record calls return, so a refreshed token is not lost.
4. `atprotosite.Suggest` gives the defaults: every collection publishes all its entries, at its page address, and the
   site address is the one Bluesky posting uses, when it is set.
5. The Open web page gains a Standard.site section: on or off, and a sheet with the publication's name, description,
   site address, and each collection's choice (all entries, or those that opt in) and page address. Changing or turning
   it off needs the account the publication belongs to. Once on, it shows whether the deployed site serves the
   well-known file.

## Consequences

- A site can be published to Standard.site from the app. Until step two, published posts are not recorded in it.

## Verification

`TestStandardSiteTurnsOnChangesChecksAndTurnsOff` (core/bridge); the `atprotosite` tests; `StandardSiteFormTests`
(OmasivUI).
