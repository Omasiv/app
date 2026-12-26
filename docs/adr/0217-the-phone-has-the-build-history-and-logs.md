# 0217: The phone has the build history, with a build's log in a sheet

- Status: accepted
- Date: 2026-12-26
- Deciders: Siddharth Mittal
- Supersedes: the part of 0191 that keeps only the newest build's status on the phone and the Duo
- Related: 0103, 0130, 0191, 0214; Pressroom `mobile/app/(tabs)/sites/[siteId]/deploys/index.tsx`, `deploys/log.tsx`

## Context

On the Mac and the iPad, Deploys lists the host's builds and opens a build's log beside them (ADR 0191). The phone and
the Duo showed one thing, the newest build of the publish branch, with no log. Pressroom's phone lists the builds and
opens a log in a sheet over them.

## Decision

On the iPhone and every Duo posture:

1. **Deploys is the same page as on the Mac and the iPad**: the host and project, then the builds, newest first, read
   again every 15 seconds while one runs.
2. **A build's row is stacked**: its state and how long ago, its commit message, then its detail line.
3. **A build opens its log in a sheet** (`formSheet`), at half height and draggable to full. It has what the pane has: the
   build, a link to it on the host, Jump to error, Wrap lines and Copy log.
4. The page keeps the width the site's other two tabs have (ADR 0214).

## Consequences

- One Deploys page for every target; the phone's own goes. The status check and the overview still read the newest build.
- The list has every branch's builds, not only the publish branch's; the row names the branch.
- Revisit trigger: long logs read badly on a phone even when wrapped.

## Alternatives considered

- **A pushed page for the log**: the sheet keeps the builds in sight, and is what Pressroom does.

## Verification

`DeployHistoryTests` (states, titles and the first error), the OmasivUI tests, and the iOS and Mac builds. The user checks
the list and a log on the iPhone and the Duo.
