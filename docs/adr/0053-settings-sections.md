# 0053: Settings sections regrouped

Status: accepted (2026-11-21). M6.

## Context
The site's Settings > Site tab had grown into a grab bag: repository, git identity, deploy host (token and project), deploy check (live address and build marker), media storage binding, atproto publishing and removing the site. Media binding duplicated the Media tab's purpose, the per-site "how saves are kept" lived in the app-wide Sync & offline section, and the site's settings page also showed two account sections (atproto identities, sync).

## Decision
Tabs by what they are about (`ui/app/src/settings/settingsTabs.ts`):
- **Accounts** (sidebar group "Accounts"; each tab is a page that stacks related sections, no second tab strip): **Git** (host accounts, identities), **Services** (object storage, atproto, **deploy hosts**: connect a hosting provider with a read-only token), **Library & Reader** (the two repositories).
- **App** (this device): **Preferences** (theme, keyboard, sync cadence and the offline note).
- **Site** (the open site, tab strip in the header): **General** (was "Site": repository, git identity, **live site address**, **how saves are kept**, remove), Collections, **Media** (sources, plus the storage chosen for each S3 target), **Deploy** (hosting project link, build marker), **Open web** (was "Publishing", ADR 0055: **Publish**, which is Standard.site documents and the link to the publication, and **Cross-post**, which is Bluesky and the fediverse; each destination is a one-line row that unfolds its settings, one open at a time; newsletters would go here), Feed, SEO.

Principle: credentials and connections that belong to the person are accounts; choices about one site are site settings, and a site binds to an account the way object storage already worked. `/settings/site` is now `/settings/general`; new addresses: `deploy`, `publishing`, `services`, `preferences`; `identities`, `reader`, `storage`, `atproto`, `deploy-hosts`, `keyboard`, `appearance` and `sync` are gone (merged into `git`, `library`, `services`, `preferences`). `GetDeployHost("")` lists hosts without a site, for the account page. Components: `DeployHostAccounts`, `DeployHost` (link only), `LiveAddress`, `BuildMarkerCard` (`DeployCheck.tsx`), `SaveHistory`, `MediaBindings`.

## Data storage
No data moved: all settings keep their storage (device-local or `pressroom.yml`), only where they are shown changed.

## Services accounts (2026-11-21)

Each service section on the Services page (atproto, fediverse, object storage; deploy hosts show the sites using each host as a card inside the host's card) uses one pattern (`AccountSection`): a card of account rows (name, monospace identifier, which sites use it, status, Remove), an "Add …" row that opens the sign-in form in the card footer (open from the start when the section is empty), flow states in place of the field (waiting, pasted code, error), and removal confirmed inline under the row. An account a site uses can't be removed: the strip names the sites and links to the first. The design is the Services page of the redesign canvas. A fediverse account with no working session on this device shows "Signed out" with "Sign in again" (see ADR 0054).

