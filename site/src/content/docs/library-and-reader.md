---
title: Library and Reader
description: Save links and notes locally, and follow feeds in a reader that works offline.
order: 8
group: Guides
---

## Library: links, notes and a scratchpad

The Library holds saved links and copies, Markdown notes and a scratchpad that persists between sessions. It is local-first: it works on your machine, and syncs to a repository only if you connect one.

Notes are plain Markdown, so you can read them without the app.

## Reader: feeds that work offline

The Reader follows feed subscriptions and keeps read state. Like the Library, it is local-first with an optional repository. You can react to posts on Bluesky and Standard.site from it.

## Cleaning up old subscriptions

`omasiv-mcp` is a separate, read-only MCP server that checks your subscriptions for failing, moved, duplicate and stale feeds. The only thing it writes is a plan inbox. See `docs/guides/omasiv-mcp.md` in the repository.
