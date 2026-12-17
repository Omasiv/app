# 0014: Deploy hosts are read-only providers behind one interface

- Status: accepted (not yet verified against live accounts; see Verification)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0052 (Cloudflare Pages deploy host and provider seam), ADR 0012
  (opt-in real-host tests), ADR 0010 (typed errors), ADR 0011 (secrets in the shell)

## Context

A site is built by its host (Cloudflare Pages, Netlify, Vercel, and others), not by the app. The
app's job is to show whether the last publish built and deployed, and why it failed. The old app
did this for Cloudflare only, behind a provider interface, so a new host is one adapter. This
package takes that design and adds Netlify and Vercel.

## Decision

- `core/deploy` defines `Provider`: `Verify`, `Projects`, `Builds` and `Log`. It is read-only; the
  app never starts a build.
- Build status uses the shared vocabulary: stage (`queue`, `build`, `deploy`), status (`active`,
  `success`, `failure`, `canceled`) and trigger (`push`, `upload`, `hook`, `unknown`). Each adapter
  maps its host's states onto it.
- Errors use the core's codes: a refused token is `auth`, a missing project or build is
  `notFound`, and a failed call is `network`. A host with no build-log API returns
  `ErrLogsUnavailable`, and the shell says so rather than showing nothing.
- Tokens are held by the shell's `Secrets` (ADR 0011). The core never stores a token.
- Three adapters are added: **Netlify** (`netlify`), **Vercel** (`vercel`), and **Cloudflare** (`cloudflare-pages`,
  its existing ID). Cloudflare covers Pages projects and Workers (Workers Builds). Its project IDs carry the
  kind, account and project or tag, because the interface passes only an ID.
- Tests run against fake servers (ADR 0012). Real-host tests run only when a token is set in the
  environment: `DEPLOY_NETLIFY_TOKEN` and `DEPLOY_VERCEL_TOKEN`.

## Consequences

- A new host is one file and one line in the registry.
- Netlify logs are not shown in v1: no official endpoint was confirmed. Netlify's status and
  history still work.
- Vercel covers the token's personal scope only. Team projects need a team ID, which the
  `Provider` interface does not carry yet.

## Alternatives considered

- **Trigger builds from the app**: rejected for v1; it needs write scopes on every host and would
  duplicate what each host already does on push.
- **One generic webhook receiver**: rejected; it needs a server the app does not have.

## Verification

Checked against the reference pages, 2026-12-17:

- Vercel (confirmed against the OpenAPI spec in the `vercel/sdk` repository, 2026-12-17): `GET /v2/user`,
  `GET /v10/projects`, `GET /v7/deployments` and `GET /v3/deployments/{idOrUrl}/events`, with
  `Authorization: Bearer`. The deployment fields are
  `uid`, `url` (may be null while uploading), `created`, `state`, `readyState`
  (BLOCKED, BUILDING, CANCELED, DELETED, ERROR, INITIALIZING, QUEUED, READY), `source`, and
  `gitSource.ref` and `gitSource.sha`. Build logs are `GET /v3/deployments/{idOrUrl}/events` with
  `limit=-1`; the text is `payload.text`. The schema has no commit message field, so Message is
  empty for Vercel.
- Netlify (confirmed against the official Go client, `github.com/netlify/open-api/v3` v3.1.1):
  `GET /user`, `GET /sites`, `GET /sites/{site_id}/deploys`, the `Bearer` header, and the deploy fields
  `branch`, `commit_ref`, `title`, `ssl_url`, `deploy_ssl_url`, `state`, `error_message`, `created_at`.
  The only build-log path is `POST /builds/{build_id}/log`, a write, so no build-log read is used.

Not yet verified, to check with a real token before release:

- Netlify: the deploy state values (`ready`, `building`, `processing`, `enqueued`, `error`, and others), which
  the spec does not enumerate. The official Go client was not imported: it would add 51 packages to
  the core, including the MongoDB BSON driver, for three calls.
- Vercel: the live response shapes, which the spec documents but no account has yet confirmed, and the
  pagination of `/v10/projects` (the adapter reads only the first page).

Run `DEPLOY_NETLIFY_TOKEN=... DEPLOY_VERCEL_TOKEN=... go test ./deploy -run RealHost -v` to check.
