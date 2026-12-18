# 0096: GitHub sign-in (github.com)

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0082 (GitLab sign-in: the same shape), ADR 0011 (secrets live in the shell's store), ADR 0003 (git over
  HTTPS works with any host, so sign-in only supplies a token), ADR 0010 (basic types at the bridge).
- Reference: pressroom `core/hosts/github.go` (the device flow and refresh, ported here without installations).

## Context

The shell already holds the public client ID for a GitHub App (`SignInConfig.githubClientID`), but the core cannot
sign in to GitHub. A user can paste a token, but that is not sign-in. This ADR adds GitHub's device flow, the same
way ADR 0082 added GitLab's, so the shell can sign in with a code the user types on GitHub's page.

GitHub Apps issue user tokens that expire (access about 8 hours, refresh about 6 months), so refresh is part of sign-in.

Out of scope: listing the app's installations and the repositories the user can reach through them. A GitHub App token
can read only the repositories where the app is installed. That needs its own ADR.

## Decision

1. **Device flow, no client secret.** `POST /login/device/code` gives the codes. `POST /login/oauth/access_token` with the
   device grant is polled until the user finishes.
2. **Package `core/github`** holds the protocol with the standard library only. It mirrors `core/gitlab`:
   - `StartDevice(ctx, hc, base, clientID)` returns `Device`.
   - `PollDevice(ctx, hc, base, clientID, deviceCode)` returns a status: `pending`, `slowDown`, `denied`, `expired` or
     `signedIn`. Only `signedIn` carries `Tokens`. `slowDown` carries the new interval in seconds.
   - `Refresh(ctx, hc, base, clientID, refresh)` trades a refresh token for a new pair. GitHub kills the old pair when it
     answers, so the shell must save the new pair before it uses it. A refresh token GitHub refuses is `auth`.
   - `Verify(ctx, hc, api, access)` returns the account the token belongs to (`login` and `id`). A refused token is `auth`.
   - The default origins are `https://github.com` and `https://api.github.com`. Tests replace them.
3. **Bridge calls** `GitHubStartSignIn`, `GitHubPollSignIn` and `GitHubRefreshSignIn` take the client ID on every call.
   Wire types are `GitHubDevice` and `GitHubPoll`. The shell keeps the device code and the tokens; the core keeps neither.
4. **No redirects are followed**, so a device code or refresh token cannot be re-sent to another host. Error text never
   carries the body, because it can hold tokens. Unknown OAuth error codes are reported as `unknown`.
5. **Errors:** no client ID is `invalid`. A client ID GitHub does not know, or a disabled device flow, is `invalid`.
   A refused token or refresh is `auth`. A network failure is `network`.

## Consequences

- The shell can offer GitHub sign-in with the same screens as GitLab.
- The shell must refresh a token before it expires, using `GitHubRefreshSignIn`, and save the pair it gets back.
- Repository access still depends on where the GitHub App is installed. Without installation support, a signed-in
  account may see fewer repositories than the user expects. The follow-up ADR covers this.

## Verification

- `core/github/github_test.go`: start, poll through pending, slowDown, denied, expired and signedIn, refresh, the
  refused refresh, the refused token, redirects not followed, and no client ID. All run against `httptest`.
- `core/bridge/github_test.go`: the three bridge calls, with the same test-server approach as `gitlab_test.go`.
