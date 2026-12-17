# 0051: The Bluesky sign-in API

- Status: accepted (tested against the in-process fake PDS, including posting with the account the sign-in returned)
- Date: 2026-12-17
- Related: ADR 0017 (the atproto client and its sign-in), ADR 0047 (Bluesky settings and posting, which take the
  account this returns), ADR 0050 (the fediverse sign-in, the pattern this follows), ADR 0011 (secrets in the shell's store)

## Context

Bluesky posting (ADR 0047) takes an account the shell holds, and nothing in the bridge produced one. The atproto client
has the sign-in steps (ADR 0017): resolve the handle, push the request to the account's server, and exchange the code
for a session. Its pending state is unexported and holds a verifier and a proof key, so it could not cross the bridge
until it could be written down.

## Decision

1. **The pending sign-in can be written down.** `atproto.Pending.Marshal` writes it as JSON, and `atproto.ParsePending`
   reads it back, refusing anything it cannot read. It holds the verifier and the proof key, so it is a secret for the
   sign-in's short life.
2. **Sign-in is two calls with the browser between them.**
   - `BlueskyBeginSignIn(handle, redirect)` resolves the handle, pushes the request, and returns the authorize URL and
     the pending state.
   - `BlueskyFinishSignIn(pending, code, state, issuer, callbackError)` reads the pending state back, finishes the
     exchange with the callback's values, and returns the account as the two strings posting takes (Metadata and
     Credentials). The shell stores them as it stores any Bluesky account.
3. **The scopes asked for** are the publication and its documents, posts, and images. Reactions are not asked for, since
   they are held (ADR 0038).
4. **The core keeps nothing between the calls.** The shell keeps the pending state for the browser step, and drops it
   when the sign-in finishes or is abandoned.
5. **A declined sign-in is an error.** The callback's error is passed through, so a declined or failed approval does
   not sign in.

## Consequences

- With this, a shell can sign in to Bluesky and post through the bridge (ADR 0047), with no other input from the core.
- The account the sign-in returns is the same one posting refuses if it is not the settings' (ADR 0047), so the settings
  name the DID the shell signed in to.
- Each sign-in costs two round trips to the account's server, as atproto requires.

## Not included

- **The shell's handling of the redirect** (the loopback listener and its address) is the shell's.
- **Sign-in with a DID instead of a handle.** `ResolveHandle` takes a handle; a DID is not accepted as input here.
- **Micropub's sign-in.** Micropub's account is an endpoint and a token, and its sign-in is designed with that account
  (ADR 0048); it remains open.

## Verification

`go test ./bridge -run BlueskySignIn`, against the in-process fake PDS:

- a full sign-in (start, approval, finish) returns the account's DID and both strings;
- the account the sign-in returned posts a Bluesky post, with nothing else from the sign-in;
- a state that differs from the approval's is refused;
- a pending state that is not one this app wrote is `invalid`;
- an approval the user declined is refused;
- a handle that does not resolve does not begin a sign-in.

`go test ./atproto` and `go test ./cmd/gen-swift` pass; the regenerated models also parse.
