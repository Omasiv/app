# 0031: Posting an entry to the fediverse, and reading its replies

- Status: accepted (tested against an in-memory Mastodon-like provider and a real origin; no live instance used)
- Date: 2026-12-17
- Related: ADR 0030 (post media), ADR 0028 (Bluesky posting, the same shape), ADR 0027 (config fetch), pressroom
  ADR 0054 and `fediverse_post.go`, `fediverse_pending.go`

## Context

The fediverse part of pressroom posts an entry to the site's Mastodon account and records the post on the entry.
Pressroom remembers two things on the device: an idempotency key chosen before the request, so a retry does not post
twice, and the post itself, until its link is on the entry. That is state outside the repository, which ADR 0025
avoided for Bluesky.

The core already has the provider (`core/fediverse`: Mastodon's API, instance limits, sign-in with PKCE).

## Decision

1. **The provider is passed in.** `fediversepost` takes a signed-in `fediverse.Provider` for each call. The core holds no
   token; the shell's secrets do (ADR 0011).
2. **The idempotency key is derived, not stored.** It is a hash of the instance and account, the entry's path, the
   visibility and the text. A retry with the same request is the same post on the server (Mastodon returns the post an
   idempotency key was used for), so there is no duplicate. A different text is a different post.
3. **A post whose link was not saved is linked by posting again** with the same text. The server returns the post the
   first attempt made, and the link is written then. The error for that case says so.
4. **The reference is committed** to the entry under the site's fediverse key (`url`, `id`, `instance`), with the same
   base check as every publish-branch write (`site.CommitPublished`).
5. **Before any request,** the entry is checked: no settings, collection off, a draft, already linked, JSON frontmatter
   (the link could not be saved, so nothing is posted), signed in to another account, the visibility, the text (valid
   and within the instance's limit, counted as the instance counts links).
6. **Images** are read with `postmedia` (limit 8 MB, the fediverse's), uploaded, and attached in order. A failed upload
   stops the post, as for Bluesky.
7. **Status** (`fediversepost.Read`) returns the entry's post and, when signed in to its instance, the server's reply and
   favourite counts and replies. A post on another instance is "elsewhere" and its replies are not asked for. A deleted
   post is "gone". An unreachable server is reported, not an error. Reply HTML is the server's; the shell must sanitize
   it before showing it.

## Fix found while building this

`schema.ConfigPaths` listed the config files and only the Bluesky settings file. A blob-free clone therefore had no
fediverse, Micropub or Devto settings file locally, and the loader recorded that as the section's error: the section was
silently off. `ConfigPaths` now lists every product settings file, and the snapshot fetches them all.

## Consequences

- No state is kept on the device for posts. A lost response is recovered by posting again with the same text.
- A post that was made but not linked stays on the server until the user links it; the status says the entry is not
  posted, so the user sees the state.

## Not included

- Editing or deleting a post on the server. Pressroom does not do this either: its only server writes for the fediverse
  are the post and the link on the entry. Deleting an entry leaves its fediverse post in place, as it does in
  pressroom. Adding edit or delete would be a new feature, with its own decision about deleting an entry's post.
- The settings file and the sign-in protocol's orchestration; see ADR 0032.
- Auto posting on publish (held).
- Micropub and Devto posting.

## Verification

- `go test ./fediversepost`: a post makes the record, the link is committed, the visibility and text are sent; the
  images are uploaded and the ones left out are named; the same request is the same key; refused: no settings, signed
  out, another account, too long, a visibility that is neither public nor unlisted, JSON entries (nothing posted),
  a draft, a second post; the preview uses the instance's limit; the status shows counts, gone and elsewhere states.
- `go test ./schema ./content`: the config list includes every product settings file.
