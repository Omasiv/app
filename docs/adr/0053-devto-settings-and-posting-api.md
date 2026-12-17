# 0053: The dev.to settings, sign-in and posting API

- Status: accepted (tested against a fake dev.to API, with dev.to's host sent to it by the test transport)
- Date: 2026-12-17
- Related: ADR 0034 (dev.to settings in the core), ADR 0036 (dev.to posting in the core), ADR 0048 (Micropub, the
  pattern this follows), ADR 0052 (Micropub sign-in, a pasted key), ADR 0011 (secrets live in the shell's store)

## Context

dev.to settings and posting are in the core (ADRs 0034 and 0036), but nothing in the bridge exposes them, so a shell
cannot turn dev.to on, post an article, or sign in to dev.to. dev.to's account is an API key the user pastes, as
Micropub's is a token (ADR 0052). This ADR puts the same calls in the bridge that the Micropub calls use.

## Decision

1. **Sign-in is a check of a pasted API key.** `DevtoSignIn(key)` asks dev.to who the key belongs to
   (`GET /api/users/me`). A refused key is `signedOut`; an accepted one returns the account's username. An empty key is
   `invalid`. The shell keeps the key in its secrets store.
2. **Settings, status, disable, and preview** take the site's branch and credentials as the other destinations do
   (ADR 0047 and 0048). `DevtoSaveSettings` takes the account the shell signed in to, the site's address, the frontmatter
   key, and the collections as a JSON array of rows.
3. **Posting takes the key on each call and keeps nothing.** `DevtoPost` builds a client from the key and drops it.
4. **A post that is made but not linked is `notLinked`.** dev.to's answer, the article's URL and ID, comes back in the
   value. The shell passes both back as `remembered` and `rememberedID` on the retry, so no second article is made.
5. **Settings validation errors are typed.** The dev.to settings checks now wrap a new `devto.ErrSettings` sentinel,
   as Micropub's and Bluesky's do, and map to `invalidSettings`. The messages are unchanged.
6. **Error codes** map the dev.to sentinels to the shared codes: signedOut, wrongAccount, collectionOff, alreadyPosted,
   draftPending, readOnly, notLinked, featureOff, invalidSettings.

## Consequences

- With this, a shell can sign in to dev.to, turn posting on per collection, preview, and post, all through the bridge.
- The key crosses the bridge on each post, as the Micropub token does. The core never stores it.
- The article's ID is part of the remembered state, so the shell's pending record holds two values (URL and ID) rather
  than one.

## Not included

- **Editing or deleting an article**, and dev.to's series, organization, and image upload. Not part of posting (ADR 0036).
- **Signing out** (forgetting the key). The shell drops the key from its secrets; dev.to keeps the key until the user
  revokes it there.

## Verification

`go test ./bridge -run Devto`, against a fake dev.to API that checks the `api-key` header, answers the account query,
and counts articles. The test transport sends dev.to's host to the fake server, so the core is unchanged:

- a working key signs in as its account; a wrong key is `signedOut`; an empty key is `invalid`;
- settings save, and status reads them back as on;
- a post makes one article and links the entry to it;
- a remembered article is linked without a second article being made;
- a refused key makes no article;
- the preview shows the title, body and publish flag.

`go test ./devto` passes after the `ErrSettings` change. `go test ./cmd/gen-swift` passes against the regenerated
models, which also parse.
