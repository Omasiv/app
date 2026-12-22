# 0196: The Feed and SEO settings pages

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("start on feed and SEO")
- Supersedes: none
- Related: 0083, 0084, 0085, 0086, 0089, 0092, 0093, 0192, 0195; Pressroom `ui/app/src/settings/Feed.tsx`, `Seo.tsx`

## Context

ADR 0192 lists Feed and SEO as a site's settings pages. The core has their status, saves and live check: the feed the
app writes for Astro and Eleventy (`SiteFeedStatus`, `SiteFeedSave`, ADR 0083, 0085), the feed settings in a Hugo,
Zola or Jekyll config (`ConfigFeedStatus`, `ConfigFeedSave`, ADR 0084, 0092), the deployed feed's check
(`FeedLiveCheck`, ADR 0093), and sharing tags, the Astro sitemap and the collections' SEO fields (`SEOStatus`,
`SEOSetUp`, ADR 0089). Each save writes a draft (`site-files/feed`, `site-files/seo`).

## Decision

1. **Saves publish**, as the build marker's switch does (ADR 0195): Save writes the page's draft and publishes it in
   one step. A draft that could not be published waits on the page with Publish and Discard.
2. **Feed** follows the generator:
   - Astro and Eleventy: Title, Description, Collection and Items, and for Eleventy the sitemap and robots.txt. A feed
     file the site wrote itself is shown, read only, with its first line.
   - Hugo, Zola and Jekyll: the config's feed, robots.txt and sitemap switches, title, description and item limit, each
     editable only where the core says so, with its note. A JSON config is read only.
   - Other generators say the app can't set a feed for them.
   - **Live feed**: a Check button runs the live check at the site's live address and shows what it found.
3. **SEO** shows the sharing tags' state and file, the lines to add when the app can't (copyable), the Astro sitemap's
   state with its guidance, and the collections missing SEO fields. **Set Up** runs `SEOSetUp` when there is something
   it can write.

## Consequences

- Each Save is a commit on the publish branch, and so a deploy.
- A generator the core reports but does not write gets guidance, not controls.

## Verification

`SiteFilesTests` (OmasivUI) for the feed form's choices; the core's feed and SEO tests.
