# Long-form destinations: dev.to, then Hashnode (design)

- Date: 2026-11-22. Status: proposed, awaiting approval.
- Builds on ADR 0056 (auto cross-post), ADR 0058 (`crossDest` registry, Micropub).

## Intent

Copy a whole published entry (title, Markdown body, tags, cover image) to a long-form platform, with a canonical link back to the user's own site, so the site stays the original and the platform is a mirror. Same flow as the other destinations: per-collection Off / Ask / Auto, a skip per entry, one post per entry, a link saved in frontmatter.

## Goals

- dev.to first, Hashnode second, both through the existing `crossDest` interface and Open web card.
- Posts are created as **drafts on the platform by default**, so the user checks formatting there and publishes it themselves. A per-collection "publish immediately" switch exists.
- The canonical URL always points at the entry on the user's site.
- Relative images and links in the body become absolute site URLs.
- No double post on retry (same pending-remember pattern as Micropub).

## Non-goals (v1)

- Updating or deleting the remote copy after an edit (create-only, like Micropub). The saved link and the remote ID leave room for it later.
- Medium (no new API tokens), Substack, Ghost, WordPress.
- Uploading images to the platform; images stay hosted on the user's site.
- Series, organisations, scheduling.

## Anti-goals

- Silently posting a broken copy: unrendered shortcodes or relative images must be visible before posting, not after.
- Putting an API key in git, logs or test output (keychain only, hard rule 6).

## Approaches considered

1. **Reuse the post-text path** (template with `{body}`, no limit). Cheapest, but a template cannot carry title, tags, canonical URL and cover as separate fields, and the body would still need image rewriting. Rejected.
2. **Per-platform fields on the `crossDest` interface, shared body preparation (chosen).** One `core/longform` package prepares the entry (title, body with absolute URLs, tags, canonical URL, cover); each platform has a small client. The interface and registry are unchanged.
3. **A generic "article" destination with pluggable adapters in config.** More flexible, but it invites per-user mapping config the two real platforms don't need. Rejected as speculative.

## Design

**Shared preparation** (`core/longform`): from an entry and site settings produce `Article{Title, Markdown, Tags, CanonicalURL, Cover, Description}`.
- Body: the entry's Markdown without frontmatter. Relative image and link targets are made absolute against the site URL and the collection's URL pattern. Shortcodes (`{{< … >}}`, `{% … %}`) are not converted; they are detected and reported as warnings in the preview.
- Tags: the entry's `tags`, cleaned to what each platform accepts (dev.to: up to four, letters and digits only; Hashnode: slug and name).
- Canonical URL: the entry's address on the site (same URL pattern as the other destinations).
- Cover: the entry's image field if one is set, made absolute.

**dev.to**: `POST https://dev.to/api/articles`, API key in a request header, `published: false` unless the collection says otherwise, `canonical_url` set. The returned article URL is saved as `devto: {url, id}` in frontmatter.

**Hashnode**: GraphQL `publishPost` (or the draft mutation) with a personal access token and a publication ID chosen at account setup; `originalArticleURL` set; tags as slug and name pairs. Saved as `hashnode: {url, id}`.

**Accounts**: API key (dev.to) or token plus publication (Hashnode) pasted in Settings > Services, checked against the platform before it is kept, stored as `devto:<id>` / `hashnode:<id>` in the keychain; a refused token marks the account signed out (same as Micropub).

**Site settings**: `.pressroom/devto.yml` and `.pressroom/hashnode.yml`: account endpoint or publication, site `url`, `key`, and per collection `post`, `url`, `publish: bool`, `tags: bool`, `cover: bool`. No template: the body is the product.

**No double post**: the platform's returned URL and ID are written to the pending file straight after the response, before the link commit; a retry writes only the link. Known gap: a crash between the platform creating the article and that write posts twice (to be checked: whether dev.to rejects a repeated canonical URL, which would close it).

**UI**: a Dev.to and a Hashnode row in Open web (same card panel, with Draft / Publish options and a preview that shows the prepared article and its warnings instead of post text); account pages in Services; an article dialog showing title, tags, canonical URL and warnings before posting; entries in the Cross-post list and Publish notices.

## Order of work

1. `core/longform` preparation, with golden tests for URL rewriting and shortcode detection.
2. dev.to client, fake server (`fakedevto`), schema, API, bridge, UI. Ship.
3. Hashnode on the same pieces. Ship.
4. Introduce the UI descriptor table before the fifth destination (deferred from ADR 0058).

## Left to the builder

Exact tag cleaning rules; the wording of warnings; how shortcodes are detected per generator; whether a cover is sent.

## Risks and checks before building

- The API details above are from memory: confirm both APIs' current auth headers, field names, tag limits and rate limits against their docs first.
- Markdown dialects differ (dev.to uses Liquid tags; footnotes and raw HTML render differently); v1 reports, it does not convert.
