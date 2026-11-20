# 0051: GitLab sign-in (gitlab.com)

- Status: accepted (2026-11-21)

## Context
Sign-in was GitHub-only (ADR 0010). Other hosts worked with a pasted token (ADR 0009) but had no repository picker, no refreshed tokens and no one-click first run. Scope here: gitlab.com only, chosen by the user. Gitea, Forgejo and self-hosted GitLab are not covered (they need a client ID per instance).

## Decision
- **Device flow, no secret.** GitLab supports the OAuth device authorization grant, so the flow mirrors GitHub's: `POST /oauth/authorize_device`, poll `POST /oauth/token`, refresh with `grant_type=refresh_token`. `core/hosts/gitlab.go` (`GitLabClient`) reuses the GitHub client's transport (form posts, bounded reads, no redirects, secrets scrubbed from errors) and the same OAuth error mapping. GitLab reports a used or revoked refresh token as `invalid_grant`, which becomes `ErrBadRefresh`. `APIError` names its host.
- **Scopes:** `read_api read_repository write_repository` (who you are, your projects, git over HTTPS).
- **The client ID is build configuration**, like GitHub's: `desktop/main.go` `gitlabClientID` (empty by default = GitLab sign-in off, tokens still work), set with `-ldflags "-X main.gitlabClientID=..."`. Register the application at gitlab.com > Preferences > Applications as **not confidential** with the scopes above. Nothing is shipped yet: **someone has to register that application and set the ID**.
- **Accounts:** new `Account.Auth` kind `gitlab-oauth` (`Kind` gitlab). `AuthKind.managed()` covers both sign-in kinds: the keychain holds the token pair as JSON, `freshToken` refreshes it before use under the same per-account lock (GitLab rotates the refresh token too, so the pair is saved before it is used). GitLab's refresh tokens do not expire on their own, so no refresh expiry is stored. Git gets username `oauth2` and the token. The commit author is `<id>-<username>@users.noreply.gitlab.com`.
- **One sign-in path:** `StartSignIn`/`WaitSignIn` pick the client by host through a small `deviceHost` interface (github.com, gitlab.com); anything else is `ErrNotImplemented` as before. Signing in again as the same GitLab user updates that account.
- **Repositories:** `ListRepositories` for a GitLab account lists the projects where the user has at least Developer access (`GET /projects?membership=true&min_access_level=30`), paged, up to 1000. There are no installations, so there is no "install the app" step and `installUrl` is empty.
- **UI:** the add-site welcome offers Continue with GitHub and Continue with GitLab; the repository step names the host; Settings > Git host accounts has "+ Add GitLab account".

## Deploy status and history (added 2026-11-21)
- **History** (`EntryHistory`): `GitLabClient.Commits` lists the commits that changed the entry's file (`GET /projects/:id/repository/commits?ref_name&path`). The project is addressed by its URL-encoded full path, so nested groups work. GitLab gives no login or avatar for an author, so rows show the name only. Old versions and restore use git (`FetchFile`), as for GitHub.
- **Deploy status** (`DeployStatus`): `GitLabClient.Checks` reads the commit's statuses (`.../repository/commits/:sha/statuses`), which hold the pipeline's jobs (GitLab Pages shows as the `pages` job) and statuses other services post. `failed` is failure; `created`, `pending`, `running` and the like are pending; canceled, skipped and manual are neutral. No separate permission is needed, so `denied` is empty. The commit link is `https://gitlab.com/<project>/-/commit/<sha>`.
- `githubSite` now covers both hosts (a `gitlab` flag and the full project path); `hostErrFor` words refusals for the named host; `ErrNoHostAPI` reads "this needs a site on GitHub or GitLab for now". The build marker is still combined with the host's checks (ADR 0050).

## Not done
- Gitea, Forgejo, Codeberg and self-hosted GitLab (need a client ID per instance, or a localhost authorization-code flow).
- Checked only against a fake GitLab server in tests, never the real gitlab.com.
