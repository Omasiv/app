# 0031: Live preview by running the site's own generator

- Status: proposed (2026-11-19)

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
- **A preview workspace, written by core.** The clone has no worktree, so core writes the site's files at the last synced revision into `<dataDir>/preview/<siteID>/` (kept between runs, so `node_modules` and the generator's cache survive). Unsaved text from the editor is written over the entry's file (debounced) and the generator's own watcher rebuilds. Files left out of the partial clone (over `blobLimit`) are not in the workspace; the page shows without them. Hugo modules and themes that are git submodules are not in the clone either; the generator's error is shown (`failed`).
- **Entry to page.** The URL shown for an entry is the preview address plus its page address (ADR 0029). An entry with no rule opens the site's front page and says why.
- **States.** `unavailable` (no runner, or unknown generator), `missing` (a list of needs with hints), `starting`, `ready` (URL), `failed` (the log tail). `PreviewStatus(siteID)` is polled like the external link check; `StartPreview(siteID)`, `StopPreview(siteID)` and `UpdatePreview(siteID, ref, text)` are the actions. One preview per site; starting a second site's preview stops none. Leaving the entry does not stop it; closing the site, quitting or sleeping does.
- **The CTA.** `missing` shows what is needed, a button that copies the install command, one that opens the install page, and "Check again". It does not run the command.
- **Safety.** Bound to 127.0.0.1 only, a free port chosen per run; the shell kills the process tree when the app exits. The workspace holds a copy of the site (private repositories included) in the data folder, no more exposed than the clone.
- **Components.** `PreviewFrame` (the page in a frame, with reload and open in browser) and `PreviewMissing` (what is missing and the actions), presentational, in the editor's feature folder. Wiring them into the entry screen is the later integration phase.

## Left out

Installing anything; starting a database or other services a site needs; Hugo modules and submodule themes; building for production; per-entry draft previews of an unsaved *new* entry that has no file yet (it is written to the workspace like any other, but its address is a guess); a preview on mobile.

## Open questions

1. Should the preview also render the *published* version of other entries, or the working copy only? Proposed: working copy at the last synced revision plus the unsaved text of the entry being edited. Drafts of other entries are not shown.
2. Port and process lifetime: one process per site kept alive while the site is open (proposed), versus start on demand and stop after a few minutes idle.
3. Is `npx` acceptable for Astro and Eleventy (it can download a package), or should `node_modules` be required and the command run from it? Proposed: require it, so nothing is fetched without the user's install step.

## Consequences

- The desktop gains a process runner and the first place core hands work to a shell with a long-lived result; the same interface serves any later task that needs a process.
- The workspace can be large; it is deleted when the site is removed from the device.
- A site that needs more than its generator to build shows `failed` with the log; the preview is best effort.
