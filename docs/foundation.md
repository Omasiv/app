# Foundation

_Updated 2026-11-27. Product and architecture snapshot. See the [documentation index](README.md) for current and historical documents. The code determines behavior; accepted ADRs record architecture decisions. `omasiv` remains a codename._

---

## 1. What

A **git-backed Markdown CMS for static sites**, as native apps. Point it at a repository on GitHub, GitLab or any git host and edit a Hugo, Jekyll, Astro, Eleventy or Zola site with proper fields, drafts, media handling and one-click publish. There is no server: the app talks git directly.

Around that editor, the app grows into a **personal publishing hub**, with the user's own site at the centre:

| Part | What it does |
|---|---|
| **Writing** | Schema-driven entry forms, a Markdown editor with live preview from the site's own generator, drafts, history, media library and image editor |
| **Publishing** | Squash-publish, deploy status on any host, link checking, health checks, SEO, feeds |
| **Cross-posting** | Bluesky and Standard.site, the fediverse (Mastodon API), Micropub, dev.to; per-collection rules and a durable, paced Outbox |
| **Library** | Saved links and copies, portable Markdown notes and a persistent scratchpad; local-first with explicit sync to an optional repository A capture hotkey, which the person records in Settings, opens a small window from any app to add a quick note to the scratchpad (ADR 0076) |
| **Reader** | Feed subscriptions and read state, local-first with an optional repository; reactions on Bluesky and Standard.site posts |
| **Maps** | Saved, editable mind maps over entries, Library notes, saved items and tags, with connections found from explicit links and shared tags (each with a stated reason). A map is a folder in the Library repository (`maps/<id>/`: `index.md`, `map.yml`, `layout.yml`, `discovered.yml`) that stays readable without the app. Discovered and manual layers stay separate, so refresh keeps the author's edits. Viewed and edited from the Library "Maps" tab; scope is editable; Export writes an SVG and a Mermaid flowchart to `maps/<id>/renders/` in one local commit (ADR 0068) |

Today it is a macOS and Linux desktop app (Wails v3). A mobile app (Expo) follows.

## 2. Why

**The gap.** Web git CMSes (Pages CMS, Decap, Sveltia, Keystatic, CloudCannon) need a browser and a connection. Native apps are either single-platform, schema-less or one-host (Git Blog, Textorium, HugoNest, Working Copy). A check on 2026-11-11 found no schema-aware editor that works across desktop and mobile and across several git hosts.

**Beliefs behind the design**

1. **Your site is yours.** Content stays Markdown in a repository you own. The app never holds it hostage: remove the app and nothing breaks.
2. **Git is the sync layer** (ADR 0002). No backend, no accounts of ours, no sync service to run or pay for. Drafts live on branches, publish is one squash commit.
3. **Local-first.** Saves are local and instant; the network is for sync and for publish. Offline is normal, not an error.
4. **Never mangle a file.** Frontmatter edits patch only the lines that changed; an unchanged file stays byte-identical. Existing sites work with no migration.
5. **Never double-post.** Cross-posting is reviewed before it is queued, paced per destination, and re-checks state before every send.
6. **Credentials stay in the OS keychain.** Never in `.git/config`, logs or fixtures.
7. **The open web first.** Your site is the origin; Bluesky, the fediverse and dev.to are copies that link back.

**Anti-goals.** Not a hosted service, not a team or agency tool (no roles, invites or approvals), not a page builder, not a replacement for a code editor.

## 3. Who

**Primary: people with their own Markdown static site**, mostly developers and technical writers with a personal blog, digital garden or documentation site, who today edit in VS Code or Obsidian, or in a web CMS, and want something faster and nicer on a laptop and a phone.

**Secondary:** a developer who sets up a site and hands editing to a partner or client. The developer chooses the tool, so it is still a developer-facing product.

**Why they would switch**

- Proper fields and validation instead of hand-written YAML.
- Photos and images land in the right folder, resized, named and inserted.
- Drafts and offline that work without thinking about branches.
- One place to publish, then cross-post and read replies.

## 4. How

### Architecture

```
 React UI (ui/*)  ── @omasiv/bridge (the only way UI reaches the core) ──┐
 Wails v3 shell (desktop/)   Expo shell (mobile/, later)                    │
                                                                             ▼
                         Go core (core/api): all logic, no cgo, no OS code
   gitsync · schema · frontmatter · media · hosts · secrets (interface)
   atproto · fediverse · micropub · devto · reader · clip · feed · outbox
```

- **One Go core, two shells.** The shell implements OS pieces (keychain, dialogs, file watching, menus) behind interfaces the core defines. `tools/gomobile-smoke` must keep building, which proves the core is mobile-safe.
- **Worktree-less git** (ADR 0003): read from the object database, write commits by building trees. Same path on every platform.
- **Shared UI.** `ui/*` is shell-agnostic and tested against a fake bridge; Tamagui components and a design language shared with the mobile app later.
- **Schema.** `omasiv.yml`, `.pages.yml` or a Decap config is read; with none, a schema is inferred and the user can accept it. Settings write to `omasiv.yml`.

### Git model

| Action | What happens |
|---|---|
| Save | A local commit on a draft branch (`<prefix>/drafts/<collection>/<slug>`); no network |
| Sync | One fetch and one push for all drafts that are ahead; background, batched |
| Publish | The one write that goes to the host on request: squash by tree construction plus one push that also deletes the draft branch; offline it becomes a queued request |
| Conflict | Rare (drafts are single-writer); per-file choice |

### Cross-posting

One model for every destination: a rule (Never / Ask me / Always) and one status per destination per entry. The **Outbox** (ADR 0061) is a durable per-site queue with a scheduler per site and pacing per destination. Bulk send and Catch up show a plan to review before anything is queued. Rate limits, sign-outs and failures become visible states, and a post that may have been sent is never retried silently.

### Quality bars

- Go: `go vet`, `gofumpt`, tests with an in-process git server, no network in unit tests; real-host tests are opt-in.
- TypeScript: strict, `tsc` clean, vitest against the fake bridge, Prettier.
- Every frontmatter change has a golden test. Every decision that changes architecture has an ADR.
- **Licence:** AGPL-3.0-or-later. Dependencies must be compatible.

## 5. State today (2026-11-27)

M0–M6 are complete. M6 includes the Library and Reader, Explore and reactions, local checkout sites, podcast playback, link checking and health, deploy integrations, cross-post destinations and Outbox, and the current flat UI system. ADRs 0065 and 0066 record live-canvas image editing and pattern-driven entry filenames. See `AGENTS.md` section 7 and the ADRs for the feature inventory.

M6 is closed as a development milestone. M7 begins with mind maps; the Library notes and scratchpad foundation is implemented as the first supporting capability. See [M7 scope](m7.md) for the four agreed feature areas. Release and real-service validation remain separate follow-up work.

M7 also implements copying an entry between connected owned sites as an independent local draft, with reviewed field mapping, optional canonical attribution, explicit media reuse/copy choices, and recoverable operation receipts ([ADR 0069](adr/0069-owned-site-cross-post.md)). The feature branch has passed automated integration checks and code review; running-app visual QA remains outstanding.

**Release and validation still ahead**

- The fediverse, Micropub, dev.to and Outbox flows still need real-service validation.
- The Outbox sends while the app is open and resumes its queue on launch.
- Notarisation remains future work. Updates are checked on start and daily, shown in Settings > About & updates, and signed once the release key is set up (ADR 0073).
- The product name remains open. Windows and mobile builds have not shipped; mobile remains a proposal.

## 6. Future

**Next: a beta (macOS first).** Signed and notarised DMG on GitHub Releases, outside the App Store: it avoids App Store review, the sandbox (which conflicts with arbitrary folders, a localhost OAuth listener and the keychain flows) and the historical tension between App Store terms and the AGPL. The steps, in order:

1. Pick the name; set the bundle ID and signing identity once.
2. Release workflow: build, sign, notarise, attach to a GitHub Release on a tag.
3. Production OAuth apps for GitHub and GitLab, set through build flags.
4. Signed auto-update (done, ADR 0073: set the release key before the first signed release) and a feedback path (a prefilled issue with version and OS, no content or tokens).
5. A first-run test on a clean Mac, then the opt-in real-service tests, then a short known-gaps list for testers.

**Then, in rough order**

- Feedback and fixes from the beta.
- **Mobile** (Expo + gomobile): capture and light editing, share-sheet saves, photos, reading; the core already builds for it. See [design/mobile-plan.md](design/mobile-plan.md).
- Linux and Windows builds, once macOS is stable.
- Fediverse reading (timeline, notifications), IndieAuth for Micropub, Hashnode if its API opens up.
- A queue that can send while the app is closed (needs an OS background task, so desktop and mobile differ).
- Optional host connections for deploys (Cloudflare Pages is in; Netlify, Vercel and others after).
- Scheduled publishing, entry templates, create-a-site-from-a-template.

**Money (undecided).** Earlier proposal: free for one site, a one-time Pro purchase for unlimited sites across desktop and mobile; subscription only if hosted pieces ever appear. No team plan. Open: whether the core is also published separately under a permissive licence.

**Deliberately not planned:** a hosted backend, real-time collaboration, an ActivityPub actor for the user's site (needs an always-on inbox; see plan.md section 9), and anything that makes the app required to read the user's own content.

## 7. Open decisions

| Decision | Needed by |
|---|---|
| Product name (shortlist: Galley, Colophon, Masthead; none checked for clashes) | Before the first signed build |
| Beta audience: invited group or public link | Before announcing |
| Pricing and whether the core is open-sourced separately | Before a paid release |
| App Store as a later channel (needs a sandbox pass and a licence question settled) | After beta feedback |
