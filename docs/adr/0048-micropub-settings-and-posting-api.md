# 0048: The Micropub API: settings, previews and posts

- Status: accepted (tested against a local TLS endpoint that checks the token and counts posts)
- Date: 2026-12-17
- Related: ADR 0033 (Micropub settings), ADR 0035 (posting entries to Micropub, and the link retry), ADR 0047
  (Bluesky's bridge, which this follows), ADR 0011 (the shell keeps secrets), ADR 0010 (typed errors)

## Context

Micropub had its core (ADRs 0033 and 0035) but no bridge, so a shell could not turn it on, preview a post, or post.
Unlike Bluesky, a Micropub account is an endpoint and a token, not a session: the shell signs in to the endpoint and
keeps the token.

## Decision

1. **Each call takes the endpoint and token, and keeps neither.** Settings calls take the endpoint the shell signed
   in to. The post call takes the endpoint and the token, builds a client, and drops it. The core never stores either.
2. **Settings (`MicropubStatus`, `MicropubSaveSettings`, `MicropubDisable`) and preview (`MicropubPreview`)** follow the
   Bluesky bridge (ADR 0047). Collections cross as lists with their names, sorted by name. Settings validation errors
   now wrap `micropub.ErrSettings`, so they come back as `invalidSettings`, not as plain text. This is a core change:
   the validation messages were plain errors before.
3. **Posting** (`MicropubPost`) takes the text, whether to leave out the body's images, and the address of a post made
   earlier (`remembered`).
   - A post whose link did not save returns `notLinked` with the post's address in `Value.URL`. The shell keeps that
     address and passes it back as `remembered`; the retry writes only the link and makes no second post. The shell
     must store the address before it retries, since the post exists and cannot be made again.
   - `Value` is set even when `Code` is not empty, as for Bluesky (ADR 0047).
4. **Typed codes:** `signedOut` (no endpoint client, or the token was refused), `wrongEndpoint`, `notLinked`, and the
   shared codes from ADR 0047: `draftPending`, `alreadyPosted`, `collectionOff`, `featureOff`, `invalidSettings`,
   `readOnly`.
5. **The HTTP client is one variable** (`newMicropubHTTP`), nil by default. Tests point it at a test endpoint.

## Consequences

- A refused token is `signedOut`, and the shell asks the user to sign in to the endpoint again. No post is made.
- A shell that loses the `notLinked` address loses the post's link; the post stays on the endpoint and can be found
  there. The shell is responsible for storing it, as the result says.
- Posting reads the entry from the clone, so the shell fetches before it posts, as for Bluesky.

## Not included

- **Sign-in to the endpoint** is the shell's (ADR 0017's pattern); the bridge exposes no sign-in call.
- **Media uploads** through the Micropub media endpoint. Images go with the post as the core already sends them
  (ADR 0035); a separate upload path is not in this slice.

## Verification

`go test ./bridge -run Micropub`, against a TLS endpoint that accepts one token and counts posts:

- settings turn on with the endpoint, read back, turn off, and a second disable is `featureOff`;
- a bad template and a plain-HTTP endpoint are `invalidSettings`;
- a preview has the template's text and the entry's link;
- a post creates one post on the endpoint, links the entry, and posting again is `alreadyPosted`;
- a post with a remembered address writes only the link: the endpoint receives no post;
- a refused token is `signedOut`, with no post made;
- a post to an endpoint other than the settings' is `wrongEndpoint`;
- a draft is `draftPending`.

`go test ./cmd/gen-swift` passes against the regenerated models, which also parse.
