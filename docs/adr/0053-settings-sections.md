# 0053: Settings sections regrouped

Status: accepted (2026-11-21). M6.

## Context
The site's Settings > Site tab had grown into a grab bag: repository, git identity, deploy host (token and project), deploy check (live address and build marker), media storage binding, atproto publishing and removing the site. Media binding duplicated the Media tab's purpose, the per-site "how saves are kept" lived in the app-wide Sync & offline section, and the site's settings page also showed two account sections (atproto identities, sync).

## Decision
Tabs by what they are about (`ui/app/src/settings/settingsTabs.ts`):
- **Accounts** (account-wide, one scrolling page): Git hosts, Git identities, Object storage, atproto, **Deploy hosts** (new: connect a hosting provider with a read-only token), Library, Reader.
- **App** (this device): Appearance, Keyboard, Sync & offline (the background cadence only).
- **Site** (the open site): **General** (was "Site": repository, git identity, **live site address**, **how saves are kept**, remove), Collections, **Media** (sources, plus the storage chosen for each S3 target), **Deploy** (hosting project link, build marker), **Publishing** (publish to atproto; newsletters would go here), Feed, SEO.

Principle: credentials and connections that belong to the person are accounts; choices about one site are site settings, and a site binds to an account the way object storage already worked. `/settings/site` is now `/settings/general`; new addresses: `deploy-hosts`, `deploy`, `publishing`. `GetDeployHost("")` lists hosts without a site, for the account page. Components: `DeployHostAccounts`, `DeployHost` (link only), `LiveAddress`, `BuildMarkerCard` (`DeployCheck.tsx`), `SaveHistory`, `MediaBindings`.

## Not done
No data moved: all settings keep their storage (device-local or `pressroom.yml`), only where they are shown changed.
