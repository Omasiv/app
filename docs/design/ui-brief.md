# Historical UI brief (initial redesign)

_Design brief from the initial interface redesign. Its feature inventory and visual language predate the current UI. See `AGENTS.md` for current UI conventions and [the docs index](../README.md) for authoritative sources._

## What the app is

A desktop app (an Expo mobile app comes later, on the same core) for writing and publishing static sites (Hugo, Zola, Jekyll, Astro, Eleventy) stored in git. There's no server: the app talks git directly to GitHub. It is for one person running their own sites, and is growing into a "personal social media" hub: your sites are what you publish, and a feed reader is what you follow.

## Structure: account level and site level

**Account-wide** (not tied to one site):
- **Sites:** the list of sites, adding one (GitHub sign-in, pick a repository, optional folder for monorepos), removing one from this device.
- **Reader (new):** RSS, Atom and JSON Feed subscriptions plus atproto (Standard.site publications, Bluesky accounts). A timeline, per-feed views, and saved items. From any item: reply, like, bookmark (each becomes a post on one of your sites and an atproto record) or quote it into a new draft. Subscriptions and saved items sync across devices; read state stays on each device.
- **Identities and accounts:** GitHub accounts, git identities (name, email, avatar), object storage identities (S3-compatible), atproto identities.

**Per site:**
- **Content:** collections (posts, pages and so on) and their entries; search; filters.
- **Entry editor:** a form built from the collection's fields, a Markdown editor with preview, images by paste or drop, value suggestions for tags. Draft states: published, draft, new. Actions: save draft, publish, discard, restart, delete, rename/move, duplicate, history with restore, post to Bluesky. Deploy status after publishing.
- **Site files:** single files such as the About page, data files and config sections (site title, Hugo params). Same draft and publish flow; some are read-only, with a reason shown.
- **Drafts:** everything unpublished on the site, with publish, discard and conflict resolution (keep mine or start again).
- **Settings:** collections and fields editor, media targets, feed (RSS), SEO (sitemap, robots.txt, sharing tags, missing SEO fields), atproto publishing.

## States the design must cover

Signed out / first run; a site still cloning; offline (edits queued, pushed later); a background sync that changed what's open; conflicts (stale edit, and a draft whose file changed on the published site); read-only files and fields; empty collections; failed deploys; errors with a retry.

## Features coming that need room

- Live preview with the site's own look.
- Link checking and a site health view (broken links, missing SEO fields, large images, drafts).
- Relations (an entry picks other entries) and references to data files (an author from `data/authors.yml`).
- Bulk actions on many entries; validation rules shown inline; a taxonomy manager (rename or merge tags).
- A media library (browse, unused images, alt text, focal point, video and other files).
- Global search across all entries.
- Writing aids (word count, reading time, outline, focus mode) and a command palette with keyboard-first navigation.
- Maybe later: shortcode/component snippets, review through pull requests.

## Constraints

- Desktop first (macOS and Linux), then mobile: layouts should adapt to a phone later.
- Keyboard friendly and accessible (WCAG AA).
- The product name is still open ("pressroom" is a codename); keep branding neutral.
