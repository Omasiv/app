# Fediverse posting and replies Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Connect an existing Mastodon-API account, post a published entry to it, and show that post's replies and counts on the entry. No server.

**Architecture:** New `core/fediverse` (Provider interface, Mastodon implementation, OAuth with PKCE after per-instance app registration). `core/api` adds device-local identities (`fediverse.json` + keychain, mirroring `atproto_identity.go`), committed site settings (`.pressroom/fediverse.yml`, mirroring `schema/atproto.go`), and a post step that runs after Publish (mirroring `PostToBluesky`). The UI adds a Services section, site settings, a Publish checkbox and an entry panel.

**Tech Stack:** Go 1.26 (stdlib `net/http`, no new dependencies), the existing `core/secrets`, `core/frontmatter`, `core/gitsync`; React/TS in `ui/*`; in-process fake server for tests.

**Spec:** `docs/superpowers/specs/2026-11-21-fediverse-posting-design.md`, decision `docs/adr/0054-fediverse-posting.md`.

## Global Constraints

- `core/` is cgo-free and OS-free; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` must stay green.
- Tokens and client secrets only through `core/secrets` (key `fediverse:<id>`); never in git, logs, fixtures, test output or the frontmatter.
- No network in unit tests: `core/internal/fakemasto` only. Real-instance test is opt-in via `PRESSROOM_REAL_FEDIVERSE=1`.
- Scopes: `profile read:accounts read:statuses write:statuses`.
- Settings file `.pressroom/fediverse.yml`; frontmatter key default `fediverse`, fixed once on; per collection `post: explicit | off` (default `off`); template default `{title}\n\n{url}` (also `{summary}`, `{tags}`); visibility `public | unlisted`, default `public`.
- Entry link value: `{ url, id, instance }`. The form never shows or sends this key.
- Unchanged files stay byte-identical; every frontmatter change gets a golden test (AGENTS.md rule 5).
- API change = edit `core/api`, `pnpm bindings` (restore the reordered enum in `core/schema/models.ts` with `git checkout`), update `ui/bridge`, `desktop/frontend/src/bridge/wails.ts` and `ui/app/test/support/fakeBridge.ts` in the same commit (rule 8).
- No default exports in `ui/*`; new CSS goes in a feature file added to the `app.css` index; tests only in `test/` mirroring `src/`.
- No backward-compatibility code. Keep UI functional, not designed.

## Review Focus

- Instance typed as `mastodon.social`, `https://mastodon.social/`, or a pasted handle `@alice@mastodon.social` → all normalise to one https origin; `http://` refused except `localhost`/`127.0.0.1`. (Task 2)
- Token revoked or expired mid-use (401) → "sign in again", publish unaffected, no crash. (Tasks 4, 6)
- Request times out after the instance accepted the post, then Retry → same status returned via the idempotency key, no duplicate, URL still written back. (Task 6)
- Text with emoji, CJK or a long URL near the limit → the link is never cut; URLs count as the instance's reserved length, not their real length. (Task 6)
- Replies for a post that was deleted or made private (404/403) → "post no longer available", entry still opens. (Task 6)

---

### Task 1: Fake Mastodon server and API client

**Files:**
- Create: `core/internal/fakemasto/fakemasto.go`, `core/fediverse/doc.go`, `core/fediverse/types.go`, `core/fediverse/mastodon.go`
- Test: `core/fediverse/mastodon_test.go`

**Interfaces:**
- Produces (`core/fediverse/types.go`):
  - `type Provider interface { Instance(ctx) (InstanceInfo, error); Verify(ctx) (Account, error); Post(ctx, in PostInput) (Post, error); Replies(ctx, id string) (Thread, error) }`
  - `type InstanceInfo struct { MaxChars, URLChars int }`, `type Account struct { ID, Acct, DisplayName, Avatar string }`
  - `type PostInput struct { Text, Visibility, Language, IdempotencyKey string }`, `type Post struct { ID, URL string }`
  - `type Reply struct { ID, URL, AuthorAcct, AuthorName, Avatar, HTML string; At time.Time }`
  - `type Thread struct { Replies []Reply; ReplyCount, Favourites, Boosts int }`
  - `var ErrUnauthorized, ErrNotFound error` (mapped from 401, 404/403).
- Produces (`mastodon.go`): `func NewMastodon(instance string, token string, hc *http.Client) Provider`.
- Produces (`fakemasto`): `fakemasto.New() *Server` with `Server.Client() *http.Client` (routes `https://masto.example.com` in-process), `Server.URL`, `Server.Token`, `Server.Posts()` (received statuses), `Server.DropNextResponse()` (accept the post, then fail the response, to test retries), `Server.Revoke()`.

- [ ] **Step 1: Write failing tests** `TestPostSendsIdempotencyKey`, `TestPostRetryReturnsSameStatus` (DropNextResponse, then same key → same `Post.ID`, `len(Posts())==1`), `TestInstanceLimits` (from `/api/v2/instance` `configuration.statuses.max_characters` and `characters_reserved_per_url`), `TestRepliesFromContext` (`/api/v1/statuses/:id/context` descendants plus counts from the status), `TestUnauthorizedAndMissing` (`ErrUnauthorized` after `Revoke`, `ErrNotFound` for an unknown id).
- [ ] **Step 2: Run** `go test ./core/fediverse/ -run 'TestPost|TestInstance|TestReplies|TestUnauthorized'`; expect FAIL (package missing).
- [ ] **Step 3: Implement** the fake (statuses stored by idempotency key; replies injectable via `Server.AddReply`) and `mastodon.go` (bearer token, JSON decode, 20s timeout, errors wrapped with `%w`, HTML left as-is for the UI to sanitize).
- [ ] **Step 4: Run** the same command; expect PASS. Run `CGO_ENABLED=0 go build ./core/...`.
- [ ] **Step 5: Commit** `Add core/fediverse Mastodon client and fake server. M6`

### Task 2: Sign-in (app registration, OAuth with PKCE)

**Files:**
- Create: `core/fediverse/oauth.go`, `core/fediverse/instance.go`
- Modify: `core/internal/fakemasto/fakemasto.go` (add `/api/v1/apps`, `/oauth/authorize` that approves at once, `/oauth/token`, PKCE check, optional `RefuseLoopback` to force the code-paste fallback)
- Test: `core/fediverse/oauth_test.go`, `core/fediverse/instance_test.go`

**Interfaces:**
- Consumes: Task 1 types and fake; the loopback callback pattern in `core/atproto/oauth_callback.go` (reuse its helper if exported, else copy the small listener).
- Produces:
  - `func NormalizeInstance(in string) (string, error)` returns `https://host` (no path, no trailing slash).
  - `type App struct { ClientID, ClientSecret string }`
  - `type Session struct { Instance string; App App; AccessToken string }`
  - `func Begin(ctx, hc *http.Client, instance string) (*Login, error)`; `Login.AuthURL() string`; `Login.Wait(ctx) (Session, error)`; `Login.Cancel()`. If the server refuses the loopback redirect, `Begin` falls back to the out-of-band flow and `Login.NeedsCode() bool` is true; `Login.Submit(code string)` completes it.

- [ ] **Step 1: Write failing tests** `TestNormalizeInstance` (table: `mastodon.social`, `https://mastodon.social/`, `@alice@mastodon.social`, `HTTPS://Mastodon.Social/@alice` → `https://mastodon.social`; `http://example.com` and `""` error; `http://127.0.0.1:8080` allowed), `TestSignInPKCE` (registers app once per instance, token exchange sends the verifier, `Session.AccessToken` set), `TestSignInFallsBackToCode` (`RefuseLoopback`), `TestStateMismatchRejected`.
- [ ] **Step 2: Run** `go test ./core/fediverse/ -run 'Normalize|SignIn|State'`; expect FAIL.
- [ ] **Step 3: Implement** with scopes from Global Constraints, a random `state`, S256 challenge, 10-minute bound like `atprotoSignInTimeout`.
- [ ] **Step 4: Run** the same command; expect PASS.
- [ ] **Step 5: Commit** `Add fediverse sign-in with per-instance app registration. M6`

### Task 3: Site settings file in `core/schema`

**Files:**
- Create: `core/schema/fediverse.go`
- Modify: `core/schema/schema.go` (add `Fediverse *Fediverse` to `Schema`, call `loadFediverse` beside `loadAtproto`)
- Test: `core/schema/fediverse_test.go` with `testdata/fediverse/*`

**Interfaces:**
- Produces: `type Fediverse struct { Acct, Instance, Key string; Collections map[string]FediverseCollection }`, `type FediverseCollection struct { Post, Template, Visibility string }`, `ParseFediverse([]byte) (*Fediverse, error)`, `CheckFediverse(f *Fediverse, collections []Collection) error`, `MarshalFediverse(Fediverse) ([]byte, error)`, `DefaultFediverseKey = "fediverse"`, `DefaultTemplate = "{title}\n\n{url}"`.
- Mirrors `schema/atproto.go` (`ParseAtproto`, `CheckAtproto`, `MarshalAtproto`, `loadAtproto`); an invalid file sets a reason on the schema and leaves the feature off, never failing `Load`.

- [ ] **Step 1: Write failing tests** `TestParseFediverse` (defaults filled: `post: off`, template, `public`), `TestInvalidFediverseNeverBlocksLoad` (bad visibility, unknown collection, key clash with the atproto key), `TestMarshalFediverseRoundTrip` (golden file).
- [ ] **Step 2: Run** `go test ./core/schema/ -run Fediverse`; expect FAIL.
- [ ] **Step 3: Implement** as above.
- [ ] **Step 4: Run** same; expect PASS, then `go test ./core/schema/`.
- [ ] **Step 5: Commit** `Add .pressroom/fediverse.yml settings to schema. M6`

### Task 4: Identities in `core/api`

**Files:**
- Create: `core/api/fediverse_identity.go`
- Test: `core/api/fediverse_identity_test.go`

**Interfaces:**
- Consumes: Task 2 `Begin`/`Login`/`Session`; `core/secrets`; the structure of `atproto_identity.go` (doc file, per-device JSON, sign-in map with timeout).
- Produces on `*Service`:
  - `ListFediverse() ([]FediverseIdentity, error)`
  - `StartFediverseSignIn(ctx, instance string) (FediverseSignIn, error)` (`FediverseSignIn{ID, AuthURL string; NeedsCode bool}`)
  - `SubmitFediverseCode(signInID, code string) error`
  - `WaitFediverseSignIn(ctx, signInID string) (FediverseIdentity, error)`
  - `CancelFediverseSignIn(signInID string) error`
  - `RemoveFediverse(id string) error` (`ErrFediverseInUse` when `sitesPostingAs` finds a site)
  - internal `fediverseProvider(ctx, acct string) (fediverse.Provider, error)` returning `ErrFediverseNoSession` on a missing or 401 token.
- `FediverseIdentity{ID, Instance, Acct, DisplayName, Avatar string; CreatedAt time.Time}`; file `fediverse.json`; secret `fediverse:<id>` holds `{app, accessToken}` as one JSON.

- [ ] **Step 1: Write failing tests** `TestSignInStoresTokenOnlyInKeychain` (read `fediverse.json` bytes, assert no token or secret substring), `TestSignInAgainReplacesSession` (same instance+account ID), `TestRemoveRefusedWhileSiteUses`, `TestRevokedTokenGivesNoSession` (`ErrFediverseNoSession`, identity kept).
- [ ] **Step 2: Run** `go test ./core/api/ -run Fediverse`; expect FAIL.
- [ ] **Step 3: Implement** with the in-memory `secrets` store and fakemasto `Client()` injected through the same hook `atprotoClient()` uses.
- [ ] **Step 4: Run** same; expect PASS.
- [ ] **Step 5: Commit** `Add fediverse identities. M6`

### Task 5: Site settings in `core/api`

**Files:**
- Create: `core/api/fediverse_site.go`
- Test: `core/api/fediverse_site_test.go`

**Interfaces:**
- Consumes: Task 3 schema functions, Task 4 identities, `withSiteRepo`/`CommitToMain` as used in `atproto_site.go`.
- Produces: `GetFediverseSettings(siteID) (FediverseSiteStatus, error)` (`{On bool; Settings FediverseSettings; Problem string; Identity *FediverseIdentity}`), `SaveFediverseSettings(ctx, siteID string, in FediverseSettings) (FediverseSiteStatus, error)` (writes the file, one commit, no network), `DisableFediverse(ctx, siteID) error` (deletes the file; entry links stay).
- Requires the site's https address (the field atproto uses); refuse otherwise with a clear message.

- [ ] **Step 1: Write failing tests** `TestSaveWritesFileOnce` (single commit, byte-exact golden), `TestSaveRefusedWithoutSiteAddress`, `TestKeyFixedOnce` (changing `Key` after on is refused), `TestInvalidFileReportsProblemAndOffersDisable`.
- [ ] **Step 2: Run** `go test ./core/api/ -run FediverseSite`; expect FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** same; expect PASS.
- [ ] **Step 5: Commit** `Add fediverse site settings. M6`

### Task 6: Post an entry and read replies

**Files:**
- Create: `core/api/fediverse_post.go`, `core/fediverse/text.go`
- Test: `core/fediverse/text_test.go`, `core/api/fediverse_post_test.go`, golden files under `core/api/testdata/fediverse/`

**Interfaces:**
- Consumes: Tasks 1, 4, 5; `loadPostEntry` pattern in `atproto_bluesky.go`; `frontmatter.Parse` / `doc.Set` for the write-back.
- Produces:
  - `fediverse.BuildText(template string, f TextFields, limit, urlChars int) string` where `TextFields{Title, URL, Summary string; Tags []string}`; counts every URL as `urlChars`, never cuts the URL, shortens `{summary}` first, then the title with `…`, counts runes not bytes.
  - `PreviewFediversePost(ctx, siteID string, ref EntryRef) (FediversePreview, error)` → `{Text, Visibility string; Limit, UsedChars int}`.
  - `PostEntryToFediverse(ctx, siteID string, ref EntryRef, in FediversePostInput) (FediversePost, error)` with `FediversePostInput{Text, Visibility string}`; sends `IdempotencyKey = sha256(siteID + "\x00" + path)`; errors `ErrAlreadyPosted`, `ErrFediverseNoSession`; the entry must be published and its collection `post: explicit`; on success commits `{url,id,instance}` under the site's key to main (one commit, "Post <path> to the fediverse"); if the write-back fails the error names the post URL.
  - `GetEntryFediverse(ctx, siteID string, ref EntryRef) (EntryFediverse, error)` → `{State: "off"|"ready"|"posted"|"signedout", Post *FediversePost, Counts{Replies,Favourites,Boosts int}, Replies []FediverseReply, Gone bool}`; `Gone` when the instance answers 404/403.

- [ ] **Step 1: Write failing tests**
  - `TestBuildText`: table with a 500-char limit and a 23-char URL reserve: emoji, CJK, a 200-char URL, `{tags}` as `#a #b`, title longer than the limit; assert `utf8.RuneCountInString` accounting and that the URL survives intact.
  - `TestPostWritesLinkBack` (golden: only the key's lines change; other files and other frontmatter lines byte-identical; TOML and YAML fixtures).
  - `TestPostRetryNoDuplicate` (fakemasto `DropNextResponse`; first call errors, second returns the same `Post.ID`, `len(Posts())==1`, link written once).
  - `TestPostRefusedWhenNotPublishedOrCollectionOff`, `TestAlreadyPosted`.
  - `TestStates` (off / ready / posted / signedout after `Revoke`), `TestRepliesGoneWhenPostDeleted`.
- [ ] **Step 2: Run** `go test ./core/fediverse/ ./core/api/ -run 'BuildText|Fediverse|Post|States|Gone'`; expect FAIL.
- [ ] **Step 3: Implement** the three API methods and `BuildText`.
- [ ] **Step 4: Run** same; expect PASS, then `go vet ./core/... && go test ./core/...`.
- [ ] **Step 5: Commit** `Post entries to the fediverse and read replies. M6`

### Task 7: Bindings and bridge

**Files:**
- Modify: `core/api` (exported types are already there), `ui/bridge/src/bridge.ts`, `ui/bridge/src/index.ts`, `desktop/frontend/src/bridge/wails.ts`, `ui/app/test/support/fakeBridge.ts`
- Create: `ui/bridge/src/types/fediverse.ts`
- Test: `ui/app/test/support/fakeBridge.test.ts` (extend)

**Interfaces:**
- Produces bridge methods named like the atproto ones: `listFediverse`, `startFediverseSignIn`, `submitFediverseCode`, `waitFediverseSignIn`, `cancelFediverseSignIn`, `removeFediverse`, `getFediverseSettings`, `saveFediverseSettings`, `disableFediverse`, `previewFediversePost`, `postEntryToFediverse`, `getEntryFediverse`; TS types mirror the Go types in Tasks 4–6.

- [ ] **Step 1:** Write failing fake-bridge test: `postEntryToFediverse` then `getEntryFediverse` returns `State: "posted"`.
- [ ] **Step 2:** Run `pnpm exec vitest run ui/app/test/support`; expect FAIL.
- [ ] **Step 3:** `pnpm bindings`, then `git checkout core/schema/models.ts` if it reorders the enum; add the types, bridge interface, Wails adapter and fake.
- [ ] **Step 4:** Run the same, then `cd desktop/frontend && pnpm exec tsc --noEmit`; expect PASS and clean.
- [ ] **Step 5: Commit** `Add fediverse to the bridge. M6`

### Task 8: Settings UI (identities and site settings)

**Files:**
- Create: `ui/app/src/settings/FediverseIdentities.tsx`, `ui/app/src/settings/SiteFediverse.tsx`, `ui/app/src/styles/fediverse.css` (add to the `app.css` index)
- Modify: `ui/app/src/settings/AccountSettings.tsx` (Services page, after atproto), `ui/app/src/settings/Settings.tsx` / `settingsTabs.ts` (a Fediverse block under the Publishing tab, beside atproto), `ui/app/src/settings/index.ts`
- Test: `ui/app/test/settings/FediverseIdentities.test.tsx`, `ui/app/test/settings/SiteFediverse.test.tsx`

**Interfaces:** Consumes Task 7 bridge methods. Behaviour: an instance field with Sign in; when `needsCode` a code field; a list with Remove (shows the in-use message); site block with account select, per-collection `post`, template, visibility, and the "needs the site address" message.

- [ ] **Step 1: Write failing tests** `signs in and lists the account`, `shows the code field when the server needs it`, `remove shows the in-use message`, `saves per-collection settings`.
- [ ] **Step 2:** Run `pnpm exec vitest run ui/app/test/settings/Fediverse`; expect FAIL.
- [ ] **Step 3:** Implement following `AtprotoIdentities.tsx` and `SiteAtproto.tsx`.
- [ ] **Step 4:** Run same; expect PASS.
- [ ] **Step 5: Commit** `Add fediverse settings screens. M6`

### Task 9: Publish checkbox and entry panel

**Files:**
- Create: `ui/app/src/content/FediversePanel.tsx`, `ui/app/src/content/FediversePost.tsx` (dialog body: editable text, counter, visibility)
- Modify: `ui/app/src/content/PublishReview.tsx` (checkbox beside "Also publish to atproto", shown only when the collection allows and an identity is signed in; after a successful publish call `postEntryToFediverse`, and on failure show "Not posted yet" with Retry, never failing the publish), `ui/app/src/content/EntryScreen.tsx` (mount the panel)
- Test: `ui/app/test/content/FediversePanel.test.tsx`, `ui/app/test/flows/fediverse-publish.test.tsx`

**Interfaces:** Consumes `previewFediversePost`, `postEntryToFediverse`, `getEntryFediverse`. The panel shows state, post link, counts, a flat reply list (author, time, text sanitized, link out), a "replies from other servers may be missing" note, a manual Refresh, "post no longer available" when `gone`, "Sign in again" when `signedout`.

- [ ] **Step 1: Write failing tests** `checkbox hidden when collection is off or no identity`, `publish succeeds even if the post fails and offers Retry`, `retry posts once`, `panel lists replies and counts`, `panel says the post is gone`, `reply HTML is sanitized` (a `<script>` and an `onerror` attribute are dropped).
- [ ] **Step 2:** Run `pnpm exec vitest run ui/app/test/content/Fediverse ui/app/test/flows/fediverse`; expect FAIL.
- [ ] **Step 3:** Implement; reuse the Reader's reply row component if its props fit, else a small local one.
- [ ] **Step 4:** Run same, then `pnpm test`; expect PASS.
- [ ] **Step 5: Commit** `Post to the fediverse on publish; show replies. M6`

### Task 10: Real-instance check, docs and final verification

**Files:**
- Create: `core/api/realfediverse_test.go` (skipped unless `PRESSROOM_REAL_FEDIVERSE=1`; env `PRESSROOM_FEDIVERSE_INSTANCE`; runs sign-in, one unlisted post, reads replies; deletes the post)
- Modify: `AGENTS.md` (section 4 opt-in command; section 7 one sentence; section 3 table row for `core/fediverse`), `docs/adr/0054-fediverse-posting.md` (status accepted, with what the PKCE and loopback check found)

- [ ] **Step 1:** Add the skipped test and run `go test ./core/api/ -run RealFediverse`; expect SKIP.
- [ ] **Step 2:** Run the full verification:
  ```sh
  go vet ./core/... ./desktop/... && go test ./core/... ./desktop/...
  CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/
  pnpm exec vitest run ui && (cd desktop/frontend && pnpm exec tsc --noEmit && pnpm exec vite build)
  ```
  Expected: no failures (macOS linker warnings are fine).
- [ ] **Step 3:** With a real instance (the user's), run the opt-in test; record in the ADR whether loopback PKCE worked on that server family.
- [ ] **Step 4: Commit** `Fediverse: real-instance check and docs. ADR 0054. M6`
- [ ] **Step 5:** Write the next `.handoff/` file (not committed).

## Self-review

- **Coverage:** sign-in (2), instance limits and post and replies (1, 6), identities (4), site file (3, 5), entry link and write-back (6), failure states and idempotency (6, 9), UI (8, 9), API and bindings rule (7), opt-in real test and docs (10). Reading, Misskey and the Worker inbox are non-goals.
- **Types:** `Provider`, `Session`, `FediverseIdentity`, `FediverseSettings`, `EntryFediverse` are named once in Tasks 1–6 and reused as such in 7–9.
- **Known deviation from ADR wording:** the post step is its own API call that the Publish dialog invokes after a successful publish (as `PostToBluesky` is), not code inside `Publish`. The behaviour the ADR specifies is the same.
