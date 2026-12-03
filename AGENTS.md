# AGENTS.md

Instructions for any coding agent (Claude Code, Codex, Copilot, Gemini, etc.) working in this repo. Humans: this is a good orientation too.

## 1. Before you start: read the handoff

1. Read `.handoff/README.md` (the protocol) and the **newest** file in `.handoff/` (highest number). It says where the last session stopped, what's in flight and what to do next.
2. If the handoff and the code disagree, trust the code, and say so in your own handoff.
3. `.handoff/` is gitignored on purpose. Never commit it, never move its contents into tracked files unless asked.

## 2. What this project is

`omasiv` (Finnish *oma* + *sivu*, "my page") is a git-backed Markdown CMS for static sites: a Wails desktop app now, an Expo mobile app later, both on one Go core. No backend server; the app talks git directly to GitHub, GitLab, Bitbucket or any git host.

For documentation orientation, start at `docs/README.md`. Read `docs/foundation.md` for the current product snapshot, `docs/plan.md` for the original repository plan, `docs/adr/` for durable decisions, and `docs/design/technical-feasibility.md` plus `docs/spikes/*.go.txt` for research and spike results.

## 3. Layout

| Path | Rule |
|---|---|
| `core/` | All logic. Go module `github.com/omasiv/app/core`. **No cgo, no OS-specific code, no UI.** |
| `core/api/` | The only public surface. JSON-serialisable types. Shells bind this; nothing else from core is imported by shells except interfaces they implement (e.g. `core/secrets`) |
| `desktop/` | Wails v3 shell. Thin: registers `api.Service`, implements OS pieces (keychain, dialogs, file watching, menus) |
| `desktop/frontend/` | Vite + React app. Adapts generated bindings to `@omasiv/bridge` in `src/bridge/` |
| `desktop/frontend/bindings/` | **Generated** by `pnpm bindings`. Committed. Never hand-edit |
| `ui/theme` | Design tokens (plain data) and the Tamagui config at `@omasiv/theme`; `ThemeProvider`/`useThemeMode` at `@omasiv/theme/web` (ADR 0023). Only `src/web/` may touch the DOM |
| `ui/components` | Design-language components on Tamagui: buttons (`Button`, `IconButton`, `RowButton`, `Chip`), form controls (`Segmented`, `Field`, …), `Section`/`Card`/`Notice`/`Badge`, `Tabs`, `Menu`, `Dialog` (and full-screen), `Sheet`, `Popover`, `ActionBar`, `Fab`, `Kbd`, nav, toasts. Screens build from these: a missing piece is added here (with a test and an entry at `/gallery.html` under `pnpm dev`), never hand-rolled in a screen, and screen CSS never restyles a library piece from outside. The page is flat: one background, regions separated by `Divider` or a 1px `--hair` line, never boxed; only floating layers (pills, overlays, toasts) have elevation; controls keep their shape |
| `ui/commands` | Command registry: `useCommands` for a screen's actions and shortcuts, one tinykeys listener in `src/web/` (ADR 0024). Don't add `keydown` listeners elsewhere |
| `ui/palette` | Command palette (`$mod+k`): `usePaletteSource` adds a result group while mounted; actions come from `ui/commands` (ADR 0025) |
| `ui/app` routing | `react-router` memory router; every screen has an address in `src/shell/routes.ts`; navigate with `go`/`dispatch` from `useNav` (ADR 0038) |
| `ui/*` | Shared React/TS packages. **Never import Wails or `@wailsio/runtime` here**; talk to the core only through `@omasiv/bridge`. Code in `src/`, grouped by feature (one folder per feature, each with an `index.ts`); tests only in `test/`, mirroring `src/` (cross-screen tests in `ui/app/test/flows/`, the fake bridge in `ui/app/test/support/`) |
| `ui/app/src/styles/` | `app.css` is only an index of `@import`s in cascade order; put new rules in the file for their feature (or a new one, added to the index), never in `app.css` |
| `spec/` | `omasiv.schema.json` and test fixture sites |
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
| `core/gitsync/gitsync_checkout.go` | Local sites: `OpenCheckout` on a user's folder, refs under `refs/omasiv/<siteID>/`, the publish branch moved through an `Advancer` (ADR 0063) |
| `desktop/platform/localgit.go` | `api.LocalGit` on system git: probe a folder, move a branch with `reset --keep` or `update-ref`, sign with `commit-tree -S` |
| `ui/app/src/local/` | Open a folder, local-site settings, dock line and words |
| `core/maps/` | Mind map model, discovery and merge: pure, no UI, cgo or OS code (ADR 0068) |
| `core/api/maps*.go` | Map storage in the Library repo (`maps/<id>/`), refresh and the edit API (ADR 0068) |
| `ui/app/src/maps/` | Maps list, canvas, inspector, editing, scope dialog and commands (ADR 0068) |
| `ui/app/src/onboarding/scenes/` | Add-site onboarding: inline SVG scenes, beats data, `StepMap`, animated with `motion` (ADR 0071) |
| `core/housekeeping/` | Reader cleanup checks (failing, moved, duplicate, stale), plans, the plan inbox and the read-only feed snapshot: pure, no UI, cgo or OS code (ADR 0070) |
| `core/gitsync/gitsync_readonly.go` | `ReadFileAtMain`: a read that writes nothing and runs no recovery, for a second process beside the app (ADR 0070) |
| `tools/omasiv-mcp/` | Separate module: the `omasiv-mcp` stdio MCP server. Read-only except the plan inbox; never opens `api.Service` or `gitsync.Open` (ADR 0070, `docs/omasiv-mcp.md`) |
| `tools/gomobile-smoke/` | Must keep building; proves core is mobile-safe |
| `brand/` | The brand pack: mark, wordmark, lockups and app icons for every platform (SVG and PNG), with its own README and palette. Source of the committed icons in `desktop/build/` and `desktop/frontend/public/`; the mobile icons wait here until `mobile/` exists |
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
OMASIV_REAL_GITHUB=1 OMASIV_GITHUB_CLIENT_ID=... OMASIV_GITHUB_REPO=https://github.com/<you>/<repo>.git \
  go test ./core/api/ -run RealGitHub -v -timeout 20m
# opt-in, needs a browser: a real atproto sign-in (ADR 0016)
OMASIV_REAL_ATPROTO=1 OMASIV_ATPROTO_HANDLE=<you>.bsky.social go test ./core/api/ -run RealAtproto -v -timeout 15m
# opt-in, needs a browser: a real fediverse sign-in (ADR 0054); add OMASIV_FEDIVERSE_WRITE=1 to send one unlisted post (delete it by hand)
OMASIV_REAL_FEDIVERSE=1 OMASIV_FEDIVERSE_INSTANCE=mastodon.social go test ./core/api/ -run RealFediverse -v -timeout 15m
# opt-in, needs Node: build examples/astro and examples/eleventy with the app's feed (npm install in each first)
OMASIV_EXAMPLES=1 go test ./core/feed -run Examples -v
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
8. **API changes:** edit `core/api`, run `pnpm bindings`, update `ui/bridge` and the scope module in `desktop/frontend/src/bridge/wails/` that owns the method (the scopes are listed in its `index.ts`) in the same change.
9. **Dependencies:** pin versions. Licence must be compatible with AGPL-3.0-or-later (MIT, BSD, Apache-2.0, MPL-2.0, LGPL, GPL-3.0 are fine; no proprietary, SSPL or "non-commercial" licences). Ask before adding anything large.
10. **Name:** the product is `omasiv` (renamed from the codename `pressroom` on 2026-11-29: module path `github.com/omasiv/app`, `@omasiv/*` packages, `OMASIV_*` env vars, `omasiv.schema.json`, app IDs `com.omasiv.app` and `com.omasiv.app.debug`). Don't scatter the name in prose or user-facing strings beyond what's needed; keep identifiers consistent.

## 6. Conventions

- Go: standard `gofmt`, `go vet` clean, errors wrapped with `%w`, table-driven tests, no global state in core (pass dependencies in).
- TypeScript: strict mode, function components, no default exports in `ui/*` packages.
- Commits: small and focused, imperative subject ("Add squash publish to gitsync"). Reference the milestone (M0-M7) in the body.
- Branches: `m<N>/<short-topic>` for milestone work.
- Docs: a decision that changes architecture gets an ADR in `docs/adr/` (next number, same format).

## 7. Current focus

M0–M6 are complete. M6 includes the Library and Reader (ADRs 0041–0044), image editing and local checkout (ADRs 0039, 0048–0049, 0063, 0065), deploy integrations (ADRs 0050–0053), cross-posting and its Outbox (ADRs 0054–0062), podcast playback (ADR 0064), and pattern-driven entry filenames (ADR 0066). The current product snapshot is in `docs/foundation.md`; durable decisions are in `docs/adr/`. M7 starts with mind maps: phases 1–4 (model, read-only viewer, editing with scope, SVG and Mermaid export) are implemented (ADR 0068); phase 5 (Planned node to draft) is open. The Reader cleanup MCP tools (`omasiv-mcp`, ADR 0070) are implemented on `m7/reader-cleanup-mcp`. M7's agreed feature scope is recorded in `docs/m7.md`. The newest `.handoff/` file records the current session state.

## 8. Ending a session

Write a new handoff before you stop (see `.handoff/README.md`): what you did, what's verified (commands + results), what's broken or half-done, decisions made, and the next 1-3 concrete steps. If you made a lasting decision, also record it in `docs/` (ADR or plan), because `.handoff/` isn't committed.

## 9. Model Usage breakdown

### For Codex

1. Do not use `Astra` unless asked for by the user.
2. Code reviews and Planning runs by default on GPT-6.1-Sol or GPT-6.1-Terra
3. Code implementation should be delegated to GPT-6-Luna supplied with narrowly scoped tasks & clear acceptance criteria

### For Claude

1. Do not use Fable unless asked for by the user.
2. Code reviews and Planning runs by default on Opus-5.5 or Sonnet-5.5
3. Code implementation should be delegated to Haiku supplied with narrowly scoped tasks & clear acceptance criteria.
