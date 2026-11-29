# omasiv

A git-backed Markdown CMS for static sites, as native **desktop** (first) and **mobile** (later) apps. Point it at a repo on GitHub, GitLab, Bitbucket or any git host and edit Hugo, Jekyll, Astro, Eleventy or Zola content with proper fields, drafts on branches and one-click publish. No server: the app talks git directly.

> `omasiv` is from Finnish *oma* + *sivu*, "my page". The domain is omasiv.com, the GitHub organisation is `Omasiv`, and the app identifiers are `com.omasiv.app` (release) and `com.omasiv.app.debug` (development builds).

## Status

Pre-alpha. M0–M5 are complete; M6 product work is in progress. See [the current project overview](docs/foundation.md), [the docs index](docs/README.md), and [the original repository plan](docs/plan.md).

## Layout

| Path | What |
|---|---|
| `core/` | Go module with all logic (git sync, schema, frontmatter, hosts, media). No UI, no OS code, no cgo |
| `desktop/` | Wails v3 app: binds `core/api`, implements OS pieces (keychain, dialogs, menus) |
| `ui/` | Shared React + TypeScript packages (`bridge`, `editor`, `forms`, `app`), reused by mobile later |
| `spec/` | `omasiv.yml` JSON Schema and sample sites used as test fixtures |
| `mobile/` | Placeholder (Expo, after desktop v0) |
| `tools/gomobile-smoke/` | Tiny gomobile target that keeps `core` mobile-safe |
| `docs/` | Current overview, architecture decisions, design history, and implementation plans |

## Requirements

- Go 1.26+
- Node 22+ and pnpm 10+
- Wails CLI v3.1.0: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`
- macOS: Xcode command line tools. Linux: `libgtk-4-dev libwebkitgtk-6.0-dev`

## Develop

```sh
pnpm install          # JS workspace (ui/* + desktop/frontend)
pnpm dev              # wails3 dev (hot reload)
pnpm test             # go tests + TypeScript type-check
pnpm bindings         # regenerate TS bindings after changing core/api
pnpm build            # production desktop build
```

## Licence

[GNU AGPL v3.0 or later](LICENSE). Copyright (c) 2026 Sid.
