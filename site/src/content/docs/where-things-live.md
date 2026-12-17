---
title: Where things live
description: The folders of the omasiv repository and what each one holds.
order: 11
group: Reference
---

The repository is one git repository with these top-level folders.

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
| `site/` | This website, an Astro project. It is a standalone npm project outside the pnpm workspace |
