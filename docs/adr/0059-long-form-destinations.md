# 0059: Long-form destinations: dev.to first

- Status: accepted (2026-11-22); built for dev.to. Hashnode deferred.
- Builds on ADR 0056 (auto cross-post) and ADR 0058 (`crossDest` registry, Micropub).
- Spec: `docs/superpowers/specs/2026-11-22-longform-destinations-design.md`.

## Context

The first three destinations post a short text with a link. Long-form platforms take the whole entry (title, Markdown, tags, cover) and expect a canonical link back to the author's site.

## Decision

**One preparation step.** `core/longform.Prepare` turns an entry into an `Article`: trimmed title and tags, a body whose relative links and images are made absolute (fenced and inline code untouched), a canonical URL, an absolute cover, and warnings for site shortcodes (`{{< >}}`, `{% %}`), which are reported and never converted. An empty title or body is refused.

**dev.to.** `core/devto` is a client for the Forem API v1 (`api-key` header, body wrapped in `article`). Articles are **drafts by default**; a per-collection `publish` switch publishes at once. Tags are cleaned (lower case, letters and digits, first four) and sent only when asked, as is the cover. `.pressroom/devto.yml` holds the site URL, key (default `devto`) and per collection `post`, `url`, `publish`, `tags`, `cover`. There is no template: the body is the product.

**Create-only.** The article is posted once and its link saved as `devto: {url, id}` in frontmatter. Editing the entry later does not touch the copy on dev.to; the saved ID leaves room for updates.

**Account.** One API key per device, checked with `GET /api/users/me` before it is kept, stored in the keychain, refused keys mark the account signed out. A failed or signed-out post never fails the publish.

**No double post.** dev.to has no idempotency key. The article's URL and ID are remembered on the device (the fediverse's pending file) straight after the response, before the link commit; a retry writes only the link. Known gap: a crash between dev.to creating the article and that write posts twice on retry. dev.to's docs do not say whether a repeated `canonical_url` is rejected, which could close it; unconfirmed.

**Preview.** The article is reviewed in the Cross-post dialog (title, Markdown, canonical link, tags, cover, warnings, draft or published), not in the Open web row, because a preview needs saved settings and an entry.

**Hashnode deferred.** Its GraphQL API needs a Pro plan on the publication (changelog, 13 May 2026), and its docs could not be read. `core/longform` is generic so Hashnode, Ghost or WordPress can reuse it.

## Not doing

Updating or deleting the remote article, Medium (no new API tokens), image upload to the platform, series, organisations, scheduling, shortcode conversion, rewriting reference-style links or raw HTML `src`/`href`.

## Unconfirmed against the real service

The Accept header value, tags as an array versus a comma string, `GET /api/users/me`, the create response's `id` and `url`, tag character rules, rate limits. The fake accepts both tag forms. The first real post should confirm these.

## Consequences

- API: `ListDevto`, `AddDevto`, `RemoveDevto`, `Get/Save/DisableDevtoSettings`, `PreviewDevtoArticle`, `PostEntryToDevto`; `SiteSummary.DevtoOn`. Bindings, bridge, adapter and fake bridge updated.
- UI: a dev.to row in Open web, a Services page, an article dialog, dev.to in the Cross-post list and Publish notices.
- Tests: `core/longform`, `core/devto`, `core/internal/fakedevto`, `core/schema/devto_test.go`, `core/api/devto_test.go`, `ui/app/test/settings/Devto.test.tsx`.

## Amendment (2026-11-23): several dev.to accounts

A device can hold several dev.to accounts, one API key each (keychain key `devto:key:<id>`;
`devto.json` lists them). `.pressroom/devto.yml` names the account a site posts as with
`account: <username>`, written on save, so every device posts as the same one; a file without it
uses the device's only account. Adding a key for an account already on the device replaces its
key. An account a site posts as can't be removed.
