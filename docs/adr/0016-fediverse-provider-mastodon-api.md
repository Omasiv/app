# 0016: Fediverse posting through the user's own server, with a Mastodon-API provider

- Status: accepted (verified against an in-process fake; not yet run against a real instance)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0011 (the shell holds tokens and receives the sign-in redirect), ADR 0012 (fakes; opt-in
  real tests), ADR 0014 (one interface, the core's error codes), ADR 0015 (the same shape of client),
  pressroom ADR 0054 (the product decision this implements the provider for) and ADR 0056 (automatic
  cross-posting, product layer)

## Context

Users post entries from the site and want them on the fediverse account they already have. No server of
ours is needed: the app signs in to the user's own instance and posts as them. Pressroom ships this
(`core/fediverse`, `core/internal/fakemasto`) with a loopback listener and HTML sign-in pages inside the
package.

## Decision

1. **`core/fediverse` has a `Provider` interface, with the Mastodon API as its one implementation.** The
   API covers Mastodon, Pleroma, Akkoma, GoToSocial and Pixelfed. Misskey and its forks are a second
   implementation, later. ActivityPub client-to-server is not used.
2. **The core does the protocol, the shell does the redirect.** The core provides `RegisterApp`,
   `NewPKCE`, `AuthorizeURL` and `Exchange`. It starts no listener and renders no page. The shell
   receives the redirect, because how it does so is an OS decision (ADR 0011). A server that refuses a
   loopback redirect (`ErrRedirectRefused`) gets the out-of-band flow: the user pastes the code.
3. **Scopes are `profile read:accounts read:statuses write:statuses write:media`.** `write:media` is in
   the list so images can be attached. An account signed in without it gets an error that says to sign in
   again.
4. **Errors use the core's codes.** 401 is `auth`. 403, 404 and 410 are `notFound`: the post is not
   visible to this account. Anything else is `network`, with the server's status and a little of its
   message, never the token or a request body.
5. **Text is shortened by the core, in a fixed order.** `BuildText` cuts the body at a word, then the
   summary, then trailing tags, then the title, each with an ellipsis, and never cuts a link. Links count
   as the server's reserved length (`CountChars`).
6. **Ids in paths are escaped.** A status or media ID from the server is escaped before it joins a path.
7. **Posting is idempotent.** `PostInput.IdempotencyKey` is sent as `Idempotency-Key`. The product layer
   stores the key before the request, so a retry never posts twice.

## Consequences

- No dependency is added. The protocol is `net/http` and JSON.
- The product decisions in pressroom ADR 0054 (the site file, the pending-post record, the sign-out flag,
  the Publish and entry-panel UI, the automatic posting of ADR 0056) are the product layer's and are not
  in this package.
- Replies are returned as the server's HTML and must be sanitized before display. The product layer
  shows them as plain text, as pressroom does.
- A post cannot be deleted from here; the API has no call for it, so this package offers none.

## Alternatives considered

- **Keep the loopback listener in the core.** It would tie the core to a listening socket, which the
  shells handle better. Rejected under ADR 0011.
- **A third-party Mastodon client library.** The API surface used is five calls and a multipart upload.
  A library would add a dependency and its own HTTP stack.
- **ActivityPub client-to-server.** Mastodon does not implement it, so it does not reach the servers users
  have.

## Verification

- `go test ./fediverse`: instance limits, the account, a revoked token, posting with media and an
  idempotency key, upload waiting for processing, replies with counts and threads, a missing post,
  network errors with the token kept out of the message, PKCE sign-in end to end (the fake checks the
  verifier), the out-of-band fallback, and the text rules ported from pressroom.
- `OMASIV_REAL_FEDIVERSE=1 ... go test ./fediverse -run RealFediverse -v` reads the instance and the
  account. With `OMASIV_FEDIVERSE_POST=1` it also posts once, unlisted, and logs the address to delete.
  Not yet run.
