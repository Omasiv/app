# 0009: Accounts and credentials

- Status: accepted (2026-11-16, revised the same day after review)

## Decision

**An account is a saved sign-in for one git host.** `api.Account` holds an ID, the host (lower-case, with the port unless it is 443), the host kind, an optional user name, a label and a creation time. It has no token field. Accounts are saved in `<dataDir>/accounts.json` with the same atomic write as `sites.json`. The token is stored only in the `secrets.Store` the shell passes to `api.New`, under the key `account:<id>`. On desktop that store is the OS keychain (`desktop/platform`, `github.com/zalando/go-keyring`). A token is never returned by any call and never written to `accounts.json`, `sites.json`, the clone's config, a log or an error message.

**gitsync asks for the credential at every network operation.** `gitsync.Options.Credentials` is a `func(ctx) (Credential, error)`. Clone, fetch, the single-object fetch, the draft-base fetch, the push and `ListRemote` each call it once and use the result for that operation only. Nothing is cached, so a token replaced with `SetAccountToken` is used at the next operation without reopening the site. `nil`, or a zero `Credential`, means anonymous. An error from the callback stops the operation; it is never retried anonymously.

**The credential is HTTP basic auth, sent to the repository's own origin only.** gitsync passes it with go-git's `client.WithHTTPAuth`, which withholds it from a redirect to another origin. When that happens and the other host refuses the request, the error is `gitsync.ErrRedirected`, not `ErrAuth`: the repository has moved, and entering the token again would not help.

**The user name sent with a token depends on the host kind** (`core/hosts`): GitHub `x-access-token`, GitLab `oauth2`, Bitbucket `x-bitbucket-api-token-auth`, Gitea and generic hosts `git`. An account's own user name, when set, replaces the convention. The kind is detected for `github.com`, `gitlab.com`, `bitbucket.org` and `codeberg.org` by exact name; any other host is generic unless the caller states its kind. The Bitbucket name has not been verified against a live Bitbucket account.

**An account may only be used with an HTTPS URL on its own host and port.** The account's host is taken from what the user typed: a URL's own default port (`:443`, or `:80` for http) and the port of an ssh or git URL are dropped, since the account is used over https. Plain HTTP is allowed to a loopback address only. An SSH, scp-style, `git://`, file or local-path URL with an account is refused with `ErrAccountMismatch` before any network call. This is what keeps a token from reaching another server or travelling in clear text.

**A site names its account.** `SiteSummary.AccountID` is `""` for a site with no sign-in; `AddSite` takes the account ID. `sites.json` stays at version 1: a site with no account is saved exactly as before.

**A token is checked over git, not a host API.** `RemoteInfo(repoURL, accountID)` lists the repository's branches and default branch without cloning (`gitsync.ListRemote`). It works the same on every host, and it is what a branch picker will show.

**The credential is removed from error text.** go-git quotes the server's response in its errors, and a server or proxy may echo the request. gitsync replaces the password and its basic-auth form with `[removed]` in the message of every network error from an operation that used a credential; `errors.Is` still sees the original chain.

**Failures are told apart.** A 401 or 403 from the host is `gitsync.ErrAuth`, and `core/api` returns it also wrapped as `api.ErrAuth`. An account with no stored token, or a site whose account no longer exists, is `api.ErrAuth` with no request made. A secrets store that fails (a locked keychain) returns that failure and is not `ErrAuth`.

**An account in use cannot be removed** (`ErrAccountInUse`). `RemoveAccount` deletes the secret before the account, so a keychain failure leaves the account listed.

## Consequences

- Device flows (GitHub App, GitLab) only have to obtain a token and save an account. They will add what tokens entered by hand do not have: an expiry, a refresh token, and refreshing before a network operation. The credentials callback is the place for that refresh.
- There is no `auth.expired` event yet. Callers see `ErrAuth` from `Sync`, `AddSite` and `RemoteInfo`; error kinds still reach the UI as messages only.
- A token is sent to any repository path on its host. An account is not scoped to one repository or owner.
- Tokens must be printable ASCII with no spaces, at most 4096 bytes. A host that issues other tokens would need this loosened.
- Repositories cannot be listed yet; the user pastes a URL.
- SSH remotes work only where no credential is needed from the app; SSH keys are not handled.
- Removing a site is not built, so an account that a site uses cannot be removed for now.
- The secrets store is called while the service lock is held. A keychain that prompts or is slow delays other API calls for that long.
- `core/internal/testgit` can demand basic auth (`RequireAuth`), so all of this is tested without the network. Nothing has been run against a real host yet.
