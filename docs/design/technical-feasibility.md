# Technical feasibility research (historical snapshot)

_Research and spike findings from 2026-11-11 to 2026-11-13. Tool versions and implementation status may have changed; use the code and accepted ADRs for current behavior._

_2026-11-11. Companion to [static-site-cms-apps-feasibility.md](product-and-market.md) (market + product). This doc assumes Sid's decisions: desktop (Go + Wails) and mobile (Expo) ship together, git itself is the sync layer with drafts on branches, multiple git hosts, own config format plus `.pages.yml`/Decap. Brand name TBD, so `<brand>` below; the spike used `drafts/` as the branch prefix._

Spike code: [docs/spikes/](../spikes/) (go-git sync spike, frontmatter spike, a tiny smart-HTTP git server used as the "remote").

---

## 1. Verdict

**Technically feasible, with one real unknown: the gomobile bridge into Expo.** The core idea (git as the sync layer, drafts on branches, squash-publish) works in pure Go today; I ran it end to end. Everything else is known territory with clear workarounds.

| Area | Status | Confidence |
|---|---|---|
| Git sync with go-git (shallow clone, draft branches, publish, push) | **Proven in spike** | High |
| Frontmatter round-trip without mangling files | **Proven, with a caveat** (use line patching, not re-serialising) | High |
| Desktop shell: Wails | v3.0.0 released ~late Oct 2026; v2 is the conservative choice | High |
| Mobile: Go core inside Expo via gomobile | Not tested (no Android NDK/Xcode here). Known pattern (Tailscale, Berty use gomobile), but unproven *with Expo modules* | **Medium: spike first** |
| Auth: GitHub, GitLab | Device flow, no client secret, no backend | High |
| Auth: Bitbucket | API tokens (app passwords disabled June 2026); OAuth likely needs a secret | Medium |
| Generic git (Gitea, Forgejo, Codeberg, self-hosted) | HTTPS + personal access token | High |
| Large / image-heavy repos on phones | go-git **v6 beta** does partial clone (spike-tested); LFS needs our own small client; S3-compatible media storage from v0 | Medium-high |

## 2. What the spike proved

Setup: a bare repo served over **smart HTTP** (`git http-backend` behind Go's CGI handler, the same protocol GitHub/GitLab/Bitbucket speak), seeded with a Hugo-like site (3 posts with YAML frontmatter, a 300 KB image). Two independent go-git (v5.19.3) clients, "desktop" and "phone".

| Step | Result |
|---|---|
| Both devices shallow-clone `main` (depth 1, single branch) | ok, 450 KB `.git` |
| Desktop creates `drafts/posts/hello`, commits a new post, pushes the branch | ok |
| Phone fetches `main` + `refs/heads/drafts/*` (depth 1), sees the draft, checks it out, edits it, adds an image, pushes | ok |
| Desktop meanwhile edits a *published* post directly on `main` and pushes | ok |
| Phone tries to push a stale `main` without fetching | **rejected** (good), but the error is `object not found`, not a clean "non-fast-forward" (see 3a) |
| Phone publishes: fetch, build one commit on top of latest `origin/main` containing only the files the draft touched, push it **and** delete the draft branch in a single push | ok |
| Remote after publish | `main` = seed → "Edit: Post 1" (desktop) → "Publish: Hello" (draft text from both devices + image). Desktop's edit preserved, draft branch gone, `git fsck` clean |

So: **two devices can co-edit one draft through git alone, publish doesn't clobber other changes, and the whole thing runs over the same HTTPS protocol every host supports.**

### 2a. How "publish" works without a merge engine

go-git **can't do real merges or rebases** (only fast-forward). The design avoids needing them:

1. Collect the paths the draft touched by diffing each draft commit against its parent (draft commits are always present locally, even in a shallow clone).
2. Check out the latest `origin/main`, overwrite/insert/delete just those paths with the draft's versions, commit with parent = `origin/main`.
3. Push `<commit>:refs/heads/main` and `:refs/heads/<draft>` in one push. If `main` moved in between, the push is rejected; re-fetch and repeat (cheap, it's a tree rebuild).

This is a **squash publish by tree construction**. A conflict only exists if the same file was changed on `main` and in the draft, which the app detects before publishing (compare the blob on `main` with the draft's base blob) and asks "keep draft / keep main / view both".

## 3. Findings and design consequences

### 3a. Git layer (go-git)

- **Always fetch before push** and compare `origin/<branch>` with local, instead of relying on push errors. In shallow clones go-git reports a stale push as `object not found` rather than non-fast-forward, which isn't a message you can show users.
- **Never need merge/rebase.** Drafts: single-writer in practice, and if two devices both commit to the same draft offline, resolve per file the same way as publish (the later device rebuilds its commit on top of the remote draft tip).
- **Edits to published entries** commit to `main` with the same fetch → rebuild-on-tip → push loop.
- **Fetch scope:** `main` + `refs/heads/<brand>/drafts/*` only, depth 1. Repack occasionally; the phone clone grew from 450 KB to 1.1 MB in a few operations (loose objects).
- **No partial clone, no LFS in go-git.** A shallow clone still downloads every current file, images included. Mitigations: (1) warn above ~200 MB working tree; (2) on desktop, offer "use my existing checkout" and shell out to system `git` there (supports `--filter=blob:none`, LFS); (3) later, a "media elsewhere" option (R2/S3) for heavy sites. A sparse checkout (only `content/` + config) is possible in go-git and is worth testing for the mobile clone.
- **Credentials:** go-git takes HTTP basic auth per remote; tokens come from the OS keychain at call time, never written to `.git/config`.

### 3b. Frontmatter round-trip

Tested editing `title` in this frontmatter:

```yaml
title: "Post 1"   # keep me
date: 2026-01-01
tags: [a, b]
# a comment line
custom_key: untouched
nested:
  author: sid
  draft: false
```

| Library | Result |
|---|---|
| `gopkg.in/yaml.v3` Node API (parse → change node → re-encode) | Everything preserved (order, quotes, flow list, comments, unknown keys) **except** the spacing before the inline comment (`"   # keep me"` became `" # keep me"`) |
| `goccy/go-yaml` AST replace | Lost the inline comment on the replaced key and the quotes |

**Approach:** parse with yaml.v3 nodes (they carry line/column), and write back by **patching only the changed lines** of the original text; re-serialise only for new keys (appended at the end of the block). That gives byte-identical files apart from the actual edit, which is the bar for a tool people let touch their repo. TOML (`+++`, Hugo) gets the same line-patching treatment with `pelletier/go-toml/v2` for parsing. JSON frontmatter is rare; support read-only at first.

Markdown body: never re-render. The editor works on raw text (CodeMirror 6), so the body round-trips trivially.

### 3c. Config parsing

All three formats are YAML: `<brand>.yml`, `.pages.yml`, Decap/Sveltia `config.yml` (often at `static/admin/config.yml` or `public/admin/config.yml`). One Go package maps each into one internal schema. The unknowns are coverage, not feasibility: start with the common field types, show raw YAML for anything unrecognised. Publish a JSON Schema for `<brand>.yml`.

### 3d. Desktop: Wails

- **Wails v3.0.0 was released about two weeks ago** (late Oct 2026); nightlies are already at v3.2. It uses WebView2 on Windows, WebKit on macOS, GTK4 + WebKitGTK 6.0 on Linux. Go 1.26 per the release notes.
- **Recommendation:** build on **v3** (multi-window, better bindings, it's where the project is going), but pin a version and expect a few rough edges for the first months. v2 is the fallback if something blocks.
- Desktop-specific: system `git` available as an optional backend for existing checkouts; file watching for edits made in other editors; drag-and-drop images.

### 3d-bis. Truly native desktop options (reviewed 2026-11-13)

> **Decision 2026-11-13:** after reviewing these and Rust (3d-ter), Sid settled on **Go + Wails** for desktop. Kept for the record.

Frameworks that compile natively but draw their own widgets (Flutter, Compose Multiplatform, Avalonia, Slint, Fyne, Gio, egui, Iced, GPUI) don't get the macOS text system (spellcheck, autocorrect, dictation, Writing Tools), which was the main loss with Wails, so they don't fix it. Real native-widget options considered: React Native macOS/Windows (no Linux), per-platform shells around the Go core (SwiftUI, GTK4 via gotk4, WinUI), Qt Widgets via miqt (Qt feel on Mac), wxWidgets (no maintained Go bindings). All cost two or more UIs or lose Linux.

**Polish budget for Wails instead:** native spellcheck in WebKit, macOS system font and spacing, native menus and context menus everywhere, vibrancy, Quick Look/Share where cheap. A native SwiftUI shell over the same Go core stays possible later.

### 3d-ter. Rust as an alternative (checked 2026-11-13)

- **UI:** egui, Iced, Slint, GPUI draw their own widgets (no system text services). Native per platform only: gtk4-rs (Linux), objc2/Cacao (Mac).
- **Git, per gitoxide's own crate-status.md (main, gix 0.90.0):** clone/fetch incl. shallow **yes**; **push no** (send-pack/receive-pack client unimplemented); **partial clone/promisor no**; **LFS** crate exists but unimplemented. Pure-Rust git can't do our sync today.
- **git2-rs 0.21 (libgit2 1.9.7):** push yes, shallow yes, partial clone no, LFS no.
- **Verdict:** Go (go-git v6) is the only option that has done shallow + partial clone + commit + push in our spike. Rust's real advantage is the mobile bridge (UniFFI + uniffi-bindgen-react-native); it stays plan B only if gomobile fails, and would need git2-rs (no partial clone).

### 3e. Mobile: Expo + Go core via gomobile

- **Pattern:** `gomobile bind` produces `Core.xcframework` (iOS) and `core.aar` (Android). A local Expo module (Expo Modules API) wraps them in thin Swift/Kotlin and exposes async functions to JS. Requires Expo **dev builds** (not Expo Go), which is normal for any native module.
- **Bridge design:** keep the Go API coarse and JSON-in/JSON-out (`OpenSite`, `ListEntries`, `ReadEntry`, `SaveDraft`, `Publish`, `Sync`), because gomobile only exports basic types. Long operations run on a Go goroutine with progress events sent back via a callback interface.
- **Size:** the spike binary (go-git + core, stripped) is **~9 MB** on linux/amd64; expect similar per architecture on mobile. App Store/Play deliver per-architecture, so users download one slice.
- **Risks to test in the first spike:** gomobile + Go 1.26 toolchain health, go-git memory use on a 100 MB repo on a mid-range Android, TLS/proxy behaviour in Go's HTTP stack on iOS (Go uses its own cert pool handling; generally fine via system roots).
- **Background sync:** iOS gives only short background windows (BGTaskScheduler), so "push when back online" really means "push on next app open or a short background refresh". Show a clear "3 changes waiting to sync" badge.
- **Images:** HEIC from iPhone cameras can't be decoded in pure Go. Convert on the native side (`expo-image-manipulator`) to JPEG/WebP and resize there; re-encoding also drops EXIF/GPS. Go handles naming, paths and committing.
- **Fallback if gomobile disappoints:** isomorphic-git in JS on mobile. It works in React Native with an fs adapter but is slower and means two git implementations and two frontmatter implementations to keep in sync. Decide after the spike.
- **Alternative worth knowing:** Wails v3 has **experimental iOS and Android** support. Not stable enough to bet the mobile app on today, but since the UI is web-based anyway, it could later collapse the pair into a single Go codebase. Sid's Expo choice stays the plan.

### 3f. Shared UI

The editor and forms are web code (TypeScript, CodeMirror 6) used by the Wails frontend directly and by Expo through DOM components / a webview. Native RN screens only for navigation, camera, share sheet, widgets. Keep the UI ↔ core contract identical on both: the same JSON API, so the Wails bindings and the Expo module are two adapters over one interface.

### 3g. Auth per host (no backend anywhere)

| Host | Sign-in | Git over HTTPS |
|---|---|---|
| GitHub | **GitHub App device flow** (user-to-server token, no client secret; refresh tokens). Repo access chosen at app install | username `x-access-token`, password = token |
| GitLab.com / self-managed | **Device authorization grant** (GitLab 17.2+, GA in 17.9) or PKCE; public client, no secret | username `oauth2`, password = token; needs `write_repository` scope |
| Bitbucket Cloud | **API token with scopes** (app passwords were disabled June 2026). Bitbucket OAuth appears to need a client secret, which a shipped app can't keep safe (not verified this session) | token as password; username format to confirm |
| Gitea / Forgejo / Codeberg / anything | **Personal access token** + repo URL | token as password |

Self-hosted GitLab/Gitea need either a per-instance OAuth app the user registers, or just a token. Token entry is the universal fallback and should be a first-class flow, not hidden. "List my repos" needs a small per-host REST call; everything else is plain git.

### 3h. Security and privacy

- Tokens only in Keychain / Android Keystore / OS keyring (Go: `zalando/go-keyring` on desktop).
- No telemetry server needed; no content ever leaves device → git host. This is also a selling point.
- Fine-grained scopes: GitHub App installation limits repos; GitLab `write_repository`; Bitbucket scoped tokens.

## 3i. Large sites: partial clone, LFS and external media (added 2026-11-11)

### Partial clone: go-git v6 can do it (spike-tested)

go-git **v5** has no partial clone. **go-git v6 (v6.0.0-beta.1)** adds `Filter` to `CloneOptions`/`FetchOptions` (`blob:none`, `blob:limit=<n>`, `tree:<depth>`) and promisor-remote plumbing. Tested against the same smart-HTTP server (with `uploadpack.allowFilter`):

| Step | Result |
|---|---|
| Clone depth 1, `blob:limit=100k`, no checkout | ok: `.git` 68 KB vs 450 KB for the normal shallow clone; the 300 KB image blob was **not downloaded** |
| Read a post straight from the object DB | ok |
| Normal checkout of that clone | **fails** (`file not found`): go-git doesn't lazily fetch missing blobs |
| Edit a post by building the tree/commit directly (no worktree), push | ok; remote history and `git fsck` clean |

**Consequence:** run the mobile app **worktree-less**. Read text files from the object DB, write commits by tree construction (the same technique as the publish step), and never check out. Large blobs are never needed to commit, because tree entries reference blobs by hash. To *show* an existing image, load it from the host (raw-file URL or API with the user's token) or fetch that one blob by hash. GitHub, GitLab and Bitbucket all support partial-clone filters; self-hosted Gitea/Forgejo need it enabled (fall back to a plain shallow clone if the server refuses the filter).

Risk: v6 is beta. Pin it, wrap git behind our own interface, and keep the v5 path for shallow-only clones as the fallback. Desktop "existing checkout" mode keeps using system `git`.

Other libraries considered:
- **libgit2 / git2go:** shallow clone only since libgit2 1.7, no partial clone, no LFS; git2go lags libgit2 and needs cgo on mobile. Worse than go-git v6.
- **isomorphic-git (JS):** no partial clone either; LFS only via a separate plugin.
- **System git:** has everything, but can't be shipped or spawned on iOS. Desktop only.

### LFS

No Go git library speaks LFS, but LFS is just pointer files in git plus an HTTPS **batch API** (`POST <repo>/info/lfs/objects/batch`, then upload/download to the returned URLs). That's a few hundred lines to implement in the core (or reuse packages from git-lfs itself, which is Go and MIT). With a partial clone, LFS mostly matters for **sites that already use it**: the app must write pointer files and upload objects for paths matching `.gitattributes`, or it will commit raw images into an LFS-tracked path. So: **read and respect `.gitattributes` from v0; LFS upload in v0.x**. Host LFS quotas are small on free plans, so it's not the answer for new sites.

### External media hosting: yes, from v0, but only S3-compatible

Recommendation: a pluggable **media storage adapter** in the core from day one, with two backends in v0:

1. **In repo** (default): the image goes in the configured media folder (or LFS if `.gitattributes` says so).
2. **S3-compatible**: one adapter covers **Cloudflare R2, AWS S3, MinIO, Backblaze B2, Wasabi, DigitalOcean Spaces, Tigris**. Config: endpoint, bucket, region, public base URL (R2 custom domain / CDN), key prefix pattern. Access keys are entered per device and stored in the keychain, never committed. Upload with SigV4 from Go (`aws-sdk-go-v2` or the lighter `minio-go`). The Markdown gets the public URL.

**Not imgur / imgbb.** Imgur's terms are aimed at sharing on Imgur, it removed old and anonymous uploads in 2023, and images can disappear; imgbb is a free host with no durability promise. Both put someone else's policies between a person and their site's images, which goes against a git-backed, you-own-it tool. If people ask, add them later behind the same adapter. Cloudinary / Bunny Storage / Uploadcare are better "later" candidates (stable APIs, transformations).

Config sketch:

```yaml
media:
  storage: s3            # repo | s3 (later: lfs, bunny, cloudinary)
  input: static/images   # used when storage: repo
  output: /images
  s3:
    endpoint: https://<account>.r2.cloudflarestorage.com
    bucket: my-site-media
    region: auto
    public_url: https://media.example.com
    prefix: "{year}/{month}/{slug}-{name}"
  max_width: 1600
```

Per-device credentials mean a new device asks once for keys (or reads them from the desktop via a QR code later). Works fully offline-first: uploads queue like commits, and the Markdown keeps a local placeholder until the upload succeeds.

## 4. Architecture sketch

```
  Shared TS UI (CodeMirror 6, forms, preview)
        │                         │
  Wails v3 frontend         Expo (DOM components + RN screens)
        │ Wails bindings          │ Expo module (Swift/Kotlin)
        └──────────┬──────────────┘
             Go core (one JSON API)
   ┌───────────┬────────────┬─────────────┬──────────────┐
   │ sync      │ schema     │ frontmatter │ hosts/auth   │
   │ go-git:   │ <brand>.yml│ yaml.v3 +   │ device flow, │
   │ clone,    │ .pages.yml │ line patch, │ tokens,      │
   │ drafts,   │ Decap      │ TOML        │ list repos   │
   │ publish   │ → schema   │             │              │
   └───────────┴────────────┴─────────────┴──────────────┘
        Desktop only: optional system-git backend for existing checkouts
```

## 5. Spike plan before committing (about 2 weekends)

1. **gomobile → Expo module, both platforms.** Bind the spike's Go code, call `Clone` + `SaveDraft` + `Publish` from an Expo dev build on a real iPhone and Android phone against a real GitHub repo. Measure app size, clone time and memory on a ~100 MB site. _This is the go / no-go._
2. **Device flow for GitHub and GitLab** from Go, tokens into the keychain, push with them.
3. **Wails v3 hello-world** with the same Go core and a CodeMirror editor (low risk, mostly to confirm v3 ergonomics).
4. **Sparse checkout** test: clone only `content/`, config and the media folder listing.

If step 1 passes, the remaining risk is ordinary product work. If it fails, switch mobile to isomorphic-git and accept two implementations of sync and frontmatter.

## 6. Open technical questions for Sid

1. **Wails v3 or v2?** (Recommended: v3, pinned.)
2. **Desktop with existing checkouts:** use system `git` there (full power, LFS, partial clone), or always go-git for identical behaviour on both platforms?
3. **Bitbucket at launch, or after GitHub + GitLab + generic token?** Its auth is the least friendly.
4. **Minimum OS targets:** e.g. iOS 17+, Android 10+, macOS 13+, Ubuntu 22.04+ (WebKitGTK 6.0 needs newer distros; Wails' gtk3 tag covers older ones until v3.1).

---

### Sources
- Spike: [docs/spikes/](../spikes/), go-git v5.19.3, yaml.v3, goccy/go-yaml v1.19.2, Go 1.26
- Wails: [v3.0.0 release](https://newreleases.io/project/github/wailsapp/wails/release/v3.0.0), [roadmap/status](https://docs-preview.wails.io/status/), [mobile guide](https://v3.wails.io/guides/mobile/)
- GitLab: [OAuth 2.0 identity provider API](https://docs.gitlab.com/api/oauth2) (device grant 17.2+, PKCE for public clients)
- Bitbucket: [phase 2 of app password deprecation](https://www.atlassian.com/blog/bitbucket/bitbucket-cloud-enters-phase-2-of-app-password-deprecation)
- From general knowledge, not re-verified this session: GitHub App device flow and `x-access-token`, gomobile usage by Tailscale/Berty, isomorphic-git in React Native, iOS BGTaskScheduler limits, Bitbucket OAuth needing a client secret.
