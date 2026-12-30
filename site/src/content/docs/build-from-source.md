---
title: Build from source
description: Build the app and the website on your own Mac.
order: 11
group: Contribute
---

You need a Mac with Xcode 27, Go 1.26.1 or later, Node 22 and pnpm 12.

## The app

The logic is in Go and the interface is in Swift. The Go part is built first, as a framework:

```sh
git clone https://github.com/Omasiv/app.git
cd app
scripts/release/install-gomobile.sh
scripts/build-core-xcframework.sh
open apple/apple.xcodeproj
```

`gomobile` and `gobind` go in `$(go env GOPATH)/bin`, which must be on your `PATH`. In Xcode, choose your own team and bundle identifiers. iCloud sync needs a container of your own.

## The tests

```sh
pnpm test
swift test --package-path apple/Packages/OmasivUI
```

## This website

```sh
pnpm install
pnpm site:dev
```

## Where things are

| Folder | What is in it |
|---|---|
| `core/` | The logic in Go: git, drafts, publishing, the Library and the Reader |
| `apple/` | The app in Swift, with its packages |
| `site/` | This website, with these docs |
| `docs/` | The decisions, with their reasons |

Changes come in by pull request. The rules for the code are in `AGENTS.md`.

## Licence

Omasiv is under the [Mozilla Public License 2.0](https://github.com/Omasiv/app/blob/main/LICENSE).
