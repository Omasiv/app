# 0036: Posting entries to dev.to

- Status: accepted (tested against a local HTTPS server; dev.to is not contacted)
- Date: 2026-12-17
- Related: ADR 0034 (the dev.to settings), ADR 0035 (Micropub posting, whose pattern this follows), pressroom ADR 0059,
  `devto_post.go`, `devto/devto.go`, `longform/article.go`

## Context

A site posts an entry to dev.to once its settings are on (ADR 0034). Pressroom prepares the entry as an article
(`longform`: title, tags, absolute links, a canonical address, a cover), creates it through the dev.to API as a draft
or as published, and writes the article's address and ID into the entry. Pressroom remembers the address and ID on the
device until the link is written, and it holds the API key there too.

## Decision

1. **`core/longform` ports pressroom's article preparation.** It makes relative links and images absolute, leaves code
   (fenced and inline) alone, warns about site shortcodes that dev.to won't render, and trims the title and tags.
   It sends nothing.
2. **The dev.to client is in `core/devto`** (`NewClient`, `Me`, `Create`, `CleanTags`), ported from pressroom. The key
   is passed in per client and never stored. `CleanTags` applies dev.to's rules: lower case, letters and digits, at most
   four.
3. **Posting goes through a client the shell builds** (`Target.Client`). A nil client is `ErrSignedOut`.
4. **The account is checked before an article is created.** `Me` returns the username the key belongs to; when it is not
   the account the settings name (compared case-insensitively), `Post` returns `ErrWrongAccount` and creates nothing.
   This is the dev.to counterpart of the fediverse's and Micropub's endpoint or account check. It costs one request,
   and only when a new article is about to be created.
5. **Refusals come before anything is sent**, as for the other destinations: settings on, collection posting, no draft,
   no existing link, a YAML frontmatter that can hold the link.
6. **`publish` follows the collection.** Without it the article is a draft on dev.to.
7. **No device state in core.** The article's address and ID are the shell's to keep. If the link commit fails after
   the article is made, `Post` returns `ErrNotLinked` with them; the shell passes them back as
   `PostInput.Remembered`, and the retry writes the link only.
8. **The link is one publish-branch commit** (`CommitPublished`, on the revision read), with the base check. It records
   `url` and `id`.

## Consequences

- Entries can be published to dev.to through the core with the shell's key, the same way as Micropub.
- The `load`, collection lookup, draft check and link helpers are repeated in `core/micropub` and `core/devto`. They are
  small, and each package's refusals differ in their messages. Moving them into a shared package is a later cleanup, not
  part of this slice.

## Not included

- Editing or deleting dev.to articles (pressroom does neither).
- The API key's storage and sign-in (`devto_identity.go`): the shell's job.
- Auto posting on publish (held).
- The description field of an article. Pressroom sends none, and neither does the core.

## Verification

`go test ./longform`: relative and absolute links, code fences and inline code, shortcode warnings, trimmed tags, an
absolute cover, and the empty title and body checks.

`go test ./devto`: the preview has absolute links, cleaned tags and an absolute cover; a post creates a published
article with the title, canonical address, tags and cover, and links the entry with `url` and `id`; a second post is
refused and creates nothing; refused posts (signed out, another account, an unknown collection, a refused key) create
nothing; an article made but not linked is retried with its address and makes no second article; an article without an
address is not linked; a draft stops the post.
