# 0052: Cloudflare Pages deploy host

Status: accepted (2026-11-21). Design: `docs/superpowers/specs/2026-11-21-cloudflare-pages-deploy-host-design.md`. M6.

## Context
Commit statuses (ADR 0020) only exist for GitHub and GitLab, and only when the host posts them. A build started elsewhere, a direct upload, or a site on another git host shows nothing, and a failed build shows no reason.

## Decision
- `core/hosts.CloudflareClient` reads Pages: accounts, projects, deployments and build logs (`/history/logs`). Read-only; the token needs Pages: Read.
- One token per device in the keychain (`deployhost:cloudflare-pages`), checked on save. The project link (`SiteSummary.deployHost`) is per site and device-local, never committed.
- `DeployStatus` adds a "Cloudflare Pages" check beside GitHub/GitLab checks and the build marker; the worst state wins. A deployment is matched by commit hash; a direct upload has none, so the newest production upload within 3 hours after the commit counts. No match: pending for a day, then nothing.
- `DeployLog(siteID, deploymentID)` returns the last 200 lines. The UI shows "Show build log" for a check that has a `logsId` and isn't successful.
- API: `GetDeployHost`, `SaveDeployHostToken`, `ListDeployHostProjects`, `LinkDeployHost`, `UnlinkDeployHost`, `DeployLog`. UI: Settings > Site > Deploy host.

## Workers Builds (added 2026-11-21)
Sites served as Workers static assets are built by Workers Builds, not Pages. A link has a `kind` ("pages" or "worker") and, for a Worker, its tag. `ListDeployHostProjects` also lists Worker scripts (`/workers/scripts`; skipped silently if the token can't read them). Status reads `/accounts/{id}/builds/workers/{tag}/builds` (matched by `build_trigger_metadata.commit_hash`), logs `/accounts/{id}/builds/builds/{uuid}/logs`, parsed tolerantly because the docs don't show the shape. The token also needs Workers Scripts: Read and Workers Builds Configuration: Read. Unverified against a real account: the script `tag` field (falls back to the script name) and the log shape.

## Deploys page (added 2026-11-21)
A site screen at `/sites/:id/deploys` (sidebar "Deploys", palette "Deploys") lists the linked project's newest builds whoever started them (`GetDeployHistory`: message, push/direct upload/deploy hook, branch, commit, state), refreshes every 15 s while one is running, and opens a build's log on click (`DeployLog`). Not linked: it says so and links to Settings > Site. Settings keeps only the connection.

## Status on Home and the Overview (added 2026-11-21)
The saved deploy status (the Home "Deploy failed" pill, the Overview Deploy tile) used to change only when an entry's deploy panel asked. `RefreshDeployStatus(siteID)` ("" = every site with a hosting project) runs `DeployStatus` for the published tip, which stores the snapshot. Home and the Overview call it when they open and after each sync, and every 20 s while a build is pending (`useDeployRefresh`), then read their data again. Sites without a hosting project are skipped, so GitHub-only sites cost no extra API calls.

## Deploys layout (2026-11-21)
Follows the Deploys boards. The page itself doesn't scroll: the builds list scrolls, and the selected build's log opens in a pane beside it (list left, log right, the log filling the pane's height) instead of expanding inline, so there is no nested scrolling. Under 900 px the pane replaces the list, with a "← Builds" button. The log has line numbers, wrap, copy, jump to the first error and syntax highlighting (`logSyntax.ts`).

## Provider interface (2026-11-21)
Everything host-specific sits behind `deployProvider` (`core/api/deploy_provider.go`): `Verify`, `Accounts`, `Projects`, `Normalize`, `Builds`, `Log`, `CheckName`, `Label`, `URL`, `Err`, plus the texts the settings form shows (`TokenHelp`, `AccountLabel`, `AccountHelp`). Builds come back as `hosts.DeployBuild` with normalised `Stage` (queue, start-up, clone, build, deploy), `Status` (active, success, failure, canceled) and `Trigger` (push, upload, hook); "live" means Stage deploy with Status success. The status check, the Deploys page, Home/Overview refresh and the settings form are host-neutral; tokens are saved per host (`deployhost:<id>`, `deployhost:<id>:account`) and a link names its host. `Cloudflare` is the only provider; its ID stays `cloudflare-pages` so saved links and tokens keep working. **Adding a host** = an adapter file in `core/hosts` (client), a `deployProvider` implementation, and one entry in `newDeployProviders`; `TestAnotherDeployHostNeedsOnlyAnAdapter` shows the seam with a stub. The API changed with it: `GetDeployHost` returns the list of hosts, `SaveDeployHostToken(host, token, account)`, `ListDeployHostProjects(host)`, `DeployHistory` carries `hostName` and `label`.

## Not done
Retry, rollback, previews, other hosts (Netlify, Vercel), live-follow of a running log. Not tried against real Cloudflare: the log response shape is from the API reference.

## Amendment (2026-11-23): several tokens per host

A host can have several saved tokens (`deploy-connections.json` lists each with the accounts it
reads; the token is in the keychain as `deployhost:<host>:<id>`). A site's link (still per device)
names its account ID, and reads through the token that covers it, or the host's only token. A new
token that reads the same accounts as a saved one replaces it; otherwise it is added. Project
lists cover every token. A token a site reads through alone can't be removed.
