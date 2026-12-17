# Prompt for Claude Design: omasiv website

Design the marketing and docs website for **omasiv**, a free, open-source (AGPL) desktop app for editing the Markdown of a static site over git. Deliver desktop and mobile layouts, light and dark, for these pages: Home, Download, Docs (index and article), Blog (index and post).

## The product, in facts you may use

- Tagline: "Write it down, keep it yours."
- Point it at a repository on GitHub, GitLab, Bitbucket or any git host. Edit Hugo, Jekyll, Astro, Eleventy or Zola content through proper fields.
- Drafts live on git branches. Publish is one commit. No server: the app talks to git directly. Credentials stay in the OS keychain.
- Five things you can do: Write (schema-driven forms, Markdown editor with live preview from the site's own generator, drafts, history, media library, image editor). Publish (deploy status, link, SEO and feed checks). Cross-post (Bluesky, fediverse, Micropub, dev.to, through a paced queue that never posts twice). Collect and read (a Library of links and notes, a feed reader, offline). Map (mind maps over entries, notes and tags, stored as plain files).
- Status: pre-alpha, test builds on GitHub Releases (macOS universal, Linux AppImage, Windows unsigned installer). Mobile app comes later. Free forever; an optional cosmetic supporter key may come later and gates nothing. Do not mention prices.
- Name: Finnish *oma* + *sivu*, "my page". Made by one developer.

## Brand (fixed, do not redesign)

- Mark: an open ring with five document lines, the third in the accent colour. Assets in `brand/svg` (lockups, mark, favicon, social card).
- Light: Paper #F6F1E9 background, Vellum #FBF8F2 surface, Ink #1E1B26 text, muted #58546A, Linen #E3DBCC borders, Dusk #5B54C8 accent.
- Dark: #17151F background, #1B1926 surface, #F1ECE2 text, #9C96AB muted, #2C2938 borders, Lilac #A39CFF accent.
- Type: Newsreader Variable for headings, wordmark and long reading; Inter Variable for UI; a monospace for code. The app itself is flat: one background, regions split by hairlines, no boxed cards, no heavy shadows. The site should feel like the same product.
- Voice: plain, calm, specific. No hype, no superlatives, no em dashes.

## What similar products do well (from their live homepages)

- **Obsidian:** one short headline plus a one-line promise, a large app mockup right under it, a primary Download button with a quiet "More platforms" link. Trust comes from ownership claims ("Your thoughts are yours") and a footer that links Changelog, Roadmap, License, Security.
- **iA Writer:** sparse hero, long calm scroll, one idea per section, screenshots doing the work, typography as the main visual. States the trial and awards plainly.
- **Pages CMS:** closest peer. "Your repository is already a CMS." Editor mockup in the hero, "Free, open source, yours" up front, honest "Soon" and "Not yet" labels on unfinished features, an FAQ, a Compare section in the footer.
- **Keystatic:** shows the install command in the hero, "building in the open", GitHub Discussions and Docs as primary paths. Documentation style, denser.
- **Fork (git client):** indie, screenshot-led, names the people who make it, shows what each feature looks like (diffs, conflicts, history) rather than describing it.

## Direction to take from them

1. Hero: tagline, one sentence of what it is, **Download** (primary) and **Source on GitHub** (secondary). Under it, a large, realistic app screenshot (light and dark pair) of the entry editor with the live preview. Use placeholder frames I can swap for real screenshots.
2. Show, don't list: one section per capability (Write, Publish, Cross-post, Collect and read, Map), each with a screenshot slot and two lines of copy. Alternate image side.
3. A "how it works" strip: your repo, a draft branch, one commit to publish. A small diagram, drawn in the brand's line style.
4. Honest status: a visible pre-alpha notice, a short "What works / what's next" list, links to Releases, Changelog and the roadmap. Use "Soon" labels the way Pages CMS does.
5. Trust for an indie, open-source product: AGPL badge, "Made by" line, no telemetry claim only if true (leave a slot, do not assert), links to GitHub issues and Discussions.
6. Download page: detect the visitor's OS to highlight one button, list the other platforms below, note that Windows builds are unsigned and SmartScreen warns, link SHA256SUMS and Releases.
7. Docs: left nav, right on-this-page list, Newsreader prose at 44rem, code blocks, "Edit this page on GitHub".
8. Blog: reverse-chronological list, title, date, one-line description; post pages are essay-width with a generous measure.

## Constraints

- Static site (Astro), no JS needed for layout. Respect `prefers-color-scheme` and `prefers-reduced-motion`.
- WCAG AA contrast, visible focus rings in the accent, buttons at least 44px tall, skip link.
- Max widths: 44rem prose, 64rem for the home page grid.
- Avoid: stock gradients, glassmorphism, emoji bullets, testimonial or logo walls (there are none), fake metrics, fake awards, a pricing table.

## Output

Page designs for each page above in light and dark at desktop and mobile widths, a short component list (header, footer, button, notice, screenshot frame, doc nav, post card), and any token additions beyond the palette above.
