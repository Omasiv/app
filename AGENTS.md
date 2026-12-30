# AGENTS.md

Instructions for any coding agent (Claude Code, Codex, Copilot, Gemini, etc.) working in this repo. Humans: this is a good orientation too.

## 1. Before you start: read the handoff

1. Read `.handoff/README.md` (the protocol) and the **newest** file in `.handoff/` (highest number). It says where the last session stopped, what's in flight and what to do next.
2. Run its "Verify" commands before changing anything.
3. If the handoff and the code disagree, trust the code, and say so in your own handoff.
4. `.handoff/` is gitignored on purpose. Never commit it, never move its contents into tracked files unless asked.

## 2. What this project is

`omasiv` (Finnish *oma* + *sivu*, "my page") is a git-backed Markdown CMS for static sites, with a Go core and native Swift shells. There is no backend server: the core talks git directly to GitHub, GitLab, Bitbucket or any git host. The core also covers the Library (notes, scratchpad, saved items, maps), the Reader (feeds and their repository), publishing, deploy providers and sign-ins.

Start with `docs/README.md`. Read `docs/philosophy.md` ("File over App"): every decision follows it as closely as it can. `docs/adr/README.md` indexes the durable decisions; the newest one is the place to find out what is current.

## 3. Layout

| Path | Rule |
|---|---|
| `core/` | All logic. Go module `github.com/Omasiv/app/core`, joined to the root `go.work`. **No cgo, no OS-specific code, no UI.** Build tags `nodynamic,wasm2go` on every Go command (ADR 0058; `core/media/codec_tags.go` guards them) |
| `core/api/` | The public surface for the shells. JSON-serialisable types, basic types only at the bridge (ADR 0010) |
| `core/bridge/` | The functions the Swift shell calls. Each returns a `Reply{Code, Message, Path, Ref, Draft, DetailJSON, Value}`; structured values cross as JSON strings. Errors map to wire codes in `reply.go` |
| `core/wire/` | Wire shapes, generated to Swift by `core/cmd/gen-swift`. Maps and pointers are not allowed in wire types |
| `core/repo/` | The git layer: worktree-less, partial clone, commits built as trees, `Push` and `PushWithRetry` (ADR 0003) |
| `core/account/` | Account slots: a named repository under the data directory, with its setting file (never a token) and its remote attach, set, unlink and remove |
| `core/library/`, `core/notes/`, `core/clip/` | Library content, Markdown notes with YAML frontmatter, and article and Hacker News clipping |
| `core/reader/` | Feeds, OPML subscriptions, refresh, scheduling and discovery. Device state (items, read marks, fetches) stays on the device |
| `core/subscriptions/` | The Reader's subscriptions in its repository: reads at the branch tip, one commit per change (ADR 0077), sync (ADR 0078) and one-off OPML import (ADR 0079) |
| `core/filesync/` | The shared sync of a repository of whole-file records: per-file three-way compare, clashes resolved by side, writes held for the sync. The library and the Reader both use it (ADR 0075, 0078) |
| `core/maps/`, `core/overview/`, `core/search/`, `core/sitecopy/` | Maps, site overview, search and site copy |
| `core/internal/testgit` | In-process smart-HTTP git server for tests; `core/internal/fakepds` is an in-process atproto PDS |
| `core/cmd/gen-swift` | Generates Swift from `core/wire`; `pnpm core:gen` regenerates `apple/Packages/OmasivKit/Sources/OmasivKit/Generated/Models.swift` |
| `apple/` | Native Swift shell: the Xcode project, the app target in `apple/MyApp/`, and the packages in `apple/Packages/`; see section 6 |
| `docs/` | Philosophy, ADRs, design notes, guides and milestone plans |
| `spec/`, `site/`, `brand/` | The schema and fixture sites, the Astro site, and the brand pack |

## 4. Commands

Run from the repo root unless noted.

```sh
pnpm core:build          # go build ./... with CGO_ENABLED=0
pnpm core:vet            # go vet ./...
pnpm core:test           # go test ./... (all packages must pass)
pnpm core:format:check   # gofmt -l must print nothing
pnpm core:gen            # regenerate Swift from core/wire
pnpm core:gen:check      # fail if the generated Swift is stale
pnpm test                # core:vet + core:test
pnpm check               # format check + tests + site build
pnpm core:lint           # golangci-lint inside core/ (go.work points there); must report 0 issues
cd core && go mod tidy -diff                              # the module files must already be tidy
swiftc -parse apple/Packages/OmasivKit/Sources/OmasivKit/Generated/Models.swift   # the generated Swift must parse
```

Before a change is called done, run the full set: `pnpm core:gen`, `pnpm core:gen:check`, the `swiftc -parse` check, `pnpm core:format:check`, `pnpm core:vet`, the lint, `go mod tidy -diff`, `pnpm core:build` and `pnpm core:test`. Report the real results.

Toolchain: Go 1.26.1 (see `go.work`), pnpm, golangci-lint, Xcode for the Swift shell.

## 5. Hard rules

1. **Keep `core/` cgo-free and OS-free.** Anything that needs the OS becomes an interface in core, implemented by the shell (ADR 0011).
2. **Git is the sync layer** (ADR 0003). Work is written as local commits, and the network is touched only by an explicit sync or push, or by the incoming check, which lists the remote's refs to see whether another device sent changes and fetches nothing (ADR 0169). Always fetch and compare before pushing; don't rely on push errors.
3. **Worktree-less git.** Read from the object database and write commits by building trees. Don't add code paths that need a checked-out worktree.
4. **Never mangle user files.** Edits to user content change only what they must. Unchanged files stay byte-identical, with a golden test for each format change.
5. **Secrets stay in the shell.** The core never stores tokens, keys, app secrets or sessions; the shell keeps them in its own secret store (ADR 0011). Each call receives what it needs from the shell (the bridge takes username and token per call). Never write them to git config, logs, fixtures or test output. Never commit `.p8`, `.env` or `Brand/`.
6. **No network in unit tests.** Use `core/internal/testgit` and `core/internal/fakepds`, or an `httptest` server. Real-host tests are opt-in behind environment variables.
7. **Bridge changes** touch `core/bridge`, `core/wire`, the regenerated Swift (`pnpm core:gen`) and the reply codes in `reply.go` together. A new wire type needs `gen-swift` to accept it.
8. **Dependencies are pinned** and must be licence-compatible with MPL-2.0 (ADR 0158); no GPL or AGPL dependencies. Ask before adding anything large.
9. **Decisions go in ADRs.** A change to architecture, data format, a public interface or a sync rule gets an ADR in `docs/adr/` before the code lands. Use `docs/adr/TEMPLATE.md`, take the next number, and add a row to `docs/adr/README.md`. A later ADR supersedes an earlier one; don't rewrite an accepted decision.
10. **UI is last.** The core comes first: a feature is finished in core, with tests, before any shell screen is built for it.

## 6. Commits, branches and what you may touch

- Work on `dev`. Never touch `main`. Never force-push.
- Commit only when the user says "commit this" or "commit". Stage by explicit path, never `git add -A`.
- `apple/apple.xcodeproj/`, `apple/MyApp/`, `apple/Omasiv-Info.plist` and `go.work.sum` are not secrets and belong with the code: commit them with the change that needs them, staged by path like any other file.
- Push only when asked.
- Subjects are Conventional Commits, scoped, imperative: `feat(reader): subscriptions live in the Reader repository (ADR 0077)`. Name the ADR in the subject when there is one.
- "Build X" or "start on X" means: build it, run the checks, write the ADR and its index row, and leave the work uncommitted for the user to review.
- If a `git commit` is refused by the auto-mode check, don't route around it with another tool or a script.
- Destructive `xcodebuild` subcommands (`clean`, archive export with a signing change) are blocked by a hook in this repo.

## 7. Conventions

- Go: `gofmt` clean, `go vet` clean, errors wrapped with `%w`, table-driven tests, no global state in core (pass dependencies in). The one exception is package-level locks that serialise writes (`writeMu` in `core/library` and `core/subscriptions`).
- Writes to a repository go through its write lock for the whole read, check and commit.
- Scratch files go in `/private/tmp/claude-501/s/074954090540/scratchpad`, not `/tmp`. Transient logs use `$TMPDIR`, removed after use.
- On macOS, in-place edits use `perl -pi -e` or `python3`; `sed -i` without an empty suffix fails.
- In zsh, quote globs such as `--include='*.go'`.

### UI: reuse first, no new chrome

This is a hard rule. It has been broken many times, and each time the user had to point it out. **Before writing any SwiftUI**, name the screen that already does the same job, open it, and use its component. If it is private, make it shared; don't copy it. If nothing fits, stop and ask before inventing a look.

| For | Use | Never |
|---|---|---|
| Sync or refresh in a bar | `SyncMenu` with `SyncGlance`, its symbol still, and `syncBubble` on the page, on every device | a `ProgressView` in place of a symbol, or a turning symbol: a bar draws a menu's label still, on the Mac too |
| Refresh (reads again, sends nothing) | `arrow.clockwise`, and `.refreshable` on the list for touch | the two sync arrows, or a button with no pull to refresh |
| Work over a list or page | `syncBubble` or `WorkBubble` | a new overlay, or a row that pushes content |
| Main action in a bar | `BarActionLabel` with `prominentActionStyle()` | words in the Duo's rail |
| Buttons | `pillStyle()`, `prominentPillStyle()`, `rowActionStyle()`; `role: .destructive` for discard, delete, remove, sign out | `.bordered`, `.glass`, a destructive action in the accent colour |
| Several buttons in a row | `WrappingButtons`, `RowWithActions` | an `HStack` that squeezes them |
| A pill in a form's row | words only: `Button("Check Again")` | `systemImage:`; on iOS the pill shrinks to the symbol and stretches tall |
| Choosing a mode | `PillSegments` | `.pickerStyle(.segmented)` |
| Forms | `settingsForm()` with `listRowBackground(Palette.sunk)` | the system's grey rows |
| A form's side margin | `registryLayout` or `marginBesidePanel`: space around the form | `contentMargins` on a form: cards go square or under the Duo's rail |
| Sheets | `formSheet(...)`: the system's background, whole (ADR 0275, 0276); `Palette.card` for a box of our own in it; `sheetPage()` for an editor that covers the screen | `Palette.page` painted by hand: use `pageBackground()`, which leaves a sheet's glass clear |
| Messages | `StatusNote` | coloured text of its own |
| Open Duo | `paneSplit`, `ListPanel`, `PanelTitle`, the layout registry; a panel's buttons are in the rail; one back button | details over both panes, a second +, content on the crease |
| A question with no button to point to | `.alert` | `.confirmationDialog`, which floats as a popover |

Before saying a UI change is done:

1. Read every added line of the diff that has a `Button`, `ProgressView`, `background`, `overlay`, a `*Style(` or a new `View`, and check it against this table.
2. Check that nothing on the page moves when a state changes: working, done, failed, empty.
3. Check the iPhone, the iPad, the Mac, and the Duo closed, half open and flat, by reading the code for each.
4. Say in the report which existing component each new piece of UI uses.

## 8. Ending a session

Write a new handoff before you stop, following `.handoff/README.md`: what you did, what's verified (commands and results), what's broken or half-done, decisions made, and the next 1–3 concrete steps. If you made a lasting decision, also record it in `docs/` (an ADR), because `.handoff/` isn't committed.
