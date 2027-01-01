<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="site/public/lockup-horizontal-dark.svg">
    <img src="site/public/lockup-horizontal-light.svg" alt="Omasiv" width="360">
  </picture>
</p>

<p align="center"><strong>Write it down, keep it yours.</strong></p>

Omasiv is an app for the Mac, the iPhone and the iPad that edits the Markdown of a static site. Point it at a repository on GitHub, GitLab,
Bitbucket or any git host, and write for your Astro, Eleventy, Hugo, Jekyll or Zola site. Omasiv has no server of its own: the app talks to git
directly, and your content stays in your repository.

The name comes from the Finnish *oma* and *sivu*: "my page".

## What it does

- **Write.** A native Markdown editor, with a post's fields beside it. What you type is saved to a draft, and drafts are branches in your
  repository. It also reads the settings of Decap and Pages CMS.
- **Preview.** On the Mac, your site's own generator shows the real page in a window beside the text, and follows each save.
- **Publish.** One post, or every waiting draft in one push, with checks first and the state of the deploy after.
- **Cross-post.** Send posts to Bluesky, the fediverse, Micropub and dev.to.
- **Collect and read.** A Library of saved links, notes, a scratchpad and maps, and a feed reader. Both work without a repository, and sync
  through one if you connect it.

Everything you write is a plain file that other tools can read. [File over App](docs/philosophy.md) says what that means here.

## State

Omasiv is in beta. The Mac app is on the [releases page](https://github.com/Omasiv/app/releases), and testers get the iPhone and iPad app in
TestFlight. The releases up to `v0.0.1-beta.9` are an earlier app for the desktop, whose code is on
the [`legacy`](https://github.com/Omasiv/app/tree/legacy) branch.

## Build it

You need a Mac with Xcode 27, Go 1.26.1 or later, Node 22 and pnpm 12. The Go core is built first, as a framework for the apps:

```sh
scripts/release/install-gomobile.sh      # gomobile and gobind, in $(go env GOPATH)/bin, which must be on your PATH
scripts/build-core-xcframework.sh
open apple/apple.xcodeproj
```

The project signs with our team. To run the app yourself, choose your own team and bundle identifiers in Xcode. iCloud sync needs a container of
your own too.

```sh
pnpm test                                             # the core's vet and tests
swift test --package-path apple/Packages/OmasivUI     # the tests of one Swift package
pnpm install && pnpm site:dev                         # the website
```

## Where things are

| Path | What it has |
|---|---|
| `core/` | All the logic, in Go: git, drafts, publishing, the Library and the Reader. No interface, no code for one system, no cgo |
| `apple/` | The app in Swift: the Xcode project and its packages |
| `site/` | [omasiv.com](https://omasiv.com), in Astro |
| `spec/` | Sample sites of each generator, for the tests |
| `docs/` | [The decisions](docs/adr/README.md), with their reasons |

Work happens on `dev` and reaches `main` by a pull request. [AGENTS.md](AGENTS.md) has the rules of the code, for people and for coding agents.

## Licence

[Mozilla Public License 2.0](LICENSE).
