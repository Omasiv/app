# 0010: GitHub sign-in with the device flow

- Status: accepted (2026-11-16)

## Decision

**Sign-in to GitHub uses a GitHub App and the device flow.** The app shows a short code, the user types it at `https://github.com/login/device`, and the app receives a user token. The device flow needs only the app's client ID. GitHub advises against the device flow outside constrained environments and prefers the browser redirect flow, but that flow needs the client secret, which a shipped app with no backend cannot keep (feasibility 3g). No client secret exists anywhere in this project.

**The client ID is build configuration.** `core/` never names one: the shell passes `api.Options{GitHub: hosts.GitHubConfig{ClientID}}`. `desktop/main.go` holds the development app's ID as a variable that a release build replaces with `-ldflags -X main.githubClientID=...`. A stable app will be a second registration under the final product name; a GitHub App has no modes of its own. With no client ID, sign-in is off and everything else works.

**The GitHub client lives in `core/hosts`** (`GitHubClient`): start, poll once, refresh, and "who am I". The HTTP client, URLs and host are passed in. Answers are read up to 64 KiB. Errors never quote GitHub's answer beyond an error code of the expected shape and a 200-byte description, and the secrets that were sent are removed from both, because a server or proxy may echo a request. Redirects are never followed (a redirect would re-send the device code or refresh token in the body to another host); a 3xx is an error.

**Accounts have a sign-in kind.** `Account.Auth` is `token` (entered by hand, ADR 0009; also the meaning of a missing value in older files) or `github-app`. A `github-app` account records the GitHub login as `Username` and GitHub's numeric user ID as `RemoteID`, since logins can be renamed. Its git user name is always `x-access-token`, never the login. Its token cannot be set by hand (`ErrManagedToken`).

**The tokens of a `github-app` account are one keychain value**: JSON with the access token, the refresh token and when each expires, under the account's usual key. The pair therefore always changes in a single write.

**A token is refreshed just before use.** GitHub's access tokens last 8 hours and refresh tokens 6 months. The credentials callback of ADR 0009 refreshes an access token that is within 5 minutes of expiry, saves the new pair, then hands it to git. Rules:

- Only one refresh runs per account at a time (a lock per account); a caller that waited reads the pair the first one saved. GitHub kills a pair the moment it is refreshed, so two refreshes at once would leave one with dead tokens.
- The new pair is saved before it is used. If the save fails, the operation fails with the keychain's error and no git request is made.
- A refresh token that GitHub rejects, or that is past its own expiry, is `ErrAuth` ("sign in again") with no git request.
- A network or server failure during a refresh is that failure, not `ErrAuth`, and the stored pair is left untouched so the next attempt can still refresh.
- A refresh is not cancelled with the operation that started it (it is bounded by the HTTP timeout instead): once GitHub has answered, the old pair is dead, so the answer must still be read and saved.
- `RemoveAccount` waits for a refresh of the same account to finish, so a refresh can never write tokens for an account that has been removed.
- An app with token expiry switched off issues tokens with no expiry; those are stored and never refreshed.

**Sign-in across the bridge is start, wait, cancel.** `StartSignIn` returns the user code, the page to open and when the code expires. `WaitSignIn` blocks until the user finishes and returns the account. It waits one interval before every poll (the first included), raises the interval when GitHub says `slow_down`, keeps going through network failures, and ends with `ErrSignInExpired`, `ErrSignInDenied`, `ErrSignInCancelled` or the caller's context error. `CancelSignIn` stops it from another call. The device code never leaves the core. Sign-ins are held in memory only, at most 8 at once.

**Signing in again updates the account.** `StartSignInRequest.AccountID` names an existing `github-app` account; the finished sign-in replaces its tokens, so its sites keep working without being re-added. It is refused with `ErrAccountMismatch` if a different GitHub user approves. A renamed login is accepted and recorded.

## Repositories (added 2026-11-16)

**The repositories offered are those the app's installations reach.** `ListRepositories(accountID)` lists the installations a user token can see (`GET /user/installations`) and each one's repositories (`GET /user/installations/{id}/repositories`). A user token reaches only what the user can access, the app may access, and where the app is installed. Rules:

- 100 per page; the `Link` header's `rel="next"` is followed only on the API's own scheme and host, so the token never goes elsewhere. List pages are read up to 8 MiB. An empty page that still links to another ends the listing with an error.
- GitHub lets a user token read a public repository the app is not installed on (seen in the real-host run, 2026-11-16): `RemoteInfo` succeeded. Reading works there but publishing would not, so for a GitHub sign-in account `RemoteInfo` and `AddSite` also check the owner's installation when git succeeds, and refuse a repository the app is provably not on with `ErrAppNotInstalled` ("…so changes could not be published; install it at <link>, or add the site without an account to read it only"). `AddSite` checks after cloning, so a missing repository is still told apart, and deletes the clone it refuses. Any doubt (a failed or cut-short listing) lets the repository through.
- At most 100 installations and 1 000 repositories; beyond that the list says `truncated`.
- A repository in two installations is listed once (by GitHub's repository ID); the list is sorted by `owner/name` ignoring case. Archived repositories and ones the user cannot push to are listed, marked as such. `added` marks repositories a site already uses.
- Token accounts (ADR 0009) do not list repositories; their URL is typed in.
- The request asks for API version `2022-11-28`. GitHub's docs name `2026-03-10` as current; moving is one constant.

**The install link is build configuration.** A user token cannot look up its own app's slug until the app is installed somewhere, so `hosts.GitHubConfig.AppSlug` is set by the shell next to the client ID (`-ldflags -X main.githubAppSlug=...`). The link is `https://github.com/apps/<slug>/installations/new`.

**A repository the app cannot reach is explained.** When `RemoteInfo`, `AddSite` or `Sync` with a GitHub sign-in account is refused (`ErrAuth`) or told the repository does not exist (`gitsync.ErrRepoNotFound`, new), only the URL owner's installation is checked: no installation on that owner, or an installation of selected repositories whose full list lacks this one, gives `ErrAppNotInstalled`. An installation on all of the owner's repositories, a list cut short, or any failure to check returns the original error. The message reads, "<owner/repo> was not found, or the GitHub App is not installed on it; install it at <link>". GitHub answers both cases the same way, so the message names both. It still matches the original error (`ErrAuth` only if git refused the token). If the listing itself fails, the original error is returned.

**One account per GitHub user.** A sign-in that names no account but comes from a GitHub user who already has a sign-in account on that host updates it.

**Abandoned sign-ins make room.** When 8 sign-ins are in progress, the oldest one nobody is waiting for is dropped; only 8 being waited for refuse a new one.

## Consequences

- If the keychain write after a refresh fails, or GitHub's answer to a refresh is lost on the network, the new pair is lost and the old one is already dead: the user must sign in again. Without a backend there is no way around this.
- Only `github.com` signs in this way. `hosts.GitHubConfig.Host` exists so GitHub Enterprise Server can be added; nothing uses it for that yet.
- Installations and repositories are not listed yet. If the GitHub App is not installed on a repository, a clone fails with the host's own error rather than an explanation.
- A sign-in in progress is lost when the app restarts; the user starts again.
- `api.New` now takes `Options`. Shells that do not offer GitHub sign-in pass `api.Options{}`.
- The flow is tested against an in-process stand-in for GitHub (`core/internal/fakegithub`) written from GitHub's documentation as read on 2026-11-16. The real host is checked by an opt-in test, `TestRealGitHubSignIn`, which needs a person at a browser. It passed on 2026-11-16 against the development app (sign-in, `RemoteInfo`, clone and sync of a private repository), which confirms `x-access-token` as the git user name for a user token; GitHub's documentation does not state it.
- GitHub's documentation calls expiring user tokens "an optional feature ... subject to change". The stored format has explicit expiry times, so a change in lifetimes needs no migration.
