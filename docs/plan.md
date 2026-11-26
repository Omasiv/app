# Original desktop v0 repository plan

_Original planning snapshot, started 2026-11-13 and extended through 2026-11-21. The milestone table, API sketch, open questions and backlog record earlier plans; several are now implemented or superseded. For current product status, read [the foundation](foundation.md), [the ADR index](README.md#architecture-decisions), and `AGENTS.md` section 7._

**Codename: `pressroom` (temporary).** It appears only in the repo name, Go module path, config filename, branch prefix and app ID. Once the real name is picked, it's one find-and-replace plus renaming `pressroom.yml`. Nothing user-facing ships before then.

**Decided:** Go core, Wails v3 desktop (macOS + Linux first, Windows later), Expo mobile later, git as the sync layer with draft branches, multi-host (GitHub, GitLab, Bitbucket, generic git), own config plus `.pages.yml` / Decap, S3-compatible media option, audience = anyone with a Markdown site.

---

## 1. Repository layout (one monorepo)

```
pressroom/
├── core/                    # Go module: all logic, no UI, no OS-specific code
│   ├── api/                 # the one public API (JSON-friendly types + Service interface)
│   ├── site/                # open/add/remove sites, site registry, settings
│   ├── schema/              # pressroom.yml, .pages.yml, Decap config.yml → one Schema; inference
│   ├── content/             # entries: list, read, create, update, delete; slugs, filenames
│   ├── frontmatter/         # YAML/TOML parse + line-patch writer (byte-stable round trip)
│   ├── gitsync/             # go-git v6: partial+shallow clone, worktree-less read/write,
│   │                        #   draft branches, squash publish, fetch-before-push loop
│   ├── hosts/               # per-host: device flow / tokens, list repos, raw-file URLs
│   ├── media/               # storage adapters: repo, s3 (R2/S3/MinIO/B2); resize, naming
│   ├── lfs/                 # .gitattributes matching now; LFS batch client in v0.x
│   ├── secrets/             # interface only (implemented by the shell: keychain/keyring)
│   └── internal/testgit/    # in-process smart-HTTP git server (from the spike) for tests
├── desktop/                 # Wails v3 app
│   ├── main.go              # app setup, windows, menus, bindings to core/api
│   ├── platform/            # keychain (go-keyring), file watching, dialogs, OS integration
│   └── frontend/            # Vite app that imports ui/ packages
├── ui/                      # shared TypeScript (pnpm workspace), reused by Expo later
│   ├── editor/              # CodeMirror 6 Markdown editor, toolbar, preview
│   ├── forms/               # schema-driven entry forms (field components per type)
│   ├── app/                 # screens: site picker, collections, entry, drafts, settings
│   └── bridge/              # typed client for core/api (Wails bindings now, Expo module later)
├── spec/
│   ├── pressroom.schema.json  # JSON Schema for pressroom.yml (editor autocomplete)
│   └── fixtures/            # real-world sample sites: Hugo, Jekyll, Astro, 11ty, Zola
├── mobile/                  # empty placeholder until desktop v0 ships
├── tools/
│   └── gomobile-smoke/      # tiny gomobile bind target, built in CI to keep core mobile-safe
├── docs/                    # user docs + ADRs (docs/adr/0001-go-core-wails.md, ...)
└── .github/workflows/       # CI (see 5)
```

**Why a monorepo:** the core API, the UI bridge and the shells change together; one PR updates all three. The core is still its own Go module, so it can be open-sourced or reused (pdg/dg later) on its own.

**Frontend stack:** React + TypeScript + Vite. React because the mobile app is Expo; `ui/` should drop into Expo DOM components without a rewrite. CodeMirror 6 for the editor.

## 1a. Verified: Wails fits this layout (tested 2026-11-13)

Scaffolded with the Wails CLI (**v3.1.0**) inside the monorepo and built on Linux (GTK4 + WebKitGTK 6.0).

| Check | Result |
|---|---|
| `wails3 init -t react -d desktop` inside a monorepo subfolder | ok (note: it nests one level, `desktop/desktop/`; move it up) |
| `go.work` with `./core` and `./desktop`, core as a separate Go module | ok, no `replace` or `require` needed |
| Bind the core's `api.Service` (from the other module) directly: `application.NewService(api.New())` | ok, no wrapper struct needed |
| `wails3 generate bindings -ts` | ok: typed TS for `Service` methods, models and the `FieldType` enum, under `desktop/frontend/bindings/example.com/pressroom/core/api/`. `context.Context` params are hidden from JS automatically |
| Frontend imports shared `@pressroom/editor` / `@pressroom/bridge` from `ui/*` via a pnpm workspace | ok: `tsc` clean, `vite build` ok |
| `go build ./desktop` with the frontend embedded | ok (~17 MB unstripped, Linux) |
| `CGO_ENABLED=0 go build ./core/...` | ok (core stays mobile-safe) |
| Generated Taskfile | already has a `pnpm install` path; point it at the workspace root |

Not tested: actually opening the window (no display here) and macOS signing. Both are standard Wails, not layout-specific.

**Conventions this implies:**
- Wails project root is `desktop/` (its `Taskfile.yml`, `build/` with per-OS packaging config, `frontend/`). Run `wails3 dev` / `wails3 build` from there.
- Generated bindings are build output: gitignore `desktop/frontend/bindings/` and generate in CI, or commit them for review; pick one (recommend: commit, so API changes show up in PRs).
- `ui/bridge` defines a shell-agnostic `Bridge` interface; `desktop/frontend/src/bridge/wails.ts` implements it with the generated bindings; the Expo app will implement the same interface with its native module. Shared `ui/*` packages only ever import `@pressroom/bridge`, never Wails.
- Wails v3.1 also generated `build/ios` and `build/android` folders (its experimental mobile). Ignore or delete them; mobile is Expo.

## 2. Core rules (keep mobile cheap)

1. **One coarse API** (`core/api`), JSON-serialisable in and out. Wails binds it directly; the Expo module will expose the same calls.
2. **Worktree-less git everywhere.** Read files from the object DB, write commits by tree construction. Desktop also opens a folder the user already has (local sites, ADR 0063): core still reads and builds commits, and system git only moves the branch. The default path is the mobile path.
3. **No OS code in `core/`.** Secrets, file watching, notifications and dialogs are interfaces the shell implements.
4. **No cgo in `core/`.** Keeps gomobile builds simple; CI enforces it with `CGO_ENABLED=0 go build ./core/...` plus the gomobile smoke job.
5. **Long operations are async with progress events** (clone, sync, publish), cancellable.

## 3. Core API (first cut)

```go
type Service interface {
    // Sites
    ListSites() ([]SiteSummary, error)
    AddSite(ctx, repoURL, branch, accountID string) (SiteSummary, error) // built: accountID "" = no sign-in (ADR 0009)
    RemoteInfo(ctx, repoURL, accountID string) (RemoteInfo, error)       // built: branches before adding; checks the token
    RemoveSite(siteID string) error
    Sync(siteID string) (SyncResult, error)            // fetch main + drafts/*, push queued commits

    // Accounts (built, ADR 0009): a sign-in per host; the token lives only in the OS keychain
    ListAccounts() ([]Account, error)
    AddAccount(req AddAccountRequest) (Account, error) // host, kind, user name, label, token
    SetAccountToken(accountID, token string) error
    RemoveAccount(accountID string) error              // refused while a site uses it

    // Sign-in in the browser (built for github.com, ADR 0010): the app keeps the token fresh
    StartSignIn(ctx, req StartSignInRequest) (SignIn, error) // the code to show and the page to open
    WaitSignIn(ctx, signInID string) (Account, error)        // blocks until the user finishes
    CancelSignIn(signInID string) error

    // Schema
    GetSchema(siteID string) (Schema, error)           // built: config or inferred, at the last synced revision; no network (ADR 0008)
    ProposeSchema(siteID string) (Schema, error)       // built: inference only, ignores config files
    SaveSchema(siteID string, s Schema) error          // to come: writes pressroom.yml (commit)

    // Content
    ListEntries(siteID, collection string) (EntryList, error) // built: newest first, capped, with draft-only entries; no network (ADR 0011)
    GetEntry(siteID string, ref EntryRef) (Entry, error) // built: fields + body + source (main or draft) + base revision
    SaveDraft(ctx, siteID string, e EntryEdit) (SaveResult, error) // built: patch + commit to pressroom/drafts/<collection>/<slug>; ErrConflict
    ListDrafts(siteID string) ([]DraftSummary, error)  // built: newest first; no network
    Publish(siteID string, d DraftRef) (PublishResult, error) // squash onto main, delete branch
    DiscardDraft(siteID string, d DraftRef) error
    SaveDirect(siteID string, e EntryEdit) (CommitRef, error) // edit published entry on main
    DeleteEntry(siteID string, ref EntryRef) (CommitRef, error)

    // Media
    AddMedia(ctx, siteID string, m MediaUpload) (MediaRef, error)          // built: to a named target, the entry's draft or S3 (ADR 0014, 0015)
    GetMedia(ctx, siteID string, ref EntryRef, src string) (MediaData, error) // built: image bytes for previews
    MediaStatus(siteID string) ([]MediaTarget, error)                       // built: targets and their bindings
    UpdateAccount(id string, u AccountUpdate) (Account, error)              // built: git identity label, commit author (ADR 0015)
    ListStorage / AddStorage / UpdateStorage / RemoveStorage                // built: object storage identities, keys in the keychain
    BindStorage(siteID, media, storageID string) error                      // built: per device

    // Conflicts
    ListConflicts(siteID string) ([]Conflict, error)
    ResolveConflict(siteID string, c ConflictResolution) error // keep mine / keep theirs
}
```

Events (pushed to the UI): `sync.progress`, `sync.done`, `remote.changed`, `conflict.detected`, `auth.expired`.

## 4. Milestones (desktop v0)

Rough estimate is ~10-12 weekends for a usable v0 on macOS + Linux.

| # | Milestone | Done when | Est. |
|---|---|---|---|
| M0 | **Repo skeleton + CI** | Monorepo, Go workspace, pnpm workspace, Wails v3 hello window calling one core function; CI green on macOS + Linux; gomobile smoke job builds | 1 wknd |
| M1 | **gitsync** | Port the spike into `core/gitsync` with tests against `internal/testgit`: partial clone, read file, worktree-less commit, draft branch, squash publish, fetch-before-push retry, stale-push detection | 2 wknds |
| M2 | **schema + frontmatter** | Parse `pressroom.yml`, `.pages.yml`, Decap `config.yml`; inference; byte-stable YAML/TOML line patching; golden tests over `spec/fixtures` | 2 wknds |
| M3 | **hosts + auth** | **Done:** token entry for every host, tokens in keychain, private repos over HTTPS, `RemoteInfo` (ADR 0009). GitHub device-flow sign-in with token refresh (ADR 0010; real-host check is manual). Repository listing through the GitHub App's installations, with an "install the app" answer for repositories it cannot reach, and the add-site flow end to end (ADR 0010, "Repositories"); checked against real GitHub on 2026-11-16 (sign-in, listing, install link, refusal of a public repository without the app, clone and sync). **Parked until after the first launch:** browser sign-in for GitLab, Bitbucket and others (launch is GitHub-first; token entry keeps other hosts usable; plan draft in `docs/superpowers/plans/2026-11-16-gitlab-device-flow.md`, untracked) | 1-2 wknds |
| M4 | **UI: browse + edit** (done 2026-11-16, ADRs 0011, 0012) | Site picker, collections, entry list, schema-driven form, CodeMirror editor + preview, save draft, drafts list | 2-3 wknds |
| M5 | **publish + sync + media** | Done. M5a (ADR 0013): publish, discard, direct edits, background sync, conflict prompt. M5b (ADR 0014): images into the entry's draft (resize, EXIF strip), S3-compatible adapter, previews. M5c (ADR 0015): git and object storage identities, named media targets, Settings. M5d (ADR 0016): atproto identities, Standard.site publication and documents on publish, Bluesky posts | 2 wknds |
| M6 | **polish + ship** | Native menus/context menus, spellcheck, onboarding, signed + notarised macOS build, Linux AppImage/.deb, optional one-time license for a defined period of updates (ADR 0045), docs site | 1-2 wknds |

**Post-v0:** LFS upload, existing-checkout mode (system git), Windows build, deploy-preview links, then mobile (Expo + gomobile).

## 5. Testing and CI

- **Go unit + integration tests** run against `core/internal/testgit` (the spike's in-process smart-HTTP server using `git http-backend`), so every git scenario (two devices, stale push, publish over a moved main, partial clone) is a normal `go test`.
- **Golden-file round trips** for frontmatter: every fixture file must be byte-identical after open + save with no changes, and differ only on edited lines after an edit.
- **Host smoke tests** (nightly, opt-in secrets): clone/commit/push against throwaway repos on GitHub, GitLab, Bitbucket, Codeberg.
- **UI:** component tests (Vitest) plus Playwright against the Vite frontend with a mocked bridge.
- **CI (GitHub Actions):** matrix macOS + Ubuntu: `go test ./...`, `CGO_ENABLED=0` core build, `gomobile bind -target=android` smoke (Ubuntu with NDK), `pnpm test`, Wails build. Release workflow on tags: notarised macOS `.dmg`, Linux AppImage + `.deb`.

## 6. Dependencies (pinned)

| Purpose | Choice |
|---|---|
| Git | `github.com/go-git/go-git/v6` (beta, pinned; behind our `gitsync` interface) |
| YAML / TOML | `gopkg.in/yaml.v3` (nodes + line patching), `github.com/pelletier/go-toml/v2` |
| Images | `golang.org/x/image/draw` (resize), re-encode to drop EXIF |
| S3 | `github.com/minio/minio-go/v7` (lighter than aws-sdk-go-v2, works with R2/MinIO/B2) |
| Keychain (desktop) | `github.com/zalando/go-keyring` v0.2.8 (MIT; in `desktop/go.mod` only, no cgo) |
| Desktop shell | Wails v3.1.0 (pinned) |
| Frontend | React, TypeScript, Vite, CodeMirror 6, pnpm |

## 7. First week's tasks (M0 + start of M1)

1. Sid creates the GitHub repo (any name; e.g. `pressroom` until renamed) and tells this thread, so it can be attached.
2. Scaffold monorepo: `go.work` with `core` and `desktop`, `pnpm-workspace.yaml` with `ui/*` and `desktop/frontend`.
3. Wails v3 app with one bound call `core/api.Version()`, rendered by a React screen.
4. CI workflow (macOS + Ubuntu) and the gomobile smoke job.
5. Move the spike into `core/gitsync` + `core/internal/testgit`, turn the spike steps into tests.
6. ADRs: 0001 Go core + Wails, 0002 git as sync with draft branches, 0003 worktree-less git, 0004 config precedence.

## 8. Still open (non-blocking)

- **Name** (codename until then).
- **Licence:** open-source the core (MIT/Apache-2.0) and sell the app, or keep it all closed for now? Doesn't block M0; pick before the repo goes public.
- **Draft branch prefix:** `pressroom/drafts/` vs something neutral like `cms/drafts/` that survives a rename. Recommendation: make it configurable, default to the product name once chosen.
- **Edits to published entries:** straight to `main` by default (proposed), draft optional.

## 9. Deferred

- **ActivityPub / fediverse.** A site that people can follow is an ActivityPub actor. It needs an always-on inbox that accepts signed `Follow` requests and delivers signed posts to followers. A static site and an offline desktop app can't do that, so it needs a server somewhere. Options, from least to most work:
  1. Cross-post to the user's own Mastodon (or other fediverse) account through its API, like "Post to Bluesky…". No server needed. Recommended first step.
  2. Point users at a bridge (e.g. Bridgy Fed) for their site or Bluesky account. No code, but a third-party dependency.
  3. Generate a per-site serverless inbox on the user's host (Workers, Netlify Functions). Truly per-site, but tied to particular hosts and adds key handling, retries and moderation.
  4. A hosted actor service run by us. This is a backend, against the no-server principle.
  Status: option 1 is designed as ADR 0054 (posting and replies; reading follows as slice 2). Option 3 as a Cloudflare Worker is parked as its own future design; option 4 stays out.

  Deferred on 2026-11-17. Revisit after M6.

## 10. Feature backlog (brainstorm, 2026-11-17)

**Status of the "Yes, next" list (checked against the code, 2026-11-21):**
- **Done:** live preview with the site's own generator (ADR 0031, `core/api/preview.go`); link checking and the health view (ADR 0028, 0029); relations and data-file references (ADR 0030, `RelationOptions`, `DataRefOptions`); bulk actions in the entry list (tag, set field, move, delete; ADR 0027); validation rules (ADR 0033, `ValidateEntry`, `TestPattern`); taxonomy rename and merge (ADR 0035); the media library with alt text, focal point, attachments, LFS check and object storage (ADR 0034, 0046); the offline queue (`core/api/queue.go`: `ListQueue`, `RetryQueued`, `DiscardQueued`; ADR 0032); held publish-branch writes, pushed in one push with Push changes or a Publish so CI builds once (`ListHeld`, `PushHeld`, `DiscardHeld`, `ResolveHeld`; ADR 0062); global search (`SearchAll`; ADR 0037); outline panel, word count and reading time.
- **Done on 2026-11-21:** the deploy build marker (ADR 0050): a file every publish rewrites and the live site serves, so deploys show on any host; and focus writing (the Focus button already hid the fields and inspector; it now also lights the current paragraph, centres the cursor line, narrows the column, and has ⌘⇧F and Esc).
- **Partly done:** bulk actions do not include "publish many as one draft" (each entry stays its own draft, ADR 0027).
- Not verified in the running app: the offline queue's retry behaviour with real network loss, and bulk "set field" on very large lists.
- RSS reader, backed by git. First slice done (ADR 0022): saved items with a saved copy and highlights in a library repository, Hacker News links resolved, and link/quote references in the editor. Still to come: feeds, ADR for the rest. Makes the app a "personal social media" hub, with the user's sites as the outbox. Decided so far:
  - It belongs to the account, not a site. The user picks an existing repository for it, or the app creates one.
  - Replies, likes and bookmarks become posts on the user's site, and through the atproto setup (ADR 0016) also atproto records.
  - Following Standard.site publications and Bluesky accounts through atproto is in, next to RSS, Atom and JSON Feed.
  - Sync (2026-11-17): subscriptions (OPML) and saved items sync through git; read state stays on each device. Laid out so syncing read state later (a "read up to" date per feed plus exceptions, on a side branch) is an addition, not a rewrite. Revisit once the mobile app exists.
  - The UI splits in two: account-wide screens (reader, identities, accounts) and site screens (content, files, settings).

**Maybe:** shortcode/component snippets; review-before-publish via PRs, presence, roles and activity, only if cheap (single-author sites are the target).

**With the UI redesign:** writing aids (word count, outline, focus mode), command palette.

**Deferred:** scheduled publishing, entry templates, i18n, wider web publishing (WebSub, Mastodon, Webmention), newsletters, GitLab/Gitea sign-in (gitlab.com done, ADR 0051; Gitea, Forgejo and self-hosted GitLab are not), create a site from a template.

**Post-v1:** optional host connections (Netlify, Cloudflare Pages, Vercel and others), never required. A small `core/deploy` interface (`Status`, `Logs`, `Preview(branch)`, `Retry`) per host, tokens through `core/secrets`; without one the app falls back to GitHub statuses and the build marker. Previews of drafts first (each draft is already a branch), then build logs, retries and deploy history. Start with the host users use most.

## 11. Build list: reconcile the code with the design (2026-11-19)

Source: the "Pressroom app UI" design canvas compared with `main` after link checking (ADR 0029). Scope of this list is **services** (core, `core/api`, bridge, fake bridge) and **presentational components** (`ui/components`, per-feature pieces). Wiring them into screens (Home, Reader, the editor panel, the redesigned sidebar) is a later phase, after the components exist. Once the code matches the design as far as it can, the design is updated for what it lacks (entry operations, Site files, Settings screens, deploy failure, Validation, link-fix states).

Sizes: S about a day, M a weekend, L more than a weekend. "ADR" = decision record first.

### Decisions (2026-11-19)

- **Offline and syncing (reworked 2026-11-19):** saves commit locally and a background sync pushes them in batches, so git calls stay few; publishing is the one explicit, immediate remote action and, offline, becomes a request. A publish request re-runs the draft check (item 4) before it is pushed; if the check fails it stays blocked with the reason shown. See ADR 0032.
- **Live preview:** run the site's own generator locally; no CSS guessing. If the generator or a dependency is missing, the preview shows what is missing and a call to action (copy the install command, open the install page, check again). The app never installs anything silently.
- **Reader:** reading only for the first slice (feeds and items). Reply, like, bookmark and quote come later.
- **Relations:** store the target entry's repository path (what `relref`-style links use; unambiguous). A relation whose target no longer exists is reported by Health ("Broken relation"). Data-file references store the key inside the data file (an author id). Moves and renames do not rewrite relations; Health catches the break.

### Tier 1: shared foundations

| # | Item | Services | Components | Size |
|---|---|---|---|---|
| 1 | Commit message on publish (built, in the publish review) | `PublishOptions.Message`; default message built from the changed entries | `MessageField` | S |
| 2 | Local-first saves and sync (ADR 0032, built) | Saves commit locally (local draft refs, unsynced saves squashed); `Sync` = one fetch + one push for all drafts that are ahead; `Publish` stays the one immediate remote action and becomes a request when offline; `ErrOffline`; `ResolveDraft`; derived `ListQueue`, `QueueCount`, `RetryQueued`, `DiscardQueued`. Retry of a publish runs item 4 first | `QueueList`, `QueueRow`, `QueueCount` | L |
| 3 | Validation rules (ADR 0033, built) | `min`/`max`, `pattern`, `unique` on schema fields, written to `pressroom.yml`; `ValidateEntry`; a Validation check in `CheckHealth` | `FieldError`, `ValidationList`, rule row for Settings | M |
| 4 | Draft check for Publish review (built, in the publish review) | `CheckDraft(draft)`: links, description length, validation, relations, scoped to the changed entries (reuses the link scan and Health) | `FixFirstList` | M |
| 5 | Image fix (built) | Generalise `FixLink` to images (`FixImage`); needs item 14 for the picker | `PickFromMedia` | S |
| 6 | Open at line | None (link rows carry `line`); editor API to scroll to a line | `MarkdownEditor.revealLine` | S |

### Tier 2: editor side panel

| # | Item | Services | Components | Size |
|---|---|---|---|---|
| 7 | Outline | `EntryHeadings` plus line and level | `OutlinePanel` | S |
| 8 | Links and backlinks (built, ADR 0030) | `EntryLinks(ref)`: outgoing and incoming, from the link index | `LinksPanel` | M |
| 9 | Relations and data-file references (built, ADR 0030) | Schema field types `relation` and `ref`; `RelationOptions`, `DataRefOptions`; written through the existing frontmatter patching; a "Broken relation" Health check | `RelationField`, `DataRefField`, chips | L |
| 10 | Status line | Word count and reading time (shared pure function) | `StatusLine` | S |
| 11 | Live preview (ADR 0031, built) | `PreviewServer` interface in core (detect generator and command, report missing dependencies, start, stop, URL); the desktop runs the process. States: ready, starting, missing dependencies, failed | `PreviewFrame`, `PreviewMissing` (what is missing, CTA) | L |

### Tier 3: site-level

| # | Item | Services | Components | Size |
|---|---|---|---|---|
| 12 | Site overview (services and components built, ADR 0036) | `SiteOverview`: drafts, conflicts, cached health count, last deploy, clone progress | `StatTile`, `OverviewCard` | M |
| 13 | Taxonomies (services and components built, ADR 0035) | `ListTerms(collection, field)` with counts; `RenameTerm`, `MergeTerms` as one draft touching many entries | `TermTable`, `MergeDialog` | M |
| 14 | Media library and downloadable attachments (built, ADRs 0034 and 0046) | `ListMedia` (usage, unused, size, LFS), alt text, focal point, video and file kinds across repo, LFS and S3 | `MediaGrid`, `MediaDetail`, `AltTextEditor`, `FocalPointPicker` | L |
| 15 | Content list: cards | None | `EntryCard`, `ViewToggle` | S |

### Tier 4: account-level

| # | Item | Services | Components | Size |
|---|---|---|---|---|
| 16 | Cross-site activity and counts (built, ADR 0037) | Device-local event log; `ListActivity`, `ListSitesWithStats`; clone-progress events for `AddSite` | `ActivityRow`, `SiteCard`, `CloneProgress` | M |
| 17 | Global search (built, ADR 0037) | `SearchAll(query, scope)` over entries, tags, sites; device-local index | Palette groups (`#` tags, `@` sites, all sites) | M |
| 18 | Reader, reading slice (built, ADR 0042) | `core/reader`: OPML subscriptions in the Reader's own repository (device-only first, attach or unlink later, ADR 0041); fetcher for RSS, Atom, JSON Feed and atproto sources; item store; read state on the device. Background refresh, the J/K/M/S shortcuts and bulk read/unread/save are built; Like and Comment on atproto posts are built (ADR 0044); bookmark and quote are dropped (Save to Library and the editor's link/quote inserts already cover them) | Sidebar feed tree, list, article, Manage | L |
| 19 | Library quick-save (built) | `SaveItem`; clipboard link; starts the library on the device if none | `QuickSave` popover on ⌘⇧L and in the palette | S |
| 19b | Reader Explore (built, ADR 0043) | `core/explore`: curated OPML lists (Kagi Small Web, 41 topic lists) fetched at runtime and cached 24 h; `GetExploreSource`, `FollowFeeds`. The Standard.site directory (`ExploreDirectory`) is built in core and the API, with no UI yet | `ExploreScreen` (list cards, search, category chips, selection bar), Explore row in the Reader sidebar | M |
| 20 | Settings pages | Appearance (store exists); Keyboard (registered commands plus persisted overrides); Sync and offline (interval, queue policy); Library and Reader repositories (built: Sync, Unlink, Remove) | `ShortcutRow`, `ShortcutRecorder`, `SettingRow` | M |

### Tier 5: shell and onboarding components

| # | Item | Components | Size |
|---|---|---|---|
| 21 | Spaces row and site tiles | `SpacesRow`, `SiteTile` (draft count, conflict dot, clone ring), `StatusCapsule` | M |
| 22 | Onboarding redesign | `StepList` card; steps recomposed from existing pieces | M |
| 23 | Phone layouts | Deferred until mobile starts | n/a |

### Order

1. Cheap and unblocking: 1, 6, 7, 10, 15.
2. The three gaps: 2 (offline queue), 3 (validation), 4 (draft check). 4 comes before 2 because the queue runs it.
3. Editor panel: 8, 9, then 11 (live preview, the riskiest).
4. Site level: 14 (unlocks 5), then 13, then 12.
5. Account level: 16, 17, 20, then 18 (Reader). 19 and 21 go in alongside.

### Later (after the components exist)

Wire everything into screens (Home A1, Reader A3, the editor's side panel, Accounts A7, the spaces row, redesigned onboarding); then update the design for what it lacks; then the from-scratch UI sprint (memory: ui-sprint-later). Reader reactions (reply, like, bookmark, quote) get their own slice after reading works.
