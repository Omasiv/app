# 0082: GitLab sign-in (gitlab.com)

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0032 and ADR 0050 (the shell runs sign-in, the core holds the protocol, the bridge exposes it as calls),
  ADR 0011 (secrets live in the shell's store), ADR 0003 (git over HTTPS works with any host, so this sign-in only
  supplies a token), pressroom ADR 0051 (the same device flow, ported here without its GitHub transport).

## Context

Git works with any host through the token the shell passes on each call, but nothing in the core can get that token from
GitLab. A shell can only sign in to GitLab by pasting a token today. This ADR adds the OAuth device flow for gitlab.com, so
the shell can sign in with a code the user types on GitLab's own page.

Only sign-in is in scope. Listing projects, commit history and deploy status for GitLab (pressroom ADR 0051's later
sections) are separate slices.

## Decision

1. **Device flow, no client secret.** GitLab supports the OAuth device grant (RFC 8628). The application is registered on
   gitlab.com as not confidential, so the flow needs only its client ID.
2. **Package `core/gitlab`** holds the protocol, with the standard library only:
   - `StartDevice(ctx, hc, base, clientID)` posts to `/oauth/authorize_device` and returns `Device`: the device code, the
     user code, the verification URI, and the lifetime and polling interval.
   - `PollDevice(ctx, hc, base, clientID, deviceCode)` asks once and returns a status and, when signed in, the `Tokens`.
     The statuses are `pending`, `slowDown`, `denied`, `expired` and `signedIn`. The first four are answers, not errors.
   - `Refresh(ctx, hc, base, clientID, refresh)` trades a refresh token for a new pair. An `invalid_grant` answer is
     `ErrBadRefresh`, which is `auth` (sign in again).
   - `Verify(ctx, hc, base, access)` reads `/api/v4/user` and returns the user's ID and username. A refused token is `auth`.
3. **Scopes:** `read_api read_repository write_repository` (who you are, and git over HTTPS, read and write).
4. **The client ID is the shell's.** It is build configuration in the shell, passed on each call. The core has no
   default ID. An empty ID is `invalid`.
5. **The core keeps nothing.** The device code between start and poll is the shell's to keep for those minutes, as the
   fediverse verifier is (ADR 0050). The shell stores the token pair in its secrets store.
6. **Refresh rotates the pair.** GitLab invalidates the old refresh token when it answers, so the shell must save the new
   pair before it uses the new access token. The core returns both at once so that this is possible.
7. **Errors never carry the body**, which can hold tokens. They name the status only.
8. **Bridge calls** in `core/bridge/gitlab.go`:
   - `GitLabStartSignIn(clientID)` returns `wire.GitLabDevice`.
   - `GitLabPollSignIn(clientID, deviceCode)` returns `wire.GitLabPoll`: the status, and on `signedIn` the tokens, the
     username and the user ID (the core calls `Verify` at that point).
   - `GitLabRefreshSignIn(clientID, refresh)` returns `wire.GitLabPoll` with status `signedIn` and the new pair.
     The username is not reread on refresh.

## Consequences

- A shell can sign in to gitlab.com without pasting a token, and then use the token for git through the existing calls.
- Until someone registers the application on gitlab.com and the shell has its client ID, the sign-in cannot be started.
  Pasting a token still works, as before.
- The device flow needs GitLab's device grant to be enabled for the application. This is checked only against a test
  server here, not against the real gitlab.com.
- Not in this ADR: the repository picker (projects where the user has Developer access), the author's no-reply address,
  commit history, deploy status, and self-hosted GitLab or other hosts (each needs its own client ID).

## Verification

- `go test ./gitlab`: the form fields sent for each call, every poll status, a rotated refresh pair, a refused refresh
  as `auth`, a refused token on `Verify` as `auth`, and an error that does not carry the response body.
- `go test ./bridge -run GitLab`: the start, poll and refresh calls against a fake GitLab server, and the wire shapes.
