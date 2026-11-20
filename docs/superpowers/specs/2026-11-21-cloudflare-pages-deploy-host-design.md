# Cloudflare Pages deploy host: design

Status: approved by the user (2026-11-21). Decision record: ADR 0052.

## Intent
Show a fresh publish status and build logs for sites deployed on Cloudflare Pages, including builds that no GitHub or GitLab status reports (direct uploads, builds started elsewhere, sites on other git hosts). Cloudflare's API is the source.

## Goals
- Connect once per device (API token with Pages read access, in the keychain), pick the Pages project per site (stored on this device).
- Add a "Cloudflare Pages" check to the deploy panel, matched to the publish by commit hash, falling back to the newest direct upload.
- Show the tail of a deploy's build log, with a link to the full log.

## Non-goals
Retry, rollback, previews, other hosts (the interface leaves room), writing to Cloudflare.

## Approaches
1. One adapter per host behind a small interface (chosen).
2. A generic polling layer (rejected: cannot read logs).
3. Previews first (rejected: not the need).

## API (verified in Cloudflare's reference)
- `GET /accounts`; `GET /accounts/{id}/pages/projects`
- `GET /accounts/{id}/pages/projects/{name}/deployments` (`latest_stage.status`: idle, active, success, failure, canceled; `deployment_trigger.type` and `.metadata.commit_hash`)
- `GET /accounts/{id}/pages/projects/{name}/deployments/{deployment}/history/logs` (`result.data[]{line, ts}`, `total`)
- Token permission: Pages Read (or Write).

## Left to the builder
Log tail length, polling interval (reuses the deploy panel's), exact wording.
