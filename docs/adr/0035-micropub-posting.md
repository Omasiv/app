# 0035: Posting entries to Micropub

- Status: accepted (tested against a local HTTPS endpoint; no real Micropub server is contacted)
- Date: 2026-12-17
- Related: ADR 0033 (the Micropub settings), ADR 0031 (fediverse posting, the pattern this follows), ADR 0030 (post
  media), pressroom ADR 0058, `micropub_post.go`, `micropub/micropub.go`

## Context

A site posts an entry to a Micropub endpoint once its settings are on (ADR 0033). Pressroom creates the post with a
form-encoded request, sends the body's images by address, and writes the post's address into the entry as a link.
Pressroom remembers the address of a post on the device until the link is written, so a retry after a failed write
does not post again. The device also holds the access token.

## Decision

1. **The client is in `core/micropub`** (`NewClient`, `Create`, `Config`), ported from pressroom. The token is passed in
   per client and never stored. `Config` checks a token; `Create` returns the post's address from the Location header.
2. **Posting goes through a client the shell builds** (`Target.Client`). A nil client is `ErrSignedOut`. A client for an
   endpoint other than the settings name is `ErrWrongEndpoint`, which is the Micropub counterpart of the fediverse's
   account check.
3. **Post refusals come before anything is sent**, as in ADR 0031: the settings must be on, the collection must post,
   the entry must have no link yet and no draft, its frontmatter must be YAML (it must hold the link), and text must be
   present and valid.
4. **Images are sent by address.** An image goes if it has an absolute address, a site-root path (`/static/` and
   `/public/` are dropped, as pressroom does), or a path relative to the entry; anything else is left out, and
   `Preview.Problems` says so before the post. `NoImages` posts the text alone.
5. **The title and tags follow the collection** (`Title` → `name`, `Tags` → `category[]`).
6. **No device state in core.** Pressroom keeps a post's address on the device until its link is written. The core
   keeps nothing: if the link commit fails after the post is made, `Post` returns `ErrNotLinked` with the address in
   `Posted.URL`. The shell keeps that address and passes it back in `PostInput.Remembered`; the retry then writes the
   link only, and makes no second post. This is the same guarantee as pressroom's pending store, with the shell as its
   home.
7. **The link is one publish-branch commit** (`CommitPublished`, on the revision read), with the base check.

## Consequences

- Micropub now sends and links entries, end to end, through the core with the shell's client.
- A post made and never linked (the shell lost the address) can be posted again. Micropub has no idempotency key, so
  this is a risk the shell must keep the address to avoid; the core cannot detect it.

## Not included

- Editing or deleting Micropub posts (pressroom does neither).
- Sign-in and token storage (`micropub_identity.go`): the shell's job.
- Micro.blog's media endpoint: photos are sent by address, so no upload is made.
- Auto posting on publish (held).

## Verification

`go test ./micropub`: a preview gives the text, the name, the tags, the images and their problems; a post sends the
content, the name, the categories, the photo addresses and alt texts, and links the entry to the returned address; a
second post is refused and sends nothing; `NoImages` sends no photos; refused posts (signed out, another endpoint,
an unknown collection, a refused token) send nothing and link nothing; a post whose link commit fails returns the
address, and retrying with it writes the link without posting again; a draft stops a post.
