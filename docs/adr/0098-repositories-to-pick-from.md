# 0098: Repositories to pick from after sign-in

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0096 (GitHub sign-in, which deferred installations), ADR 0082 (GitLab sign-in), ADR 0097 (first screens),
  ADR 0011 (tokens stay in the shell), ADR 0003 (git over HTTPS with any host).
- Reference: pressroom `core/hosts/github.go` (`Installations`, `InstallationRepos`), `core/hosts/gitlab.go` (`Projects`),
  `core/api/api_repos_gitlab.go`.

## Context

After a sign-in, the add-site screen should show the repositories the user can add, in a menu, rather than asking for an
address. The core can already sign in, but it cannot list repositories. ADR 0096 left out GitHub App installations; this
ADR adds them, and adds the GitLab project list.

GitHub App user tokens reach only the repositories where the app is installed. A user with no installation sees an empty
list and a link to install the app. GitLab tokens reach every project the user can access, so no install step applies.

## Decision

1. **Wire type `RepoChoice`** with `fullName`, `cloneURL`, `htmlURL`, `defaultBranch`, `private`, `archived` and `canPush`.
   **Wire type `RepoList`** with `repositories`, `truncated`, and `installURL`. `installURL` is set only for GitHub when
   the user has no installation of the app, and is "" otherwise.
2. **`core/github.Repositories(ctx, hc, api, base, token, appSlug, limit)`** lists the user's installations (`GET
   /user/installations`), then each installation's repositories (`GET /user/installations/{id}/repositories`). Both are
   paged at 100 and bounded. Repositories are de-duplicated by full name and sorted case-insensitively. `installURL` is
   `base/apps/<slug>/installations/new` when there is no installation and the slug is set.
3. **`core/gitlab.Projects(ctx, hc, base, token, limit)`** lists projects with `membership=true` and `min_access_level=30`
   (Developer or more), ordered by last activity, paged at 100 and bounded.
4. **Bridge calls** `GitHubRepositories(token, appSlug)` and `GitLabRepositories(token)` return `RepoList`. Tokens are
   passed on each call; the core keeps none.
5. **Limits:** 200 repositories per list. Over the limit, `truncated` is true and the shell says so.
6. **Errors:** a refused token is `auth`. A network failure is `network`. A missing or bad app slug is not an error; the
   install link is simply empty.

## Consequences

- The shell can show a menu of repositories after either sign-in, and it needs no address typing in the common case.
- A GitHub user who has not installed the app sees the install link. Installing the app is a step outside Omasiv.
- Live address (the public URL of the deployed site) is not in the core. It is a site setting in the shell, saved with
  the site (ADR 0097), and it is validated there as an http or https address.

## Verification

- `core/github/repos_test.go`: installations and their repositories across pages, de-duplication, the sort, push flags, the
  install link when there is none, and the refused token. All run against `httptest`.
- `core/gitlab/projects_test.go`: the query (membership, access level, paging), the mapping, and the refused token.
- `core/bridge/repos_test.go`: both bridge calls, reply codes and the wire shape.
