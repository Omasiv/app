<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/svg/lockup/lockup-horizontal-dark.svg">
    <img src="brand/svg/lockup/lockup-horizontal-light.svg" alt="omasiv" width="360">
  </picture>
</p>

<p align="center"><strong>Write it down, keep it yours.</strong></p>

omasiv is a desktop app for editing the Markdown of a static site. Point it at a repository on GitHub, GitLab, Bitbucket or any git host, and edit Hugo, Jekyll, Astro, Eleventy or Zola content through proper fields. Drafts live on branches and publish is one commit. There is no server: the app talks to git directly, and your content stays in your repository.

The name comes from the Finnish *oma* and *sivu*: "my page". The domain is omasiv.com, the GitHub organisation is `Omasiv`, and the app identifiers are `com.omasiv.app` for releases and `com.omasiv.app.debug` for development builds.

## What you can do with it

- **Write.** Schema-driven forms, a Markdown editor with a live preview from your site's own generator, drafts, history, a media library and an image editor.
- **Publish.** Squash-publish, deploy status on any host, link checks, SEO checks and feed checks.
- **Cross-post.** Send entries to Bluesky, the fediverse, Micropub endpoints and dev.to. A paced queue reviews each post before it goes out and re-checks state before every send, so nothing posts twice.
- **Collect and read.** A Library of saved links, notes and a scratchpad, and a feed reader. Both work offline and sync to a repository only if you connect one.
- **Map.** Mind maps over your entries, notes and tags, stored as plain files in your Library repository.

## Pre-alpha: build from source, no releases yet

There are no downloads yet, so you build it yourself. Milestones M0 to M6 are done, and M7 is in progress, starting with mind maps. macOS and Linux are the desktop targets. A mobile app follows the desktop app.

[The product overview](docs/foundation.md) describes what exists today, [the docs index](docs/README.md) lists the decisions and design notes, and [the release and licensing plan](docs/adr/0072-distribution-channels.md) covers how it will ship.

## Build it

You need Go 1.26 or later, Node 22 or later, pnpm 10 or later, and the Wails CLI:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

On macOS, install the Xcode command line tools. On Linux, install `libgtk-4-dev` and `libwebkitgtk-6.0-dev`.

```sh
pnpm install          # JS workspace (ui/* and desktop/frontend)
pnpm dev              # run the app with hot reload
pnpm test             # Go tests, TypeScript type-check and the UI tests
pnpm bindings         # regenerate TS bindings after changing core/api
pnpm build            # production desktop build
```

## Where things live

| Path | Contents |
|---|---|
| `core/` | The Go module with all logic: git sync, schema, frontmatter, hosts, media. No UI, no OS code, no cgo |
| `desktop/` | The Wails v3 app. It binds `core/api` and implements the OS pieces: keychain, dialogs, menus, updates |
| `ui/` | React and TypeScript packages shared with the future mobile app: `bridge`, `editor`, `forms`, `app`, `theme`, `components` |
| `brand/` | The brand pack: mark, wordmark, lockups and app icons for every platform |
| `spec/` | The `omasiv.yml` JSON Schema and sample sites used as test fixtures |
| `tools/` | `gomobile-smoke`, which keeps `core` mobile-safe, and `omasiv-mcp`, a read-only MCP server for Reader cleanup |
| `mobile/` | A placeholder for the Expo app |
| `docs/` | The product overview, architecture decisions, design history and plans |

## The mark, palette and type

The mark is an open ring with five document lines, the third in the accent colour. Use the full mark at 40 px and above and the small mark below that. The pack holds SVG and PNG files for light, dark, mono and Dusk backgrounds, plus iOS, macOS, Android, Windows and Linux icons. Its [README](brand/README.txt) has the usage rules.

<table>
  <tr>
    <td align="center" bgcolor="#F6F1E9"><br><sub><b>Paper</b><br>#F6F1E9</sub><br><br></td>
    <td align="center" bgcolor="#1E1B26"><br><sub><font color="#F1ECE2"><b>Ink</b><br>#1E1B26</font></sub><br><br></td>
    <td align="center" bgcolor="#5B54C8"><br><sub><font color="#FFFFFF"><b>Dusk</b><br>#5B54C8</font></sub><br><br></td>
    <td align="center" bgcolor="#A39CFF"><br><sub><font color="#1E1B26"><b>Lilac</b><br>#A39CFF</font></sub><br><br></td>
    <td align="center" bgcolor="#E3DBCC"><br><sub><font color="#1E1B26"><b>Linen</b><br>#E3DBCC</font></sub><br><br></td>
  </tr>
</table>

Dusk is the accent on light backgrounds and Lilac is the accent on dark ones. Newsreader sets the wordmark, titles and reading text. Inter sets the interface, and JetBrains Mono sets code.

## Licence

[GNU AGPL v3.0 or later](LICENSE). Copyright (c) 2026 Sid.
