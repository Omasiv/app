# AGENTS.md

Instructions for any coding agent (Claude Code, Codex, Copilot, Gemini, etc.) working in this repo. Humans: this is a good orientation too.

## 1. Before you start: read the handoff

1. Read `.handoff/README.md` (the protocol) and the **newest** file in `.handoff/` (highest number). It says where the last session stopped, what's in flight and what to do next.
2. If the handoff and the code disagree, trust the code, and say so in your own handoff.
3. `.handoff/` is gitignored on purpose. Never commit it, never move its contents into tracked files unless asked.

## 2. What this project is

`pressroom` (temporary codename) is a git-backed Markdown CMS for static sites: a Wails desktop app now, an Expo mobile app later, both on one Go core. No backend server; the app talks git directly to GitHub, GitLab, Bitbucket or any git host.

Read in this order when you need depth: `docs/plan.md` (repo plan, API, milestones) → `docs/adr/` (decisions) → `docs/design/technical-feasibility.md` (why, and spike results) → `docs/spikes/*.go.txt` (working spike code to port).

## 3. Layout

| Path | Rule |
|---|---|
| `core/` | All logic. Go module `github.com/webxsid/pressroom/core`. **No cgo, no OS-specific code, no UI.** |
| `core/api/` | The only public surface. JSON-serialisable types. Shells bind this; nothing else from core is imported by shells except interfaces they implement (e.g. `core/secrets`) |
| `desktop/` | Wails v3 shell. Thin: registers `api.Service`, implements OS pieces (keychain, dialogs, file watching, menus) |
| `desktop/frontend/` | Vite + React app. Adapts generated bindings to `@pressroom/bridge` in `src/bridge/` |
| `desktop/frontend/bindings/` | **Generated** by `pnpm bindings`. Committed. Never hand-edit |
| `ui/theme` | Design tokens (plain data) and the Tamagui config at `@pressroom/theme`; `ThemeProvider`/`useThemeMode` at `@pressroom/theme/web` (ADR 0023). Only `src/web/` may touch the DOM |
| `ui/components` | Design-language components on Tamagui: buttons (`Button`, `IconButton`, `RowButton`, `Chip`), form controls (`Segmented`, `Field`, …), `Section`/`Card`/`Notice`/`Badge`, `Tabs`, `Menu`, `Dialog` (and full-screen), `Sheet`, `Popover`, `ActionBar`, `Fab`, `Kbd`, nav, toasts. Screens build from these: a missing piece is added here (with a test and an entry at `/gallery.html` under `pnpm dev`), never hand-rolled in a screen, and screen CSS never restyles a library piece from outside. The page is flat: one background, regions separated by `Divider` or a 1px `--hair` line, never boxed; only floating layers (pills, overlays, toasts) have elevation; controls keep their shape |
| `ui/commands` | Command registry: `useCommands` for a screen's actions and shortcuts, one tinykeys listener in `src/web/` (ADR 0024). Don't add `keydown` listeners elsewhere |
| `ui/palette` | Command palette (`$mod+k`): `usePaletteSource` adds a result group while mounted; actions come from `ui/commands` (ADR 0025) |
| `ui/app` routing | `react-router` memory router; every screen has an address in `src/shell/routes.ts`; navigate with `go`/`dispatch` from `useNav` (ADR 0038) |
| `ui/*` | Shared React/TS packages. **Never import Wails or `@wailsio/runtime` here**; talk to the core only through `@pressroom/bridge`. Code in `src/`, grouped by feature (one folder per feature, each with an `index.ts`); tests only in `test/`, mirroring `src/` (cross-screen tests in `ui/app/test/flows/`, the fake bridge in `ui/app/test/support/`) |
| `ui/app/src/styles/` | `app.css` is only an index of `@import`s in cascade order; put new rules in the file for their feature (or a new one, added to the index), never in `app.css` |
| `spec/` | `pressroom.schema.json` and test fixture sites |
| `mobile/` | Placeholder. Don't add code until asked |
| `core/datafile/` | Edits YAML/TOML/JSON data and config files (or one section) without mangling them |
| `core/fediverse/` | Fediverse accounts over the Mastodon API: `Provider`, sign-in (per-instance app registration, PKCE), post text (ADR 0054) |
| `core/internal/fakepds/` | In-process atproto PDS + OAuth server for tests |
| `core/micropub/` | Micropub client: config query, form-encoded entry creation (ADR 0058) |
| `core/internal/fakemicropub/` | In-process Micropub endpoint for tests |
| `ui/app/src/crosspost/` | Cross-post words and statuses, destination descriptor table, entry cards and publish rows (ADR 0060). A new destination is one entry in `destinations.tsx` |
| `core/api/outbox*.go` | The cross-post Outbox (durable paced queue, `PlanCrosspost`, `PlanCatchUp`, `ListCrosspostStatus`; ADR 0061) |
| `ui/app/src/outbox/` | Outbox dialog and pill, bulk review, Catch up |
| `core/longform/` | Prepares an entry as an article: absolute links, canonical URL, shortcode warnings (ADR 0059) |
| `core/devto/` | dev.to (Forem API v1) client: key check, article creation |
| `core/internal/fakedevto/` | In-process dev.to for tests |
| `core/internal/fakemasto/` | In-process Mastodon-API server for tests (statuses, idempotency keys, OAuth with PKCE) |
| `core/gitsync/gitsync_checkout.go` | Local sites: `OpenCheckout` on a user's folder, refs under `refs/pressroom/<siteID>/`, the publish branch moved through an `Advancer` (ADR 0063) |
| `desktop/platform/localgit.go` | `api.LocalGit` on system git: probe a folder, move a branch with `reset --keep` or `update-ref`, sign with `commit-tree -S` |
| `ui/app/src/local/` | Open a folder, local-site settings, dock line and words |
| `tools/gomobile-smoke/` | Must keep building; proves core is mobile-safe |
| `docs/` | Plan, ADRs, design docs, spikes |
| `examples/` | One small buildable site per generator (Hugo, Zola, Jekyll, Astro, Eleventy) for manual testing; see `examples/README.md`. Not in the pnpm workspace |

## 4. Commands

Run from the repo root unless noted.

```sh
pnpm install                      # JS deps for ui/* and desktop/frontend
pnpm dev                          # run the desktop app with hot reload (wails3 dev)
pnpm bindings                     # regenerate TS bindings after any core/api change
pnpm test                         # go test ./core/... ./desktop/... + tsc type-check + vitest (ui/*)
pnpm test:ui                      # vitest only: screens against the fake bridge
go test ./core/...                # Go tests only
CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/   # mobile-safety check
go vet ./core/... ./desktop/...
pnpm format                       # Prettier (ts, tsx, css, json; 100 columns) + golines + gofumpt (Go; 100 columns). CI runs `pnpm format:check`
# one-time: go install mvdan.cc/gofumpt@v0.12.0 github.com/segmentio/golines@v0.13.0
# opt-in, needs a browser: a real GitHub sign-in, clone and sync (ADR 0010)
PRESSROOM_REAL_GITHUB=1 PRESSROOM_GITHUB_CLIENT_ID=... PRESSROOM_GITHUB_REPO=https://github.com/<you>/<repo>.git \
  go test ./core/api/ -run RealGitHub -v -timeout 20m
# opt-in, needs a browser: a real atproto sign-in (ADR 0016)
PRESSROOM_REAL_ATPROTO=1 PRESSROOM_ATPROTO_HANDLE=<you>.bsky.social go test ./core/api/ -run RealAtproto -v -timeout 15m
# opt-in, needs a browser: a real fediverse sign-in (ADR 0054); add PRESSROOM_FEDIVERSE_WRITE=1 to send one unlisted post (delete it by hand)
PRESSROOM_REAL_FEDIVERSE=1 PRESSROOM_FEDIVERSE_INSTANCE=mastodon.social go test ./core/api/ -run RealFediverse -v -timeout 15m
# opt-in, needs Node: build examples/astro and examples/eleventy with the app's feed (npm install in each first)
PRESSROOM_EXAMPLES=1 go test ./core/feed -run Examples -v
cd desktop/frontend && pnpm exec tsc --noEmit && pnpm exec vite build
```

Toolchain: Go 1.26+, Node 22+, pnpm 10.28, Wails CLI v3.1.0 (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`).

## 5. Hard rules

1. **Keep `core/` cgo-free and OS-free.** Anything needing the OS becomes an interface in core, implemented in `desktop/` (later `mobile/`).
2. **Git is the sync layer** (ADR 0002). Drafts live on `<prefix>/drafts/<collection>/<slug>` branches; publish = squash by tree construction + one push that also deletes the draft branch. No merge or rebase engines. **Saves are local** (ADR 0032): `SaveDraft` commits on a local tip and never touches the network; `Sync` (`PushDrafts`) fast-forwards the host's draft branches in one fetch + one push; `Publish` is the one write that goes to the host when asked (offline it becomes a request). **Publish-branch writes are held** (ADR 0062): direct saves and settings writes commit on a local tip of the publish branch and go to the host only with Push changes (`PushHeld`) or a Publish, in one push.
3. **Worktree-less git** (ADR 0003): read from the object DB, write commits by building trees. Don't add code paths that require a checked-out worktree in core.
4. **Always fetch and compare before pushing.** Don't rely on push errors (go-git reports stale pushes in shallow clones as `object not found`).
5. **Never mangle user files.** Frontmatter edits patch only changed lines; unchanged files must stay byte-identical. Add a golden test for every frontmatter change.
6. **Credentials** only go through `core/secrets` → OS keychain. Never write tokens to `.git/config`, logs, fixtures or test output.
7. **No network in unit tests.** Use `core/internal/testgit` (in-process smart-HTTP git server). Real-host tests are opt-in and nightly.
8. **API changes:** edit `core/api`, run `pnpm bindings`, update `ui/bridge` and `desktop/frontend/src/bridge/wails.ts` in the same change.
9. **Dependencies:** pin versions. Licence must be compatible with AGPL-3.0-or-later (MIT, BSD, Apache-2.0, MPL-2.0, LGPL, GPL-3.0 are fine; no proprietary, SSPL or "non-commercial" licences). Ask before adding anything large.
10. **Codename:** `pressroom` will be renamed. Don't scatter it in prose or user-facing strings beyond what's needed; keep identifiers consistent so one find-and-replace works.

## 6. Conventions

- Go: standard `gofmt`, `go vet` clean, errors wrapped with `%w`, table-driven tests, no global state in core (pass dependencies in).
- TypeScript: strict mode, function components, no default exports in `ui/*` packages.
- Commits: small and focused, imperative subject ("Add squash publish to gitsync"). Reference the milestone (M0-M6) in the body.
- Branches: `m<N>/<short-topic>` for milestone work.
- Docs: a decision that changes architecture gets an ADR in `docs/adr/` (next number, same format).

## 7. Current focus

**M0** (repo skeleton + CI), **M1** (`core/gitsync`) and **M2** are done. M2 is `core/frontmatter` (ADR 0006), `core/schema` (config parsers, inference adapters and `Load`; ADR 0007) and the schema API: `GetSchema` and `ProposeSchema` read a clone through `gitsync.Repo.FS` (ADR 0008). **M3** (`hosts + auth`) is done for the GitHub-first launch, checked against real GitHub on 2026-11-16: credentials and token sign-in are done (accounts, tokens in the OS keychain, private repositories over HTTPS, `RemoteInfo`; ADR 0009). GitHub sign-in through the device flow is done too, with tokens refreshed before use (ADR 0010); the client ID is build configuration set in `desktop/main.go`. Listing repositories through the app's installations and the add-site flow are done too (ADR 0010, "Repositories"). The first launch is GitHub-first: browser sign-in for GitLab and other hosts is parked until after it (token entry still works for them). **M4** (UI: browse + edit) is done: the content API (`ListEntries`, `GetEntry`, `SaveDraft`, `ListDrafts`; ADR 0011) and the interface in `ui/*` — onboarding (GitHub sign-in, add site), entry list, schema-driven form, CodeMirror editor with preview, drafts (ADR 0012). **M5a** (publish + sync) is done: `Publish`, `DiscardDraft`, `RestartDraft`, `SaveDirect`, `GetPublished`, tagged conflicts read with `conflictOf`, a conflict dialog and background sync (ADR 0013). **M5b** (media) is done too: `schema.Media`, `core/media` (process, names, LFS check, S3 SigV4), `AddMedia`/`GetMedia`, image fields, paste/drop and previews (ADR 0014). **M5c** (identities) is done too: git identities (label, avatar, commit author), object storage identities bound per device to a site's named media targets, and a Settings screen (ADR 0015). **M5d** (atproto) is done too: `core/atproto` (ported from Project DG), atproto identities through the localhost OAuth client, `.pressroom/atproto.yml`, Standard.site documents written on publish with the record URI in the entry's frontmatter, and Bluesky posts on request (ADR 0016). Sites can live in a folder of a repository (monorepos; `gitsync.Options.Root`, ADR 0017). Collections and fields can be edited in Settings > Collections, always written to `pressroom.yml` (`SaveCollections`, `schema.WritePressroom`; ADR 0018). RSS feeds are detected and edited per generator in Settings > Feed (`core/feed`, `GetFeed`/`SaveFeed`/`CheckFeedLive`; ADR 0019). Entries can be deleted, renamed or moved, and duplicated, each as a draft; their history (GitHub API + `FetchFile`) can be viewed and restored, deploy status shows after publishing, and a site can be removed from a device (ADR 0020). Single files (pages, data and config files or a section of one, `core/datafile`), value suggestions for tags and similar fields, and SEO (sitemap, robots.txt, sharing tags, in `core/feed`) are done too (ADR 0021). The Media page, with upload, remove, replace and an image editor that converts to WebP or AVIF and can rewrite entries as drafts (`core/media/edit.go`, `ConvertImage`; ADR 0039), is done too. Saved items (the reader's first slice: a library repository, saved copies via `core/clip`, Hacker News links, link and quote references in the editor) are done too (ADR 0022). Within M6, the Library is account-wide and local-first: it starts on the device with no host, a repository can be attached later or unlinked again (ADR 0041, `gitsync.AttachRemote`/`DetachRemote`), and a quick-save popover opens on ⌘⇧L. The Reader reading slice is done too: `core/reader` and the Reader API in `core/api`, its own repository set up the same way (subscriptions as OPML), a `/reader` screen with feed tree, list, article and Manage (ADR 0042), and Library and Reader repository pages in Settings. Reader Explore (curated RSS lists, ADR 0043) is done too. Reader reactions (Like and Comment on Bluesky and Standard.site posts, ADR 0044) are done too. The image editor has gradient backgrounds, canvas presets and editing before upload (ADR 0049). Deploy status works on any host through a build marker file, and focus writing lights the current paragraph (ADR 0050). GitLab (gitlab.com) browser sign-in uses the device flow and needs a registered application's client ID in `desktop/main.go` (ADR 0051). GitLab entry history and deploy status work too. A Cloudflare Pages or Worker project can be linked per site for build status and logs (Deploys page, Home and Overview status; ADR 0052). Settings are regrouped by subject: site tabs General, Collections, Media, Deploy, Publishing, Feed, SEO; account and app pages Git, Services (storage, atproto, deploy hosts), Library & Reader, Preferences (ADR 0053). Bookmark and quote are dropped: Save to Library and the Library's link and quote inserts already do both (ADR 0022, ADR 0044). Fediverse posting and replies are built (ADR 0054, slice 1): Mastodon-API accounts (Mastodon, Pleroma, Akkoma, GoToSocial, Pixelfed) signed in on the device, `.pressroom/fediverse.yml`, "Also post to the fediverse" on Publish and a Fediverse panel with replies on the entry; not yet tried against a real server. Reading (timeline, notifications) is slice 2, not started. Bluesky cross-posting is its own per-site setting (`.pressroom/bluesky.yml`) and no longer needs Standard.site (ADR 0055); the per-site Open web tab groups Publish (Standard.site) and Cross-post (Bluesky, fediverse), and a collection can cross-post automatically on publish, with a lasting per-entry skip (`crosspost` frontmatter key) and one Cross-post… dialog for posting by hand (ADR 0056). Post text is set per collection and can use `{body}`, `{date}` and any field (ADR 0057). Cross-post destinations share one core interface (`crossDest`), and Micropub (Micro.blog and compatible servers, token sign-in) is the third (ADR 0058). dev.to is the first long-form destination: the whole entry as a draft with a canonical link, created once (ADR 0059); Hashnode is deferred (paid API). Cross-posting has one model: rules Never / Ask me / Always, one status per destination per entry, an Outbox pill and modal on the entry, per-destination rows in Publish and one destination list in settings (ADR 0060, phase 1); the Outbox, bulk send, Catch up and the list page's status column and filters are phase 2: a durable paced queue in `core/api/outbox.go`, reviewed before anything is queued (ADR 0061). Writes to a site's publish branch (direct saves, settings, media, cross-post links) wait on the device and go out in one push with Push changes or a Publish, so CI builds once (ADR 0062). A site can also be a folder already on this computer: no clone or account, publishing commits to the user's branch through system git, signed if they choose, and cross-posting only when asked (ADR 0063). Next: the rest of **M6** (see `docs/plan.md`). Details and the rest of the milestones: `docs/plan.md` section 4. The live state is always in the newest `.handoff/` file.

## 8. Ending a session

Write a new handoff before you stop (see `.handoff/README.md`): what you did, what's verified (commands + results), what's broken or half-done, decisions made, and the next 1-3 concrete steps. If you made a lasting decision, also record it in `docs/` (ADR or plan), because `.handoff/` isn't committed.
