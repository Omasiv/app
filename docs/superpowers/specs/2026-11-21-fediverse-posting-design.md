# Fediverse posting and replies (slice 1)

- Date: 2026-11-21
- Status: proposed, awaiting approval. Decision record: ADR 0054.
- Slice 2 (reading: timeline, notifications, save to Library) gets its own design.

## Intent and why

People already have fediverse accounts. They want to publish an entry and have it show up as a post on their own account, then see who replied and liked it, without any server of ours or theirs. This mirrors "Post to Bluesky" (ADR 0016) and the reactions work in the Reader (ADR 0044).

## Goals
- Connect an existing account on a Mastodon-API server (Mastodon, Pleroma, Akkoma, GoToSocial, Pixelfed) by signing in in the browser.
- Post an entry from the editor on Publish, with the post's URL stored in the entry.
- See replies, likes and boosts of that post on the entry.
- No new server. Tokens only in the OS keychain.

## Non-goals
- Making the site itself followable (`@site@domain`, an ActivityPub inbox). Parked: see "Parked" below.
- Reading the timeline or notifications, saving to the Library (slice 2).
- Misskey, Firefish, Sharkey (own API). The interface leaves room; no adapter now.
- Image upload, alt text, polls, content warnings, scheduling, deleting or editing posts after the fact.

## Anti-goals
- A post the user didn't ask for. Posting is always explicit per entry; no "post everything" mode.
- A publish that fails or stalls because the instance is down. The post is a follow-up step, never part of the publish.
- Secrets (tokens, client secrets) in git, logs, fixtures or the frontmatter.

## Constraints
- `core/` stays cgo-free and OS-free. Credentials only via `core/secrets`. No network in unit tests: a fake Mastodon-API server in `core/internal/fakemasto` (in-process, like `fakepds`).
- Local-first: nothing here makes saving depend on the network. Only Publish and the explicit post/refresh actions talk to the instance.
- No backward compatibility work (standing preference).

## Approaches considered
1. **Mastodon API only, built directly.** Smallest, but Misskey later means a rewrite.
2. **Small `Provider` interface, Mastodon implemented first.** *Chosen.* Same effort now plus one interface (`Post`, `Replies`, later `Timeline`, `React`), like `deployProvider` (ADR 0052). Misskey becomes one adapter.
3. **Bridge only (Bridgy Fed).** No code, but no sign-in, no replies in the app, no reading. Doesn't meet the goal.
Ruled out: ActivityPub client-to-server. Mastodon doesn't implement it.

## Design

### Core: `core/fediverse`
- `Provider` interface; `mastodon` implementation.
- **Sign-in.** Instance address entered by the user. The app registers itself per instance (`POST /api/v1/apps`, no pre-registered client ID or domain), then OAuth 2 authorization code with PKCE through the same localhost callback used for atproto (ADR 0016). Scopes: `profile read:accounts read:statuses write:statuses`. The client ID and secret per instance are stored per device in the keychain with the token.
- **Instance facts** from `GET /api/v2/instance`: character limit, so the editor can warn before posting.
- **Post:** `POST /api/v1/statuses` with an `Idempotency-Key` (derived from site, entry path and publish commit), so a retry after a timeout can't double-post.
- **Replies and counts:** `GET /api/v1/statuses/:id/context` plus the status's reply, favourite and boost counts. Replies come from the user's own instance, so replies that haven't federated to it are missing; the UI says so.
- Tests run against `core/internal/fakemasto`. An opt-in real-instance test (`PRESSROOM_REAL_FEDIVERSE=1`, instance and token from env) is not part of CI.

### Identities (device-local, like ADR 0015)
- A fediverse identity: instance, account ID, `acct` handle, avatar. Listed in `fediverse.json`; session in one keychain value `fediverse:<id>`.
- Settings > Services gets a Fediverse section next to atproto: sign in, sign out. Removal is refused while a site posts as that identity.
- An expired or revoked token shows as "sign in again"; it never blocks publishing.

### Per-site settings: `.pressroom/fediverse.yml` (committed)
- The account (`acct`, instance URL), the frontmatter key the app owns (`fediverse` by default; fixed once on), and per collection `post: explicit | off` (default `off`), a text template (default `{title}\n\n{url}`; also `{summary}`, `{tags}` as hashtags), and visibility (`public | unlisted`, default `public`).
- Needs the site's https address (same field atproto uses). Invalid file: the feature is off and Settings shows why; never blocks the site.

### Entries
- Under the site's key an entry may hold `{ url, id, instance }` of its post. The form never shows or sends this key.
- **On Publish** with "Also post to the fediverse" ticked (offered only when a collection allows it and an identity is signed in on this device): the app pushes the squash commit as today, then posts, then writes the URL back as a direct save (a follow-up commit). Unlike atproto, the URL isn't known before the post exists, so the entry briefly has no link; that is why the post is made after the push and the link is written after the post.
- **Failure is a state, not an error:** push succeeded, post didn't → "Not posted yet" with Retry (idempotency key makes this safe). Signed out on this device is the same state.
- The post text is built from the template, shortened to the instance limit (the link is never cut); the dialog shows the final text and can edit it before sending.

### UI
- Publish dialog: one checkbox, a visibility select, the editable text with a character counter.
- Entry view: a "Fediverse" panel with the post link, counts, and replies (author, time, text, link to open on the instance). Refresh is manual plus on open; no background polling in this slice.
- Reuse the existing reaction/reply row components from the Reader where they fit.

### API (`core/api`)
`ListFediverseIdentities`, `StartFediverseSignIn` / `CompleteFediverseSignIn`, `RemoveFediverseIdentity`, `GetFediverseSettings` / `SaveFediverseSettings`, `PostEntryToFediverse`, `GetEntryFediverse` (post + replies). Per AGENTS.md rule 8: edit `core/api`, run `pnpm bindings`, update `ui/bridge` and `desktop/frontend/src/bridge/wails.ts` together, plus the fake bridge in `ui/app/test/support/`.

## Left to the builder
- Exact copy and layout of the panel and dialog (UI redesign sprint is later; keep it functional).
- Whether the PKCE and loopback redirect work on every listed server; check against Mastodon, GoToSocial and Pleroma docs, and fall back to the out-of-band code flow for a server that refuses `http://127.0.0.1`.
- Reply threading depth shown (flat list is enough).

## Parked
- **Followable site via a per-site Cloudflare Worker inbox** (plan option 3): a design of its own, only if wanted. We already link Cloudflare per site (ADR 0052). The hosted service (option 4) stays out.
- Slice 2 (reading) and Misskey.
