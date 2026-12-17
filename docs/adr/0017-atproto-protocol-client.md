# 0017: The atproto client is a stateless protocol package; the shell owns the sign-in redirect

- Status: accepted (verified against an in-process fake PDS; not yet run against a real account)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0011 (tokens in Secrets; the shell receives redirects), ADR 0012 (fakes; opt-in real tests),
  ADR 0015 (the same stateless client shape), ADR 0016 (the fediverse sign-in split this follows),
  pressroom ADR 0016 (the atproto product decision: publication and document records, Bluesky posts)

## Context

Pressroom publishes entries to the atproto network: handle and DID resolution, OAuth with PAR, PKCE and DPoP,
and XRPC record calls (`core/atproto`, ported from Project DG under MIT, notice kept in `doc.go`). In pressroom
the package also owns the callback server and the sign-in pages, and its XRPC client reaches into an app-owned
session store. The core must hold no state and start no listener (ADR 0011), so both move out.

## Decision

1. **`core/atproto` is stateless.** A `Session` is a value the caller keeps. The shell stores its `Metadata`
   (plain) and `Credentials` (tokens and the PKCS#8 DPoP key) in Secrets. Calls that refresh the access token or
   learn a new DPoP nonce return the updated `Session`. Nothing is kept between calls.
2. **Sign-in is `Begin` → the browser → `Finish`.** `Begin` resolves the account's authorization server, pushes the
   request (PAR, with PKCE and a fresh DPoP key) and returns the page to open. The shell opens it, receives the
   redirect on its loopback address and passes the query to `Finish`. `Finish` checks the state, and the issuer
   (RFC 9207), before it exchanges the code. The `Pending` value between them is held in memory by the shell.
3. **The development OAuth client is kept** (`http://localhost?redirect_uri=…&scope=…`), as pressroom ADR 0016
   decides. Hosting the client metadata is a later step, and changes only the client ID.
4. **Every call checks what the server sent.** Token responses must name the same DID that was signed in, and
   a refreshed token must still grant `atproto`. A nonce the server asks for is retried once. An expired or
   refused access token is refreshed once and the call repeated.
5. **Errors use the core's codes.** A refused token is `auth`; an unknown handle, a missing record, or a PDS
   that does not answer is `notFound` or `network`; a malformed input is `invalid`. Messages carry the server's
   own error name, never a token or a request body.
6. **Redirects are never followed** on calls that carry a token or a signed request.
7. **Record keys are TIDs** from `TIDClock`, which never repeats a key in one process.
8. **Refresh is not serialized here.** The core makes no attempt to stop two refreshes of one account at once.
   The shell must make refresh one-at-a-time per account, as pressroom's store did.

## Consequences

- No new dependency; the package is `net/http`, `crypto/*` and JSON.
- The shell owns three things: the loopback listener, the sign-in page, and the one-refresh-at-a-time rule.
- The product layer (publication and document records, the well-known file, Bluesky posts with their link cards and
  facets, the rules for which entries publish) is not in this package. It is the next slice, on top of
  `CreateRecord`, `PutRecord`, `GetRecord`, `DeleteRecord` and `UploadBlob`.
- A `Session` holds a private key, so it must not be logged or printed. `Metadata` is safe to show.

## Alternatives considered

- **Keep pressroom's session store interface.** It would make the core stateful, and the store is the shell's job
  (ADR 0011). Rejected.
- **Keep the callback server in the core.** Same reason as ADR 0016: it ties the core to a listening socket. Rejected.
- **A third-party atproto SDK.** The surface used is a few endpoints; an SDK would add a dependency and a session
  model that conflicts with the stateless design. Rejected.

## Verification

- `go test ./atproto`: a full sign-in against the in-process fake (DNS, PLC directory, PDS and authorization server,
  with the DPoP signatures and the nonces checked by the fake); the record round trip and delete; blob upload; a
  nonce rotation retried; an expired token refreshed; a restored session working; a refused refresh as `auth`;
  a wrong state and a wrong issuer rejected; handle, DID and PDS rules; DNS record parsing; scopes; TIDs and URIs.
- `OMASIV_REAL_ATPROTO=1 OMASIV_ATPROTO_HANDLE=… go test ./atproto -run RealAtproto -v` resolves a real account and
  checks its PDS metadata. It does not sign in. Not yet run.
