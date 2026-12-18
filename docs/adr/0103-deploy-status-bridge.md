# 0103: Deploy status bridge: a site's last build from its deploy host

- Status: accepted
- Date: 2026-12-18
- Deciders: Siddharth Mittal (chose option 2A in ADR 0102)
- Supersedes: none
- Related: ADR 0014 (deploy providers), ADR 0043 (stateless read API), ADR 0088 (build marker), ADR 0102 (site list,
  decision 2), ADR 0010 (bridge shapes), ADR 0011 (secrets stay in the shell).

## Context

The site list should show a red mark when a site's last deploy failed (ADR 0102). `core/deploy` already has read-only
providers for Vercel, Netlify and Cloudflare Pages, with `Builds(ctx, token, project, limit)`. No bridge function calls
them. The build marker (ADR 0088) reports whether the marker is on and whether the live site serves the new token, not
whether the host's build succeeded.

The shell stores the deploy host and project for each site, as it does the branch (ADR 0102). The host token is a
secret, so the shell passes it on each call and the core keeps nothing (ADR 0011, ADR 0043).

## Decision

1. We will add one bridge function, `DeployStatus(host, token, project, branch)`. It reads the 20 newest builds of one
   project on one host, with a single request, and returns the newest one made from `branch`, the site's publish
   branch, as `wire.DeployStatus`. Builds from other branches (previews) are skipped, so a failed preview does not
   mark the live site as failed.
2. `host` is a provider ID from `core/deploy` (`vercel`, `netlify` or `cloudflare-pages`). An unknown ID is an `invalid`
   error. An empty `project` or `branch` is an `invalid` error.
3. The call returns `Known: false` with a message ("No builds of <branch> yet.") when the host has no build of that
   branch in those 20. It is not an error.
4. The call runs when the shell fetches a site's status, not on every list load. The shell decides when, and the core
   does not cache or schedule.
5. Errors use the existing mapping in `bridge/reply.go` (provider errors are `repo.Error` values). The token never
   appears in an error message.
6. The deadline for the request is 30 seconds. A longer wait is an error.

## Consequences

- The shell gets the red mark for a failed deploy without a new store: the host and project are the only new per-site
  fields, and they are the shell's to save.
- Pressroom ties the status to the publish branch's commit and combines the git host's checks, the deploy host's check
  and the build marker, then stores it for the watcher. This decision reads only the deploy host's build list and keeps
  nothing. So a check is only as current as the last fetch, and it does not yet show git commit checks. Those can be
  added later as a second call without changing this one.
- A site with no host set shows no deploy status. The shell must not call the bridge for it.
- The core gains one wire type and one function. `pnpm core:gen` regenerates the Swift models. The exported gomobile
  name is `BridgeDeployStatus`.
- Hosts can change their API. A change shows as an error on that site's row, not as a wrong status.
- Revisit trigger: if several hosts need the same status across many sites on each refresh, a shared cache belongs in
  the shell, not the core.

## Shell side

- A site stores its `deployHost` (a `DeployHost` raw value) and `deployProject` in the site record and in the synced
  device state. Both are optional, so older records decode without them.
- The host token is a `GitCredential` in the credential store, under the key `deploy:<host>`. It syncs through iCloud
  Keychain like the git tokens, and it is never written to the device state file.
- Refresh with deploys (the Refresh button) asks each site with a host. The list's appear-time refresh reads overviews
  only. Each read has the same time limit as the overview reads.
- A failed last deploy on the publish branch marks the site red under "Needs attention".

## Alternatives considered

- **Infer the deploy from the build marker**: the marker shows the live site serves a new token, not that the host's
  build succeeded. Rejected: a failed build leaves the old token live.
- **Read every build**: more data than the list needs. A window of 20 finds the publish branch's newest build; the detail
  screen can ask for more later.
- **A core cache of last status**: the core would then keep state across calls (ADR 0043). Rejected: the shell keeps
  any cache.

## Verification

- `core/bridge/deploy_test.go` runs `DeployStatus` against an `httptest` server that stands in for Netlify and Vercel. It
  checks that a preview's failure is skipped, the mapping of success, failed and running builds, a branch or project
  with no build, an unknown host, an empty project or branch, and that a refused token does not appear in an error.
  Cloudflare Pages has no test server yet, so its mapping is covered only by the existing `core/deploy` tests.
- No test calls a real host. The opt-in `core/deploy/realhost_test.go` is the only real-host check and is unchanged.
- `pnpm core:gen:check` and `swiftc -parse` on the generated models.
