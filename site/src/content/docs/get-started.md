---
title: Build from source
description: Build and run omasiv from the repository, for contributors and anyone who prefers to compile it.
order: 2
group: Getting started
---

Most people should use a [test build](/docs/install/). Build from source if you want to read the code, run the tests or contribute.

## What you need

- Go 1.26 or later
- Node 22 or later
- pnpm 10 or later
- The Wails CLI, v3.1.0:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

On macOS, install the Xcode command line tools. On Linux, install `libgtk-4-dev` and `libwebkitgtk-6.0-dev`.

## Clone and build

Clone the repository from [github.com/Omasiv/app](https://github.com/Omasiv/app), then run these commands from the repository root:

```sh
pnpm install          # JS workspace (ui/* and desktop/frontend)
pnpm dev              # run the app with hot reload
pnpm test             # Go tests, TypeScript type-check and the UI tests
pnpm bindings         # regenerate TS bindings after changing core/api
pnpm build            # production desktop build
```

Run `pnpm bindings` after any change to `core/api`, so the TypeScript bindings match the Go API.

## Where to go next

- [How omasiv works](/docs/how-omasiv-works/) explains the git model.
- [Where things live](/docs/where-things-live/) lists the folders of the repository.
