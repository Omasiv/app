# 0054: Fediverse: post an entry and see its replies

- Status: accepted (2026-11-21); built, not yet checked against a real server (`PRESSROOM_REAL_FEDIVERSE=1`)
- Design: `docs/superpowers/specs/2026-11-21-fediverse-posting-design.md`
- Same shape as ADR 0016 (atproto) and ADR 0015 (identities).

## Context

Users have existing fediverse accounts and want to post entries there and see replies, with no server. A followable site needs an always-on ActivityPub inbox, which a static site and a desktop app can't provide (`docs/plan.md`); that stays parked. Connecting an existing account over its API needs no server.

## Decision

**`core/fediverse` with a `Provider` interface; Mastodon-API is the only implementation now.** It covers Mastodon, Pleroma, Akkoma, GoToSocial and Pixelfed. Misskey and forks use a different API and would be a second adapter later. ActivityPub client-to-server is not used (Mastodon doesn't implement it).

**Sign-in** is OAuth 2 with PKCE after registering the app on the user's instance (`POST /api/v1/apps`), so no client ID or domain is configured by us. The callback is the localhost one from ADR 0016. Scopes: `profile read:accounts read:statuses write:statuses`. Client secret and token live in the keychain under `fediverse:<id>`; the list of identities (instance, account ID, handle, avatar) is `fediverse.json`, per device.

**Site settings** are a committed `.pressroom/fediverse.yml`: account, owned frontmatter key, and per collection `post: explicit | off` (default `off`), a text template and a visibility. There is no "post everything" mode, so nothing is posted unasked.

**Entries** hold `{url, id, instance}` of their post under the owned key, which the form never shows.

**Posting is a step after publish, never part of it.** Publish pushes as today. If "Also post to the fediverse" was ticked, the app then posts with an `Idempotency-Key` and writes the URL back as a direct save. A failed or signed-out post leaves a "Not posted yet" state with Retry; it never fails the publish. (The atproto approach of writing the URI into the squash commit isn't possible: the URL doesn't exist until the post does.)

**Replies** come from `GET /api/v1/statuses/:id/context` on the user's instance, plus reply, favourite and boost counts, refreshed on open and by hand. Replies not yet federated to that instance are missing, and the UI says so.

**Tests** use an in-process fake (`core/internal/fakemasto`). A real-instance test is opt-in (`PRESSROOM_REAL_FEDIVERSE=1`).

## Consequences

- New API methods and bindings (AGENTS.md rule 8), a Fediverse section in Settings > Services, a checkbox on Publish, and a panel on the entry.
- A follow-up commit per posted entry (the link write-back).
- Reading (timeline, notifications, save to Library) is slice 2 and gets its own ADR.
- Open to verify while building: PKCE with a `http://127.0.0.1` redirect on each server family; fall back to the out-of-band code flow if refused.

## Decided while building

- **The site file also holds the entry address.** `.pressroom/fediverse.yml` has `url` (the site's https address) and, per collection, `url` (a path pattern with `{slug}`, as atproto's), because a post needs the entry's link. Settings suggest atproto's values when it is on.
- **(Superseded by ADR 0056: a collection posts automatically, and the checkbox is gone.) The Publish checkbox posts the suggested text.** The preview is read after the publish (the entry must be on the publish branch). Editing the text and the visibility is in the entry panel's "Post to the fediverse…" dialog, which also posts later or after a failure. A new entry reports "ready" before its first publish so the checkbox can be offered; preview and post still refuse it until it is published.
- **Replies are shown as plain text**, never markup (`htmlToText`), so nothing a remote server sends can run in the app.
- **An invalid or revoked token** shows as "sign in again" (`ErrFediverseNoSession`); the account stays listed.
- **No delete.** The app can't delete a post; the real-instance check logs the address of its scratch post for manual deletion.
- **A post in progress is remembered on the device** (`fediverse-pending.json`): the idempotency key is a random value saved before the request (replacing the spec's "site + entry path + publish commit"), and the post is saved once the server has it. A failed link write-back shows "Save the link" and never posts twice; removing the link later starts a new record and key. A JSON-frontmatter entry can't hold the link, so it is not offered for posting (nothing is posted that nothing could point to).
- **Atproto may not take the fediverse key** (and the reverse was already refused), since both write a record under their key.
- **An abandoned sign-in ends by itself**: the timeout frees the callback listener and the sign-in is forgotten shortly after, however the screen was left.
- **A post from an earlier server is not asked about on the new one** (`elsewhere`): a post ID only means something on its own server. A stray request to the sign-in callback is refused without ending the sign-in. An explicit default port (`:443`) is dropped from an instance address. A link in a summary or title is cut whole or not at all. A publish queued offline says the fediverse post was not made.
- **A signed-out account is flagged in the list**: `FediverseIdentity.signedOut` is true when the keychain has no session (known at once) or when the server refused the token on a post or replies call (remembered in `fediverse.json` until the next sign-in, which reuses the account and clears it). No network call is made just to list accounts.

