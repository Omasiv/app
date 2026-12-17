# 0049: The fediverse API: settings, previews and posts

- Status: accepted (tested against a local TLS server that stands in for a Mastodon-style server)
- Date: 2026-12-17
- Related: ADR 0016 (the Mastodon-API provider), ADR 0031 (posting, and idempotent retries), ADR 0032 (the settings flow
  and where sign-in lives), ADR 0047 and 0048 (the Bluesky and Micropub bridges, which this follows), ADR 0011

## Context

The fediverse core had settings and posting (ADRs 0031, 0032) but no bridge. A shell could not turn posting on,
preview a post, or post. Like Micropub, the account is a server and a token the shell holds, not a session.

## Decision

1. **Each call takes the instance and the token, and keeps neither.** Posting builds a provider from them and drops it.
2. **Saving settings needs a signed-in account.** The core checks the account against the settings (`ErrWrongAccount`),
   but only when a provider is given. The bridge refuses a save with no instance or token (`signedOut`), so a save can
   never skip that check.
3. **Settings** (`FediverseStatus`, `FediverseSaveSettings`, `FediverseDisable`) follow ADR 0047. Validation errors
   now wrap `fediversepost.ErrSettings`, a core change: they were plain text before.
4. **Preview** (`FediversePreview`) takes the instance and token as optional. With them the text is cut to the server's
   limit; without them the preview uses the default limit.
5. **Posting** (`FediversePost`) takes the text, a visibility (empty takes the collection's), and whether to leave out
   the body's images. A retry with the same entry returns the same post: the core derives an idempotency key from the
   instance and the entry, so no remembered address is needed here, unlike Micropub (ADR 0048).
6. **Typed codes:** `signedOut` (no account, or the server refused the token, `fediverse.ErrUnauthorized`),
   `wrongAccount`, `draftPending`, `alreadyPosted`, `featureOff` (also for `ErrSettingsOff`), `collectionOff`, and
   `invalidSettings` and `readOnly`, as in ADR 0047.

## Consequences

- **Sign-in is not yet in the bridge.** The core has the OAuth steps (`RegisterApp`, `AuthorizeURL`, `Exchange`), but
  no bridge operation exposes them, so a shell cannot sign in through the bridge yet. This is the gap in the Bluesky
  and Micropub bridges too (ADRs 0047 and 0048). It is the next slice before any shell can use these operations.
- Posting reads the entry from the clone, so the shell fetches before it posts.
- Reading replies and counts (`fediversepost.Read`) is not in this slice.

## Not included

- **Sign-in operations** (see Consequences).
- **Replies and counts** (`fediversepost.Read`), which read the post back from the server.

## Verification

`go test ./bridge -run Fediverse`, against a TLS server that accepts one token for one account and counts posts:

- settings turn on with the signed-in account, read back, turn off, and a second disable is `featureOff`;
- a save with no token is `signedOut`, a save naming another account is `wrongAccount`, and a refused token is `signedOut`;
- a preview has the template's text and the entry's link;
- a post makes one post, links the entry to it, and posting again is `alreadyPosted` with no second post;
- a post with no token, or a refused token, is `signedOut` and makes no post;
- a draft is `draftPending`.

`go test ./fediversepost` still passes after the settings errors were typed.
`go test ./cmd/gen-swift` passes against the regenerated models, which also parse.
