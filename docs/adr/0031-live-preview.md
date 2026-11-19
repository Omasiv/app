# 0031: Live preview by running the site's own generator

- Status: accepted (2026-11-19)

## Context

Build list item 11 (`docs/plan.md` section 11). Rendering Markdown in the editor with our own CSS is a guess: a site's real styling comes from templates and several stylesheets in several places. The decision (2026-11-19) is to run the site's own generator locally and show its pages. If the generator or a dependency is missing, the preview says what is missing and offers a way to fix it. The app never installs anything silently.

Constraints that shape it: core has no OS-specific code (hard rule 1) and no checked-out worktree (hard rule 3), yet a generator needs real files and a process. Phones cannot run one.

## Decision

- **Core describes, the shell runs.** Core defines a `PreviewRunner` interface; the desktop implements it. Core never starts a process. A shell with no runner (mobile) reports the preview as `unavailable`.

  ```go
  // PreviewRunner starts and stops a generator process. Implemented by the shell.
  type PreviewRunner interface {
      // Missing reports which of the needs are not available in dir (a program
      // not on the PATH, a folder not there).
      Missing(ctx context.Context, dir string, needs []PreviewNeed) ([]PreviewNeed, error)
      // Start runs argv in dir and returns when the server answers (or fails).
      // The shell binds 127.0.0.1 on a free port and passes it to the command.
      Start(ctx context.Context, dir string, argv []string, port int) (PreviewProcess, error)
  }
  type PreviewProcess interface {
      URL() string            // http://127.0.0.1:PORT
      Wait() <-chan error     // closed with the exit error when the process ends
      Stop() error            // kills it and its children
      Log() string            // the tail of its output, for "failed"
  }
  ```

- **A command table per generator, in core.** Hugo: `hugo server`. Zola: `zola serve`. Jekyll: `bundle exec jekyll serve --livereload`. Astro: `npx astro dev`. Eleventy: `npx @11ty/eleventy --serve`. Each lists its `PreviewNeed`s: the program (`hugo`, `zola`, `ruby` and `bundle`, `node`), and for Jekyll, Astro and Eleventy the installed packages (`Gemfile.lock` satisfied, `node_modules`). Every need has an install hint: a command to copy and a page to open. An unrecognised generator is `unavailable`.
- **A preview workspace, written by core.** The clone has no worktree, so core writes the site's files at the last synced revision into `<dataDir>/preview/<siteID>/` (kept between runs, so `node_modules` and the generator's cache survive). Unsaved text from the editor is written over the entry's file (debounced) and the generator's own watcher rebuilds. The partial clone leaves out some things the generator may need: files over `blobLimit`, and themes that are git submodules (Hugo modules are fetched by the generator itself and need Go and git on the machine). None of that is hidden; see the next point.
- **Limits are shown, and the user decides.** Core knows what the workspace lacks (files left out of the clone, submodule paths in `.gitmodules`). `PreviewStatus` carries them as `limits`, in plain words ("3 images over 1 MB are not on this device; the preview will show them broken"), and the preview shows them next to the page with a button, "Get the complete site". That asks once, says what will be downloaded and its size where known, and then fetches every file left out (and the submodules where the host allows it) and rebuilds the workspace. Nothing is fetched without that click. Fetched files stay in the clone, so the limit does not come back for them. If it still cannot be complete (a private submodule the account cannot read), the reason is listed and the preview stays best effort.
- **Entry to page.** The URL shown for an entry is the preview address plus its page address (ADR 0029). An entry with no rule opens the site's front page and says why.
- **States.** `unavailable` (no runner, or unknown generator), `missing` (a list of needs with hints), `starting`, `ready` (URL), `failed` (the log tail); `ready` and `failed` also carry the `limits`. `PreviewStatus(siteID)` is polled like the external link check; `StartPreview(siteID)`, `StopPreview(siteID)` and `UpdatePreview(siteID, ref, text)` are the actions. One preview per site; starting a second site's preview stops none. Leaving the entry does not stop it; closing the site, quitting or sleeping does.
- **The CTA.** `missing` shows what is needed, a button that copies the install command, one that opens the install page, and "Check again". It does not run the command.
- **Safety.** Bound to 127.0.0.1 only, a free port chosen per run; the shell kills the process tree when the app exits. The workspace holds a copy of the site (private repositories included) in the data folder, no more exposed than the clone.
- **Components.** `PreviewFrame` (the page in a frame, with reload and open in browser), `PreviewMissing` (what is missing and the actions) and `PreviewLimits` (what the workspace lacks, with "Get the complete site"), presentational, in the editor's feature folder. Wiring them into the entry screen is the later integration phase.

## As built

- Core: `core/api/preview*.go` (command table, `PreviewRunner`, workspace sync with a manifest so only files it wrote are ever removed, `StartPreview`, `PreviewStatus`, `StopPreview`, `StopPreviews`, `UpdatePreview`, `PreviewPage`, `GetCompleteSite`). Removing a site stops its preview and deletes its workspace.
- Desktop: `desktop/platform/preview.go` runs the process in its own process group (ended with its children), finds programs with the PATH of the user's login shell (a desktop app is started with a minimal one), and kills everything on quit (`OnShutdown`).
- Eleventy's development server has no host option on the command line, so it listens on the network, not only on this computer. The status carries that as a `network` limit; nothing is done about it yet.
- Components in `ui/editor/src/livepreview/`: `LivePreview` (one component for every state), `PreviewFrame`, `PreviewMissing`, `PreviewLimits`.

## Left out

Installing anything; starting a database or other services a site needs; Fetching a submodule the account cannot read; building for production; per-entry draft previews of an unsaved *new* entry that has no file yet (it is written to the workspace like any other, but its address is a guess); a preview on mobile.

## Decided with the proposal (2026-11-19)

1. The preview shows the working copy at the last synced revision plus the unsaved text of the entry being edited. Drafts of other entries are not shown.
2. One process per site, kept alive while the site is open.
3. `node_modules` is required; the preview never uses `npx` to fetch a package.
4. Limits are surfaced, and fetching the complete site is the user's choice (above).

## Consequences

- The desktop gains a process runner and the first place core hands work to a shell with a long-lived result; the same interface serves any later task that needs a process.
- Core needs a way to fetch the files the partial clone left out (`gitsync`), which the large-file and history views already do one file at a time.
- The workspace can be large; it is deleted when the site is removed from the device.
- A site that needs more than its generator to build shows `failed` with the log; the preview is best effort.
