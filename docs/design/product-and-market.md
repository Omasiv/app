# Historical product and market research

_Research snapshot from 2026-11-11. Competitor details and recommendations reflect that date; see [the current product overview](../foundation.md) and accepted ADRs for today's direction._

_Started 2026-11-11. Brainstorm only, nothing built. Working name below is just "the app". **Revised the same day after Sid's decisions (section 0), which override the original recommendations in sections 1 and 5f.**_

**Sid's ask:** a set of desktop and mobile apps, like [Pages CMS](https://pagescms.org), that connect straight to GitHub and let people manage Markdown static sites. Framed as a detour from dg.

---

## 0. Sid's decisions (2026-11-11) and the revised plan

| # | Decision | What it changes |
|---|---|---|
| 1 | **First entry point into dg**, but v0 is just a simple git-backed CMS. atproto and other integrations roll out later | No Bluesky/Standard.site in v0. Keep a seam for "after publish" hooks |
| 2 | **Desktop and mobile ship together as a pair.** Sync between them is **git itself**, with drafts on separate branches | Real git on both platforms, not a host's REST API. Branch model below |
| 3 | **Expo for mobile, Go + Wails for desktop** | Two shells. Share as much as possible (below) |
| 4 | Read `.pages.yml` / Decap config, **plus our own format** for sites with none | New `dg` config file, defined below |
| 5 | **Audience: anyone with their own Markdown site.** Not client/agency editing | Dev-facing docs and pricing; no roles, invites or approvals |
| 6 | **Multiple git hosts:** GitHub, GitLab, Bitbucket, and generic git | Strong argument for git protocol over per-host APIs |

### 0a. Architecture: one Go core, two shells, one web UI

Wails is a Go backend with a web frontend, and Expo can host web UI (DOM components / webview) and native modules. So the split that avoids writing everything twice is:

```
            ┌──────────────── shared TypeScript UI ────────────────┐
            │ collection list, entry form, CodeMirror 6 editor,    │
            │ preview, draft/publish UI                            │
            └───────────────┬────────────────────────┬─────────────┘
                 Wails frontend                Expo (DOM components
                            │                   + RN screens for nav,
                            │                   camera, share sheet)
            ┌───────────────┴────────────────────────┴─────────────┐
            │                   Go core ("dgcore")                 │
            │ git (go-git): clone/fetch/commit/push/branches/merge │
            │ config: dg.yml + .pages.yml + Decap → one schema     │
            │ frontmatter YAML/TOML round-trip, slugs, media paths │
            │ image resize/EXIF strip, host auth adapters          │
            └───────────────┬────────────────────────┬─────────────┘
               linked directly in Wails      gomobile → .xcframework / .aar,
                                             wrapped as an Expo native module
```

- **Go core shared by both apps.** Desktop links it directly. Mobile gets it through `gomobile bind`, wrapped in an Expo module (Expo Modules API, Swift/Kotlin glue only). One implementation of git sync, config parsing and frontmatter means desktop and mobile can't disagree about a file.
- **Shared TS UI.** The editor and entry forms are web UI used in both shells. Mobile-only bits (navigation, camera, share sheet, widgets) are React Native.
- **Risks of this split:** gomobile only exposes simple types (pass JSON strings across the bridge); binary size adds ~10-20 MB to the mobile app; go-git has no partial clone (blob filtering), so image-heavy repos need shallow clones and care (see 0c). Spike the gomobile + go-git + Expo module path in week 1; if it's painful, the fallback is isomorphic-git in TS on mobile, at the cost of two git implementations.

### 0b. Git as the sync layer: branch model

- Each device keeps a **shallow local clone** (depth 1 on mobile, full on desktop optional). All edits commit locally first, so offline is free. Push when online.
- **One branch per draft:** `dg/drafts/<collection>/<slug>`. Creating a draft creates the branch; every save commits to it; the other device sees it after fetch. Per-entry branches mean two drafts never conflict with each other, and publishing one doesn't drag the others along.
- **Publish = squash-merge the draft branch into the site's publish branch** (usually `main`) as one clean commit ("Publish: <title>"), then delete the draft branch. Done locally with go-git and pushed, so it works the same on every host.
- **Edits to already-published entries** go straight to `main` by default, or optionally through a draft branch too (setting).
- **Conflicts:** drafts are effectively single-writer, so conflicts are rare. On a rejected push: fetch, rebase the local commits; if the same file changed on both sides, show "keep mine / keep theirs / view both" per file. No three-way merge UI in v0.
- **Gotcha:** some deploy hosts (Netlify, Cloudflare Pages, Vercel) build every pushed branch. That's a free preview per draft for some people, and wasted build minutes for others. Make the draft branch prefix configurable and document how to ignore `dg/drafts/*` in each host.
- **Fetch scope:** fetch only `main` + `refs/heads/dg/drafts/*` to keep mobile clones small.

### 0c. Hosts and auth

| Host | Sign-in | Notes |
|---|---|---|
| GitHub | GitHub App or OAuth, device flow | Device flow needs no client secret, so no backend |
| GitLab (.com + self-hosted) | OAuth with PKCE | Self-hosted needs the user to register an app, or use a token |
| Bitbucket | OAuth 2 or API token | App passwords are being replaced by API tokens; support tokens |
| Gitea / Forgejo / Codeberg / anything | HTTPS URL + personal access token | The universal fallback; also covers SSH later on desktop |

Git over HTTPS with a token works identically on all of them, so the only per-host code is sign-in and "list my repos". Tokens live in the OS keychain (Keychain, Android Keystore, macOS/Windows/libsecret via Go).

**Large repos:** shallow clone plus a per-site "don't download media until needed" mode isn't possible with go-git's lack of partial clone, so v0 just warns on repos over ~200 MB and recommends keeping originals out of git. Revisit (system git on desktop supports `--filter=blob:none`).

### 0d. Our own config format: `dg.yml`

For sites with no CMS config. Precedence: `dg.yml` > `.pages.yml` > Decap/Sveltia `config.yml` > inferred. It deliberately stays close to `.pages.yml` so the concepts transfer, and it's the file dg grows into later (atproto, Fediverse settings live under their own keys).

```yaml
# dg.yml (repo root)
version: 1
site:
  name: My Site
  url: https://example.com
  branch: main                 # publish branch
drafts:
  branch_prefix: dg/drafts/    # draft branches
media:
  input: static/images         # where files go in the repo
  output: /images              # path used in Markdown
  max_width: 1600
  strip_exif: true
collections:
  - name: posts
    label: Posts
    path: content/posts
    filename: "{date:YYYY-MM-DD}-{slug}.md"
    format: yaml-frontmatter   # or toml-frontmatter
    sort: date desc
    fields:
      - { name: title, type: string, required: true }
      - { name: date, type: date }
      - { name: tags, type: list }
      - { name: draft, type: boolean }
      - { name: cover, type: image }
      - { name: body, type: markdown }
files:
  - name: site
    label: Site settings
    path: data/site.yml
    fields:
      - { name: tagline, type: string }
# later, not v0:
# atproto: { ... }   fediverse: { ... }
```

- **Onboarding for a site with nothing:** scan common folders (`content/`, `_posts/`, `src/content/`, `posts/`), sample the newest files' frontmatter, propose a `dg.yml`, let the user tweak it, commit it.
- **Importers:** "convert my `.pages.yml` / Decap config to `dg.yml`" as an optional one-click, never required.
- Publish a JSON Schema for `dg.yml` so editors autocomplete it.

### 0e. Revised v0 scope

> **Update 2026-11-13:** Sid will build the **desktop app first (Go + Wails)**, then mobile (Expo). The core stays mobile-ready: one coarse JSON API, the worktree-less git path used on all platforms, and no OS-specific code (keychain, file watching) inside the core. A half-day gomobile smoke test early avoids surprises later.


**Both apps:**
- Add a site: pick host, sign in or paste token, pick repo; shallow clone.
- Read `dg.yml`, `.pages.yml`, Decap/Sveltia config; else guided `dg.yml` setup.
- Collections and single files; create/edit/delete entries; fields: string, text, markdown body, date, boolean, select, list/tags, image.
- CodeMirror 6 Markdown editor + preview; frontmatter round-trip preserving order, comments and unknown keys.
- Drafts on `dg/drafts/*` branches, publish by squash-merge, offline commits and push-on-reconnect, simple per-file conflict choice.
- Images: pick/drop, resize, EXIF strip, commit to media folder, insert path.

**Mobile extras:** camera, share sheet ("new entry from link/photo").
**Desktop extras:** drag-and-drop images, multiple windows, option to use an existing local checkout instead of a managed clone.
**Platforms:** iOS, Android, macOS, Linux; Windows desktop soon after (Wails supports it; test cost is the reason to wait, matching atoll's macOS + Linux first).

**Out of v0:** atproto/Bluesky/Fediverse, deploy-preview links, shortcodes/components, WYSIWYG, AI, multiple people per site, SSH auth.

**Effort:** two shells roughly doubles the UI-integration work. Realistic estimate is **12-16 weekends** for the pair, with the gomobile spike first.

### 0f. Money, revised

Same shape, adjusted for the pair: free for one site on both apps; **one-time Pro (~$20-30) unlocks unlimited sites on desktop and mobile** together (one purchase via a license key; mobile store rules need the purchase to also be possible in-app, so offer both). Subscription only when dg's hosted pieces arrive. Audience is individual site owners, so no team plan.

### 0g. Remaining open questions

1. **Name.** Decided 2026-11-11: **separate public brand**; dg stays internal. So `dg.yml` and `dg/drafts/` become `<brand>.yml` and `<brand>/drafts/` once a name is picked. Not garden-themed: Sid wants it kept apart from dg branding for now (may become a dg extension later). Sid wants a plain, descriptive name like "Pages CMS" that says what it does. Light web check 2026-11-11: RepoDesk, Markdown Desk, Commit CMS look free of direct product clashes; Repo CMS is a generic term; **taken:** RepoPress (repo-press.vercel.app, visual editing for GitHub repos), Static CMS (Decap fork), Gitmark CMS (Product Hunt). Store, domain and trademark checks not done yet.
2. **Publishing existing entries:** straight to `main`, or always via a draft branch? (Proposed: straight to `main`, setting to change.)
3. **Desktop clones:** should the app manage its own clones, or default to the user's existing checkouts in `~/Projects`?
4. **Open source?** Open-source the Go core (`dgcore`) and `dg.yml` spec, sell the apps? Fits dg's open-web positioning and Sid's revenue rule.

---

## 1. Original recommendations at a glance (superseded where section 0 differs)

| Question | Recommendation | Why, in one line |
|---|---|---|
| Build it? | **Yes, but as dg's editor, not a separate detour.** Mobile first, desktop later | Standalone it's a crowded, cheap niche; bundled with pdg's "publish to the open web" it has a story nobody else tells |
| Where's the gap | **A schema-aware native mobile app** that reads the config people already have (`.pages.yml`, Decap/Sveltia `config.yml`) and works offline | Web CMSes are clumsy on phones; existing mobile apps are generic Markdown-to-repo tools with no schema |
| Config format | **Don't invent one.** Read `.pages.yml` and Decap/Sveltia `config.yml`; fall back to inferring fields from existing frontmatter | Zero setup for sites that already use those CMSes; same "don't make people learn something new" rule as dg |
| Git approach | **GitHub API, no local clones.** GitHub App with device flow or PKCE, GraphQL `createCommitOnBranch` for atomic commits, SQLite cache for offline drafts | No server, no git binary on a phone, verified commits, fine-grained repo access |
| Stack | **Expo (React Native) + TypeScript**, editor as a web component (CodeMirror 6) so it can be reused on desktop via Tauri or plain web later | Matches the stack direction from the budget-tracker thread; mobile is where the gap is |
| Revenue | **Free for one site, one-time Pro (~$15-25)** for multiple sites, private repos, schema support and offline queue. Later: tie-in to the dg hosted companion | Competitors anchor at $1-3, so price on schema + dg integration, not on "edit Markdown" |
| Verdict | **Feasible and small (a v0 in 6-8 weekends).** Low earning ceiling on its own; worth it mainly as dg's front door | Not a venture business; a solid indie app with a clear role in Sid's ecosystem |

---

## 2. What Pages CMS does, and how

- **What it is:** an open-source (MIT, ~4.2k stars) web CMS that edits files in a GitHub repo directly. No content database: the repo is the source of truth. It does not replace the site generator, deploy platform or git workflow. ([docs](https://pagescms.org/docs/), [repo](https://github.com/pages-cms/pages-cms))
- **Config:** a `.pages.yml` at the repo root, read per repo and per branch. Top-level keys `media`, `content`, `components`, `settings`, `actions`. `content` holds **collections** (`type: collection`, a folder of entries with `path` and `fields`) and **single files** (`type: file`, e.g. `data/site.yml`). Field types: string, text, rich-text, code, number, boolean, date, select, image, file, object, block, reference, uuid. Minimal example:

  ```yaml
  media: media
  content:
    - name: posts
      type: collection
      path: content/posts
      fields:
        - { name: title, type: string }
        - { name: body, type: rich-text }
  ```
- **Auth:** a GitHub App. Users sign in, install the app on chosen repos, and Pages CMS acts with user-to-server tokens. Self-hosting means creating your own GitHub App (`npm run setup:github-app`).
- **Hosting:** free hosted version at app.pagescms.org, or self-host (Next.js + Drizzle + PostgreSQL, Better Auth, Vercel guide). Version 2.x is current. No pricing; sponsors only.
- **Media:** a configured media folder in the repo; uploads are committed as files.
- **No native apps.** It's a responsive web app; on a phone it works but it's a desktop UI squeezed down, with no offline mode.

## 3. Landscape

### 3a. Web-based Git CMSes (the "schema" side)

| Tool | Model | Notes |
|---|---|---|
| **Pages CMS** | Hosted or self-hosted web app, GitHub App, `.pages.yml` | Simplest setup; free; no mobile/offline |
| **Decap CMS** (ex-Netlify CMS) | SPA you add to your site at `/admin`, `config.yml` | ~19k stars; OAuth needs a proxy; aging codebase |
| **Sveltia CMS** | Svelte rewrite of Decap, same `config.yml` | Faster, better i18n, actively maintained; mobile-friendly-ish web UI |
| **TinaCMS** | Visual editing inside the live site, GraphQL, Tina Cloud | Heavier; React-centric; paid cloud for production |
| **Keystatic** | Config in TypeScript, Astro/Next-first, GitHub or local mode | Great DX for Astro/Next; tied to JS frameworks |
| **Publii** | Open-source desktop static-site CMS (Electron) with its own generator and themes; syncs to GitHub/Netlify etc. | The closest existing *desktop* app, but it owns the site format rather than editing your existing repo |
| **CloudCannon, Front Matter CMS (VS Code)** | Commercial visual CMS / editor extension | CloudCannon is the paid agency product; Front Matter is desktop-in-VS Code |

None of these ship native mobile or desktop apps. All assume a browser with a decent screen.

### 3b. Native apps (the "editor" side)

| App | Platforms | Price | What it does |
|---|---|---|---|
| **Git Blog** (launched Mar 2026) | iPhone/iPad | Free + $2.99 unlock | Block Markdown editor, photo upload with resize, frontmatter templates, publish to main/branch/PR. Generic, no per-site schema ([App Store](https://apps.apple.com/us/app/id6759486108), [Product Hunt](https://www.producthunt.com/products/git-blog)) |
| **HugoNest** | iOS (Android "coming") | $0.99 + $0.99/mo AI | Hugo/Jekyll editor with git clone/sync, offline, AI assistant ([site](https://hugonest.github.io)) |
| **Octopage** | iPhone | $1 | Jekyll post editor ([AlternativeTo](https://alternativeto.net/software/octopage/about)) |
| **GitJournal** | iOS, Android | Free / Pro | Markdown notes in a git repo; used by some for Hugo |
| **Working Copy** | iOS | Free + Pro | Full git client; pairs with any editor via Files. Powerful, not a CMS |
| **Obsidian + Git plugin, iA Writer, Ulysses** | All / Apple | Various | Great writing, git is bolt-on and fragile on mobile |

**Takeaway:** the space has two halves that don't meet. Web CMSes know your schema but are bad on phones. Mobile apps are good on phones but treat every site as "a folder of Markdown with some frontmatter", priced at $1-3. Nobody is a native, schema-aware, offline-capable client for the configs people already have.

### 3c. Direct competitor list (checked 2026-11-11)

"Direct" = a GUI that edits Markdown/frontmatter **inside your existing git repo**.

**Web**

| Product | Hosts | Schema | Price | Open source | Notes |
|---|---|---|---|---|---|
| Pages CMS | GitHub | `.pages.yml` | Free (hosted or self-host) | MIT, ~4.2k stars | Closest model; no native apps |
| RepoPress | GitHub | None (auto-detects content root) | Free in early access | MIT | New (2026); saves as PRs. Closest newcomer |
| Outstatic | GitHub | Custom fields in dashboard | Self-host free; Pro $9.99/user/mo | Yes, ~3.2k stars | Next.js-based; hosted Pro adds AI, roles |
| Sveltia CMS | GitHub, GitLab, Gitea/Forgejo | Decap `config.yml` | Free | MIT | Most active Decap-compatible option |
| Decap CMS | GitHub, GitLab, Bitbucket | `config.yml` | Free | MIT, ~19k stars | Aging; needs OAuth proxy |
| Keystatic | GitHub or local | TypeScript config | Free; Keystatic Cloud paid | Yes | Astro/Next/Remix only |
| TinaCMS | GitHub (via Tina Cloud) | TS/GraphQL schema | Tina Cloud paid | Apache 2.0 | Visual editing; heavy |
| CloudCannon | GitHub, GitLab, Bitbucket | Own config | $49/mo, Team $300/mo | No | Agency-grade commercial leader |
| Siteleaf | GitHub (Jekyll only) | Own | Free for devs/OSS, paid plans | No | 13+ years old; "new version coming" |
| Prose.io | GitHub | Light `_prose.yml` | Free | Yes | Old, looks unmaintained (from memory, page didn't render) |

**Native**

| Product | Platforms | Hosts | Schema | Price | Notes |
|---|---|---|---|---|---|
| Git Blog | iPhone/iPad | GitHub | Frontmatter templates | Free + $2.99 | Closest native rival; launched Mar 2026 |
| HugoNest | iOS (Android "soon") | Git clone | None (frontmatter editor) | $0.99 + $0.99/mo AI | Hugo/Jekyll, offline |
| Octopage | iPhone | GitHub | None | $1 | Jekyll only, small |
| GitJournal | iOS, Android | Any git | None | Free / Pro | Notes app; some use it for Hugo |
| Front Matter | VS Code extension | Local files | Content types config | Free, OSS | Desktop "CMS inside the editor" |
| **Textorium** (added 2026-11-11) | macOS 14.6+ | Local site folder + git | Frontmatter panel (dates, tag chips, toggles), visual + source modes | $4.99 one-time | Launched Jan 2026, v1.2 Oct 2026. Hugo/Jekyll/11ty/Astro, multi-site, dev-server preview, Shortcuts capture. **Closest desktop rival**; Mac-only, no mobile, no config-driven schema |

**Adjacent (not direct)**: **Working Copy** (iOS/iPadOS, Mac app announced as coming; libgit2 1.9, LFS, GitHub/GitLab/Bitbucket/Gitea/Forgejo/SSH, Files app provider, rich Shortcuts actions, Markdown preview; free + one-time Pro $29.99 that includes 12 months of new features, then optional $9.99 upgrade; v7.0.7 Oct 2026, 4.8 from 3.8K ratings). A full git client, not a CMS: no schema, no frontmatter forms, no draft/publish flow. Its pricing model is a good template for ours, and it proves libgit2 + LFS work on iOS. Also Publii (free OSS desktop CMS, active, ~7.4k stars, but owns the site format instead of editing your repo), Working Copy (iOS git client), Obsidian + Git plugin, iA Writer.

**Read:** nobody ships a schema-aware desktop + mobile pair across multiple git hosts. The nearest threats are Pages CMS or Sveltia going native/PWA, and Git Blog adding schema support.

## 4. The gap native apps would fill

1. **Writing on the go with the right fields.** Open the app, see "Posts", "Notes", "Projects" as defined in the site's config, get a proper date picker, tags select, image field with the correct media folder. No YAML typing on a phone keyboard.
2. **Offline.** Draft on a plane, queue commits, sync when online. Web CMSes can't do this.
3. **Photos.** Camera to resized, correctly named, committed image in the right folder, inserted at the cursor. This is the single best reason to have a native mobile app.
4. **Share sheet and quick capture.** Share a link or photo from any app into a new "note" or "link" entry. Widgets for "new post".
5. **Zero setup for existing sites.** If the repo already has `.pages.yml` or Decap `config.yml`, it just works. That's a free ride on those projects' adoption.
6. **(dg tie-in) Publish everywhere.** After commit, the same app can cross-post to Bluesky / create the Standard.site record (pdg's job), and later show replies and reactions on each post. This is what no other editor does.

**Desktop is a weaker gap.** On a laptop people already have VS Code, Obsidian, Front Matter CMS and the web CMSes. Desktop is worth it later only because the same codebase gets it nearly free (menus, multiple windows, drag-and-drop images, local repo mode).

**Who it's for:** developers with a personal static site (Sid's natural audience), plus the "dev sets up the site, the client or partner edits it" case, where the dev picks the tool. That second case is a dev tool by purchase decision, even though the person typing isn't a dev.

## 5. Technical approach

### 5a. GitHub access

- **GitHub App, not an OAuth App.** Users choose which repos the app can touch (fine-grained), tokens expire and refresh, and commits can be attributed properly.
- **No backend needed for auth.** Use the **device flow** (works without a client secret) or the web flow with **PKCE** for native apps. Store tokens in the Keychain / Android Keystore.
- **Reads:** REST contents and Git Trees API (`GET /repos/{o}/{r}/git/trees/{sha}?recursive=1`) to list a collection in one call; fetch blobs lazily. Cache in SQLite keyed by blob SHA.
- **Writes:** GraphQL **`createCommitOnBranch`**: multiple file adds/deletes in one atomic commit, with `expectedHeadOid` for optimistic concurrency, and the commit shows as **Verified**. Ideal for "post + 3 images" saves.
- **Branch/PR mode:** optional "save as draft PR" for people with preview deploys (Netlify/Vercel/Cloudflare Pages comment the preview URL on the PR; the app can surface it).
- **Rate limits:** 5,000 requests/hour per user is plenty for an editor.
- **Later:** GitLab/Gitea/Forgejo/Codeberg adapters behind the same interface (Codeberg and Forgejo matter to the open-web crowd dg targets).

### 5b. API vs local clones

| | GitHub API (recommended) | Local clone (isomorphic-git / libgit2) |
|---|---|---|
| Setup | Instant, no full download | Clones whole repo incl. images; big sites hurt on phones |
| Offline | Cached files + queued commits | Full offline |
| Conflicts | Detect via `expectedHeadOid`/blob SHA, simple per-file merge UI | Real git merges, much harder UX |
| Non-GitHub hosts | One adapter per host | Any git remote |
| Desktop | Fine | Natural (edit the repo already on disk) |

**Recommendation:** API-first on mobile. On desktop later, add a "local folder" mode that edits a checked-out repo on disk and leaves git to the user's tools.

### 5c. Content model and schema

- **Parse** `.pages.yml` and Decap/Sveltia `config.yml` into one internal schema (collections, single files, fields, media folders, filename pattern). Support the common 80% of field types first: string, text, markdown/rich-text, date, boolean, select, list of strings, image, object. Ignore unknowns gracefully (show raw YAML for that field).
- **No config?** Infer: scan `content/**`, `_posts`, `src/content/**`, `posts/`, sample frontmatter from the 20 newest files, and propose a schema the user can save as `.pages.yml` (a nice bridge: our app writes a standard file, not a proprietary one).
- **Frontmatter:** YAML (and TOML `+++` for Hugo) round-tripping that **preserves key order, comments and unknown keys**. Losing someone's frontmatter formatting is the fastest way to get uninstalled. Use `yaml` (eemeli) document API for this.
- **Body editing:** Markdown source editor (CodeMirror 6) with a formatting toolbar and live preview, not WYSIWYG. Respects that the file is the truth and avoids rewriting Markdown. Optional rich mode later.
- **Shortcodes/MDX components:** v0 leaves them as text with syntax highlighting. Later: snippets defined in the config (Pages CMS `components`).

### 5d. Images

- Pick from camera/library, strip EXIF location, resize to a configurable max (e.g. 1600px), convert HEIC to JPEG/WebP, name by slug + date, commit into the configured media folder, insert the correct public path (the config's `media.input`/`media.output` distinction: repo path vs URL path).
- Large-media warning: images bloat repos. Later option: upload to R2/S3 and insert a URL instead (a natural paid/hosted feature).

### 5e. Previews

- **v0:** Markdown preview only (rendered with the site's base styles if a CSS URL is configured).
- **v1:** "Open deploy preview" for PR/branch saves, by reading the preview URL from commit statuses / check runs (Netlify, Vercel, Cloudflare all post them).
- **Not doing:** running Hugo/Astro builds in the app. Too heavy, too many generators.

### 5f. Stack

Sid asked to avoid two codebases in the budget-tracker thread, and the default there was React Native + Expo.

| Option | Mobile | Desktop | Notes |
|---|---|---|---|
| **Expo / React Native (recommended)** | Mature, native feel, share sheet, widgets via small native modules | Weak (RN macOS/Windows exist but niche) | Best for the mobile-first gap. Put the editor in a webview/DOM component (CodeMirror 6) so it's reusable |
| **Tauri 2** | Works on iOS/Android but younger, smaller plugin ecosystem, webview UI | Excellent, tiny binaries | Strong for desktop; Rust side would hold git/API logic. Mobile share sheet/widgets need native work anyway |
| **Flutter** | Mature | Good | One codebase for all, but Dart and no reuse of web editors |
| **Go (gomobile / Wails)** | Painful | Wails is fine | Sid likes Go, but UI-heavy mobile app is the wrong fit |

**Plan:** shared TypeScript core (schema parsing, frontmatter round-trip, GitHub client, sync queue) used by an **Expo** mobile app. Desktop later as either a **Tauri** shell or a plain web build reusing the same core and editor. pdg integration via calling the same atproto endpoints from TS (or a small hosted endpoint), rather than embedding the Go CLI.

## 6. How it fits with dg

- **As a detour:** it shares nothing with pdg except "Markdown static sites on GitHub". It would compete for Sid's limited time with dg, which already has timing risk (Sequoia, Bridgy Fed).
- **As a complement (recommended framing):** dg's weak point is that it's a CLI run at build time. The app becomes the **writer-facing front door**: write on your phone, commit to your site, and dg handles "also publish to the Atmosphere/Fediverse and bring replies back". The app can show per-post Bluesky stats and replies (from pdg's stored post URIs), which no other Git CMS can do.
- **Order that keeps dg moving:** finish the pdg interactions web components first (they're the dg differentiator), then build the app v0 as a standalone editor, then add a "Publish to Bluesky / Standard.site" step in v1.

## 7. Risks

1. **Low price anchor.** Mobile competitors charge $1-3. "Edit Markdown on GitHub" alone won't sustain a meaningful price. Mitigation: sell schema support, offline, multi-site and dg integration.
2. **Pages CMS or Sveltia ship a PWA / better mobile UI.** Likely eventually. A PWA still can't do share sheet, widgets, camera pipeline and real offline well on iOS, but it narrows the gap.
3. **Frontmatter and config edge cases.** Hugo TOML, Jekyll quirks, Astro content collections with Zod schemas, MDX. Lots of long-tail support work. Mitigation: be strict about round-tripping and honest about supported field types.
4. **GitHub-only.** Fine for v0, but the open-web audience leans to Codeberg/Forgejo. Keep a host adapter interface from day one.
5. **App Store review and two-store maintenance.** Mobile is ongoing effort (OS updates, review delays). Small but real tax for a solo dev.
6. **Consumer drift.** The "client edits their site" segment is non-technical end users, which Sid isn't drawn to. Mitigation: target devs and let them hand it to clients; keep support docs dev-facing.
7. **Focus.** The biggest risk is splitting time between this and dg before either ships.

## 8. Monetization

| Option | Fit | Notes |
|---|---|---|
| **Free + one-time Pro (~$15-25)** | Best for v0 | Free: one public-repo site, basic fields. Pro: unlimited sites, private repos, full schema, offline queue, PR mode, desktop |
| **Subscription ($2-4/mo)** | Only once there's server cost | e.g. image CDN offload, hosted previews, dg companion (followers, replies) |
| **Agency/team plan** | Later | Per-seat for agencies whose clients edit; this is where CloudCannon makes money, but it pulls toward support load |
| **Open-source core, paid apps** | Possible | Open-source the TS core (schema + GitHub client) for goodwill; sell the store apps. Same model as many indie Mac/iOS apps |
| **Bundle with dg hosted (~$3-5/mo)** | Best long-term | App Pro included with the dg hosted companion subscription; one product story, one price |

Realistic outcome: a few hundred to low thousands of Pro unlocks a year if it's good and gets on Hugo/Astro/11ty forums and Hacker News. Meaningful as side income, not a living, unless the dg subscription works.

## 9. Suggested v0 scope (mobile, ~6-8 weekends)

**In:**
- iOS + Android (Expo). GitHub App sign-in via device flow; pick repo + branch.
- Read `.pages.yml` and Decap/Sveltia `config.yml`; infer a schema if neither exists, offer to save it as `.pages.yml`.
- Collections list (search, sort by date), create/edit/delete entries, single-file editing (e.g. site data YAML).
- Fields: string, text, markdown body, date, boolean, select, string list/tags, image.
- CodeMirror Markdown editor with toolbar and preview; YAML/TOML frontmatter round-trip that preserves formatting.
- Photo pipeline: camera/library, resize, EXIF strip, commit to media folder, insert path.
- Atomic commits via `createCommitOnBranch`; save to branch or main; offline drafts and queued commits with conflict detection.
- Share sheet: "new entry from shared link/photo".

**Out (later):** desktop, local-repo mode, GitLab/Codeberg, deploy-preview links, components/shortcodes, rich WYSIWYG, AI features, dg/Bluesky publish step, teams, image CDN offload.

**v1 candidates:** deploy preview links, desktop via Tauri, "Publish to Bluesky / Standard.site" using pdg's model, replies and reactions per post.

## 10. Open questions for Sid

1. **Detour or front door?** Is this a standalone app, or dg's editor? (Recommendation: dg's editor, built after the interactions web components.)
2. **Mobile first OK?** Desktop has the weaker gap; fine to defer it?
3. **Stack:** Expo (mobile-first, matches the budget-tracker direction) vs Tauri 2 (desktop-first, Rust) vs staying closer to Go?
4. **Config stance:** happy to adopt `.pages.yml` + Decap `config.yml` instead of a dg-specific format?
5. **Who's the buyer:** devs with personal sites only, or also devs setting up sites for clients?
6. **Hosts:** GitHub only for v0, or Codeberg/Forgejo from the start given dg's open-web audience?

---

### Sources
- Pages CMS: [docs](https://pagescms.org/docs/), [GitHub](https://github.com/pages-cms/pages-cms)
- Git Blog: [App Store](https://apps.apple.com/us/app/id6759486108), [Product Hunt](https://www.producthunt.com/products/git-blog)
- [HugoNest](https://hugonest.github.io), [Octopage on AlternativeTo](https://alternativeto.net/software/octopage/about)
- [Decap vs TinaCMS vs Sveltia guide (Apr 2026)](https://www.pistack.xyz/posts/2026-04-28-decap-cms-vs-tinacms-vs-sveltia-cms-git-based-cms-guide-2026/)
- [Best headless CMS for Astro 2026 (Bitdoze)](https://www.bitdoze.com/best-headless-cms-for-astro/)
- GitJournal, Working Copy, Keystatic, CloudCannon, Front Matter CMS, GitHub App device flow/PKCE and `createCommitOnBranch`: from general knowledge, not re-verified this session.
