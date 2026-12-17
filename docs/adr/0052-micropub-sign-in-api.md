# 0052: The Micropub sign-in API

- Status: accepted (tested against a local TLS endpoint that checks the token and answers the configuration query)
- Date: 2026-12-17
- Related: ADR 0033 (Micropub settings: the endpoint is one the device has signed in to), ADR 0035 (Micropub posting),
  ADR 0048 (Micropub settings and posting through the bridge), ADR 0050 and 0051 (the other destinations' sign-in),
  ADR 0011 (secrets live in the shell's store). In pressroom: ADR 0058 (the token-paste sign-in this follows).

## Context

Micropub settings and posting (ADR 0048) take an endpoint and a token the shell holds, and nothing in the bridge gives
the shell that token. Micropub has no standard browser sign-in. Pressroom's decision (ADR 0058) is that the user pastes
an endpoint and an access token, the token is checked before it is kept, and IndieAuth is a later step. This ADR keeps
that decision in the bridge.

## Decision

1. **Sign-in is a check of a pasted token.** `MicropubSignIn(endpoint, token)` asks the endpoint for its configuration
   (`GET endpoint?q=config` with the bearer token). If the endpoint refuses the token (401 or 403), the sign-in is
   `signedOut`. If the endpoint accepts it, the sign-in returns the endpoint and the account's label.
2. **The endpoint must be https**, with a host. A plain http address, an address with no host, or one that does not
   parse is `invalid`. An empty token is `invalid`. These are the same rules the settings apply to the endpoint.
3. **A response that is not JSON still counts as signed in.** The configuration answer is read only for the media
   endpoint, and a server that answers the query with something else still has a working token (as pressroom does).
4. **The core keeps nothing.** The shell keeps the token in its secrets store, under the endpoint's account, and the
   endpoint as the settings name it. Settings and posting (ADR 0048) take the endpoint and token on each call.
5. **The label is the endpoint's host.** It tells the user's accounts apart; it is not a name the server gives.

## Consequences

- With this, a shell can sign in to a Micropub endpoint and post through the bridge (ADR 0048), with no other input.
- A token the server later refuses is `signedOut` on the next post, as before (ADR 0048). The shell then asks the user
  for a new token.
- A check costs one request to the endpoint, and the token crosses the bridge once, to be checked and kept by the shell.

## Not included

- **IndieAuth** (browser sign-in with a profile URL), which pressroom also defers. It is a later ADR, if the
  endpoints the users need take it.
- **Media upload, editing, and deleting** posts (not part of posting, ADR 0035).
- **Signing out** (forgetting the token). The shell drops the token from its secrets; the endpoint keeps it until the
  user revokes it there.

## Verification

`go test ./bridge -run MicropubSignIn`, against a TLS endpoint that refuses any token but the right one, and answers
the configuration query:

- a working token signs in, and returns the endpoint and the host as the label;
- a wrong token is `signedOut`;
- a plain http address, an address with no host, a non-address, and an empty token are each `invalid`;
- a token the sign-in checked posts to the same endpoint.

`go test ./cmd/gen-swift` passes against the regenerated models, which also parse.
