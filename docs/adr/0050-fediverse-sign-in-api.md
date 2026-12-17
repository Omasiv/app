# 0050: The fediverse sign-in API

- Status: accepted (tested against a fake OAuth server that checks PKCE and the client)
- Date: 2026-12-17
- Related: ADR 0016 (the Mastodon-API provider and its OAuth steps), ADR 0032 (sign-in belongs to the shell, with the
  core's protocol), ADR 0011 (secrets live in the shell's store), ADR 0049 (the settings and posting this enables)

## Context

Settings and posting (ADR 0049) take an instance and a token the shell holds, but nothing in the bridge gives the shell
that token. The core has the OAuth steps (app registration, the authorize URL with PKCE, the code exchange), and ADR 0032
says the shell runs them. This ADR exposes them as two bridge calls with the browser between them.

## Decision

1. **Sign-in is two calls with a browser step between.**
   - `FediverseBeginSignIn(instance, redirect)` normalizes the instance, registers the app on it, creates a PKCE
     verifier and a state, and returns `FediverseSignInStart`: the instance, the app's client id and secret, the
     authorize URL to open, the verifier and the state.
   - `FediverseFinishSignIn(instance, clientID, clientSecret, redirect, verifier, expectedState, returnedState, code)`
     checks the returned state, exchanges the code for a token, and reads the account with `verify_credentials`. It
     returns `FediverseSignedIn`: the instance, the account's `acct`, its display name and avatar, and the access token.
2. **The core keeps nothing between the calls.** The verifier, the state and the client secret are the shell's to keep
   for the browser step, in its secrets store (ADR 0011), and to drop once the sign-in finishes or is abandoned.
3. **The state check is constant-time.** A returned state that differs from the expected one is refused as `invalid`.
   An empty returned state is accepted: the out-of-band flow (below) has no redirect to carry one.
4. **A refused redirect is `redirectRefused`.** A server that will not register the redirect address gives this code.
   The shell then retries `FediverseBeginSignIn` with `fediverse.OutOfBand`, and the user copies the code the server
   shows into the app; the finish call then takes `returnedState` as `""`.
5. **The account's `acct` is the value the settings name.** `FediverseSaveSettings` (ADR 0049) checks the account against
   it, so the shell passes this `acct` through unchanged.

## Consequences

- With this, a shell can sign in to a fediverse server and post through the bridge. No other destination has sign-in
  in the bridge yet (see below).
- The access token crosses the bridge once, from finish to the shell, which stores it. Every later call takes it as an
  argument, as before.
- A redirect the server refuses costs one extra round trip, and the out-of-band code is typed by the user.

## Not included

- **Sign-in for Bluesky and Micropub.** Bluesky's sign-in is the atproto OAuth flow with DPoP (ADR 0017); its bridge
  calls are the next slice for Bluesky. Micropub's sign-in is the endpoint's own, to be designed with the Micropub
  account. Both remain open, and neither shell flow works until they exist.
- **Waiting for the code, the redirect handling, and the grace period on sign-in** are the shell's (ADR 0032).
- **Signing out** (forgetting the token). The shell drops the token from its secrets; the server keeps the app until
  the user revokes it there.

## Verification

`go test ./bridge -run SignIn`, against a fake server that registers the app, refuses one redirect, and exchanges a code
only when the token request's verifier matches the challenge in the authorize URL:

- the start has the normalized instance, the app's ids, and an authorize URL with the client, the state, the redirect and
  the S256 challenge;
- finishing with the matching state signs in, and the account's `acct` and the token come back;
- a returned state that differs is `invalid`;
- an out-of-band finish with no returned state signs in;
- a wrong verifier or a wrong code does not sign in;
- a refused redirect is `redirectRefused`.

`go test ./cmd/gen-swift` passes against the regenerated models, which also parse.
