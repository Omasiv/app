# 0192: A site's settings are seven pages in the sidebar

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (sidebar sub-items; the order below)
- Supersedes: none (grows `SiteSettingsView`, ADR 0126, 0190)
- Related: 0050, 0083–0094, 0185, 0190, 0191; Pressroom `ui/app/src/settings/settingsTabs.ts` (the "site" group)

## Context

Pressroom gave each site seven settings pages: General, Collections, Media, Deploy, Open web, Feed and SEO. Omasiv's
site Settings page held only the account, the deploy host and project, and the publish branch and drafts folder. The
core already has, with tests, most of what the other pages need: `CollectionDefinitions` and `SaveCollections`,
`BuildMarkerStatus` and `BuildMarkerSet`, `SiteFeedStatus`/`SiteFeedSave`, `ConfigFeedStatus`/`ConfigFeedSave`,
`FeedLiveCheck`, `SEOStatus`/`SEOSetUp`, and each cross-post service's status and settings. The shell calls none of
them.

## Decision

1. **Navigation (Mac and iPad).** Choosing the site's Settings turns the sidebar into the settings list, as a post's
   page takes over the sidebar (ADR 0185): a back row to the site, then General, Collections, Media, Deploy, Open web,
   Feed and SEO. Each page is the site pages' grouped form (ADR 0190).
2. **Pages**, after Pressroom's:
   - General: name and icon, repository, branch and folder (read only), the git account, the live site address, and
     Remove this site, which says how many changes are not pushed.
   - Deploy: host and project (today's form), and the build marker with its live check.
   - Feed: the site's feed, or the generator's feed setting, and the live feed check.
   - SEO: sitemap, robots.txt, sharing tags and the fields they read.
   - Open web: the site's cross-post destinations; signing in stays in the app's Settings.
   - Collections: the collections, each with its own page of details, list columns and fields with their rules.
   - Media: where images go and their largest width; needs a bridge call over `schema.WriteMedia` first.
3. **Order:** the frame and General, then Deploy, Feed and SEO, Open web, Collections, Media. Each step has its own ADR
   where it changes a format or the bridge, and is committed on its own.

Left for later, having no core yet: how saves are kept (Pressroom's per-save or per-sync commits) and Standard.site
publishing.

## Consequences

- The site's Settings item becomes a way into seven pages; its current form becomes Deploy.
- The phone gets the same pages as a pushed list, after the Mac and the iPad.

## Alternatives considered

- **Pill tabs on one page:** seven tabs crowd the bar, and Collections needs pages of its own.
- **One long page:** Collections and Open web are too large to be sections.
