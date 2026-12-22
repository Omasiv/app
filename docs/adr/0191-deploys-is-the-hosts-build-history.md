# 0191: Deploys is the host's build history, with each build's log

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("the timeline like history we have in Pressroom"; the log beside the list)
- Supersedes: none (widens ADR 0103's single status on the Deploys page; the overview and the status check keep it)
- Related: 0103, 0126, 0190; Pressroom ADR 0052, `ui/app/src/deploys/Deploys.tsx`, `LogView.tsx`, `logSyntax.ts`

## Context

The Deploys page showed one thing: the newest build of the publish branch (ADR 0103). Pressroom's Deploys page listed
the hosting project's recent builds, whoever started them, newest first, and opened a build's log beside the list. The
core's `deploy` package already lists a project's builds and reads a build's log for Cloudflare and Vercel (Netlify's
API gives no logs); only the bridge did not expose them.

## Decision

1. **Bridge.** `DeployBuilds(host, token, project, limit)` returns the project's newest builds, newest first, as
   `[]wire.DeployBuild` (id, created, trigger, branch, commit, message, stage, status, address), every branch included.
   `DeployLog(host, token, project, build, tail)` returns a `wire.DeployLog`: the last `tail` lines, the total, and
   `available` false, not an error, for a host that gives no logs. The token is passed on each call, as for the status.
2. **Page (Mac and iPad).** Deploys is the site pages' grouped form (ADR 0190): the project and the host at the top,
   then the builds, each with its state as Pressroom named it (Live, Failed, Building, Stopped), its commit message, and
   its detail line (stage, trigger, branch, short commit, time ago). While a build is running the page reads the list
   again every 15 seconds.
3. **Log beside the list.** Clicking a build opens its log in a pane to the right of the list: the build's state and
   message, a link to it on the host, Jump to error (the first line that reads as an error), Wrap lines and Copy log,
   then the numbered lines. A running build's log is read again with the list. Close puts the list back to full width.

The phone keeps the newest build's status.

## Consequences

- A failed build is a click from its log, without the host's dashboard.
- Netlify builds have no log pane content beyond saying the host gives none, and a link to the build.
- Revisit when the core can watch a running build itself (Pressroom's deploy watch) instead of the page asking.

## Alternatives considered

- **A pushed page for the log:** loses the list while reading a log.
- **The log in the inspector column:** too narrow for build output.

## Verification

`TestDeployBuildsListsEveryBranchNewestFirst`, `TestDeployLogReadsTheTailAndSaysWhenAHostHasNone` (core/bridge);
`DeployHistoryTests` (OmasivUI) for the state words and the first error line.
