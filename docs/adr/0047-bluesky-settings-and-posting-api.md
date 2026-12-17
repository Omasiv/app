# 0047: The Bluesky API: settings, previews and posts

- Status: accepted (tested against the in-process fake PDS, including a token refresh)
- Date: 2026-12-17
- Related: ADR 0017 (the atproto client; the shell owns sign-in), ADR 0026 (atproto settings), ADR 0027 (Bluesky
  settings in the schema), ADR 0028 (posting an entry to Bluesky), ADR 0032 (settings flows and where secrets live),
  ADR 0033 (the Micropub settings flow, which this follows), ADR 0011 (the shell keeps secrets)

## Context

Bluesky cross-posting had its core (ADR 0027, 0028) but no settings flow, and no bridge. A shell could not turn it
on, preview a post, or post. The core takes a signed-in session; the bridge has to pass one in from the shell and
return the one it leaves behind.

## Decision

1. **The account is two JSON strings.** `atproto.Session` splits into `Metadata` (identity and server: not secret)
   and `Credentials` (tokens and the proof key: secret). The shell keeps the first in its store and the second in its
   secret store (ADR 0011), and passes both to each Bluesky call. An empty pair is no account. The core stores
   neither.
2. **Settings (`bluesky.SiteStatus`, `Save`, `Disable`) mirror Micropub's (ADR 0033).** The account is the session's:
   `Save` names the signed-in DID, and needs a session. The key cannot change once posting is on. Validation errors
   wrap `bluesky.ErrSettings`, so the shell gets `invalidSettings` and the text says why. `Save` and `Disable` each
   make one publish-branch commit, and write nothing when the file would not change.
3. **Preview** (`BlueskyPreview`) is the suggested text, link, card and images for an entry, with the reason each
   image would be left out.
4. **Posting** (`BlueskyPost`) takes the text, whether to attach a link card, and whether to attach the body's images
   instead. The result carries the post's `uri` and `cid`, the images left out, and the account's current strings.
5. **The account is returned even on failure.** A post can refresh the access token, and a later step can fail after
   the post exists. `BlueskyPost` always returns the account's current strings in `Value`, and sets `Code` as well when
   it failed. The shell stores the account again whatever the outcome; otherwise a refreshed token is lost and the next
   call fails.
6. **Typed codes** (in `wire`): `signedOut` (no account, or a session the PDS refused and that cannot refresh),
   `wrongAccount`, `draftPending`, `alreadyPosted`, `featureOff`, `collectionOff`, `invalidSettings`, and `readOnly`
   for an entry whose front matter can't hold the post's link.
7. **Tests reach a fake PDS through one variable.** `newATProto` makes the client. The shell uses the default, which
   reaches the real network; the tests replace it with the in-process fake (`internal/fakepds`).

## Correction (ADR 0051)

This ADR said the bridge had no sign-in call, so a shell had no way to get the account. Bluesky sign-in is now in the
bridge (ADR 0051), and it returns the account in the form this ADR takes.

## Consequences

- Each Bluesky call restores the session, so a bad or stale account pair is `signedOut` before anything is written.
- The shell owns sign-in: the redirect, the callback, and the first session. The core only refreshes.
- Posting reads the entry from the clone, so the shell fetches before it posts, as it does before publish.
- The post key is derived from the account and the entry, so posting again after a failed link replaces the post
  rather than making a second one (ADR 0028).

## Not included

- **Replies and reactions** (held, ADR 0038).
- **Auto posting on publish** (held, ADR 0038).
- **The sign-in itself** is the shell's (ADR 0017); the bridge exposes no sign-in call.

## Verification

`go test ./bluesky -run 'Settings|KeyCannot|Disable'` and `go test ./bridge -run Bluesky`:

- settings turn on with the signed-in account, read back, turn off, and a second disable is `featureOff`;
- settings need a session (`ErrSignedOut`), reject an invalid template and a missing address (`ErrSettings`), and
  refuse a key change once on;
- a preview has the template's text and the entry's link;
- a post writes the post and links the entry, and posting again is `alreadyPosted`;
- a post with no account is `signedOut`; a post of a drafted entry is `draftPending`; a post for another account's
  settings is `wrongAccount`;
- after the token expires, the post refreshes it, and the account the bridge returns carries the new tokens and
  restores.

`go test ./cmd/gen-swift` passes against the regenerated models, which also parse.
