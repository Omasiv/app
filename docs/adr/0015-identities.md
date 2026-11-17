# 0015: Identities

- Status: accepted (2026-11-17)
- Amends ADR 0014 (S3 keys per site).

## Context

A site needs a git sign-in, and may upload images to one or more object storage buckets. M5b kept S3 keys per site and allowed one media folder per site. Users want to manage the accounts they sign in with once, and attach them to sites.

## Decision

**Identities come in groups.** Git identities and object storage identities are managed on a Settings screen. Atproto identities are a third group, reserved and not built yet (the screen shows a placeholder).

**A git identity is the existing `Account`.** The code keeps the name; only the interface says "git identity". It gains:
- a label the user can edit, kept when signing in again;
- an avatar URL from GitHub's `/user` (other hosts show initials);
- an optional commit author name and email that replace the host's default for that identity's commits.

Each site uses one git identity. Removing one a site uses is refused, naming the sites. Switching a site to another git identity is later.

**An object storage identity is a provider account, not a bucket.**
- It holds a label, an endpoint, a region, and an access key hint (the last 4 characters).
- Its keys go only to the keychain, under `storage:<id>`.
- The bucket, public URL and prefix stay in the site's config, so one identity serves many buckets and sites, and each person brings their own keys.
- The records are kept in `storage.json`.

**A site can have several media targets.** The config's media is a list of named targets, each a repository folder or an S3 bucket; the first is the default. Image and markdown fields name a target with `options.media` (`.pages.yml`) or `media` (`pressroom.yml`). The body uses the body field's target, else the default. An unknown name is a config error.

**Bindings are per device.** `SiteSummary.StorageBindings` maps a site's S3 target names to storage identities. It lives in `sites.json` and is never committed.
- An upload to an unbound target binds the only identity that fits: the one whose endpoint matches the config's, or the only identity when the config names no endpoint. The upload says it did so.
- Otherwise the upload is refused, tagged `[media-unbound:<name>]`. The interface asks which identity to use, or adds one, then retries. Uploads waiting on the same target share one question.
- A binding whose endpoint differs from the config's is refused.
- The endpoint and region come from the identity, else from the config (M5b configs keep working).
- Removing an identity that a site is bound to is refused, naming the sites.

**M5b keys migrate once.** At start, each `media-s3:<siteID>` secret becomes a storage identity named "S3 keys from <site>". It is bound to all of that site's S3 targets through a site-wide `*` binding, and the old secret is deleted last. `SetMediaCredentials` is gone.

## Consequences

- Teams share bucket settings through the config; keys never leave each device.
- If the old secret cannot be deleted during migration, the next start makes a second identity from it. That is harmless, and the user can remove it.
- Later work:
  - Atproto identities.
  - Switching a site's git identity.
  - Storage kinds other than S3-compatible.
  - Refreshing GitHub avatars outside sign-in.
