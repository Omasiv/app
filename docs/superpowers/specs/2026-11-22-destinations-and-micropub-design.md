# Cross-post destinations, and Micropub as the third

Status: approved by the user ("go, token entry is fine for v1"), 2026-11-22. Builds on ADR 0054–0057.

## Intent

Bluesky and the fediverse are two copies of one shape. A third target would touch about eight places. Pull the shared shape into one destination interface first, with no behaviour change, then add Micropub (Micro.blog and any Micropub server) on it.

## Goals / non-goals

- Goals: adding a destination means implementing one Go interface and one UI descriptor, plus that service's own settings and account code. Micropub posts a note from a collection's post text, signed in by endpoint and token.
- Non-goals: IndieAuth sign-in (needs a hosted client page; later), a generic settings API (the per-service typed calls stay for the Wails bindings), editing or deleting posts, scheduling, Micropub media upload, reading.

## Approaches

1. Thin interface (chosen): a Go `crossDest` interface and registry used by the orchestrator (`crossState`, `autoCrosspost`, `crossPost`, `PreviewPostTemplate`, link keys), and a UI descriptor table used by the Open web rows and the Cross-post dialog. Typed per-service API stays.
2. Fully generic: one settings API with open JSON per destination. Rejected: loses the typed bindings and every panel's form checking, for no gain at three destinations.
3. Copy-paste a third service. Rejected: a third copy is what the user asked to avoid.

## Design

### Refactor (no behaviour change; existing tests are the proof)

- `crossDest` (core/api): `id()`, `name()`, `describe(...)` (settings + entry → mode, link, signed in, link key; no network), `post(...)` (a `CrossOutcome`), `rules()` (limit, link length, counter; limit 0 = none).
- Registry: `crossDests = []crossDest{bluesky, fediverse}`; Micropub added in part 2.
- `schema.Schema.CrossKeys()`: the frontmatter key of each destination's link, by owner id. Used by duplicate (`withoutLinks`) and by the "key already used by …" checks, so a new destination adds no new pairs.
- `fediverse.BuildText` with `limit <= 0` does not cut.
- UI: `destinations.ts` descriptor (id, name, icon, colour, post dialog); `CrosspostDialog` and Open web rows read it.

### Micropub

- Settings: `.pressroom/micropub.yml`: `endpoint` (https), `url` (deployed site, https), `key` (frontmatter key, default `micropub`, never `crosspost`), `collections: {name: {post: off|explicit|auto, url, template, title: bool, tags: bool}}`. Template tokens as ADR 0057; `{url}` optional.
- Account: `core/micropub` client. Sign-in = endpoint + access token pasted in Settings › Services; the token is in the keychain (`micropub:<id>`), `micropub.json` holds id, endpoint, label (host) and created time. Checked with `GET endpoint?q=config` (a 401/403 refuses it). A refused token later reads as signed out.
- Post: form-encoded `h=entry&content=<text>` plus `name=<title>` when the collection's `title` is on and `category[]=<tag>` per tag when `tags` is on, `Authorization: Bearer`. 201/202 with a `Location` header is success; the link is `{url: Location}` in the entry (`micropub:` key).
- Duplicates: Micropub has no idempotency key. The `Location` goes into the pending file right after the response, before the link commit, so a retry only writes the link. Gap, documented: a crash between the server creating the post and the pending write posts twice.
- Limit: none; the preview shows the count without a bar.
- Tests: `core/internal/fakemicropub` (config, create with 201 + Location, bearer check, form capture), like `fakepds` and `fakemasto`.

## Left to the builder

Names of Go helpers, CSS, copy of labels (follow the Bluesky/fediverse wording).
