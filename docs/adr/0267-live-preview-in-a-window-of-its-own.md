# 0267: Live preview runs the site's own generator and shows it in a window of its own

- Status: accepted
- Date: 2026-12-29
- Deciders: Siddharth Mittal (the window, and both Mac builds with the direct download first)
- Supersedes: in 0101, that the App Store build has no live preview; in 0236, point 8, that the Mac has one window
- Corrects: the context of 0100
- Related: 0011, 0100, 0101, 0179, 0211, 0236, 0263, Pressroom's 0031

## Context

The Preview in a post's bar shows its Markdown in our own style. Only the site's generator can show the page as the site has it.
Pressroom ran the generator and showed the page in a pane beside the text. Here the post's page has no room for a pane.

ADR 0100 says that a sandboxed app can run only what is in its own bundle. That is not so. Tests on macOS with small sandboxed apps, on
2026-12-29:

| Way | Node starts | A program written there by Node runs |
|---|---|---|
| Sandboxed | no, it can't be read | not reached |
| Sandboxed, with an entitlement to read Node's folder | yes, and it can listen on 127.0.0.1 | no: `EPERM`, the file is in quarantine |
| `NSUserUnixTask`, a script in the app's Application Scripts folder | yes, with the user's own PATH | yes |

A generator such as Astro needs programs that its packages bring, such as esbuild. So access to Node's folder is not enough. The third way
is Apple's own: the system runs the script outside the sandbox, and the app can't write to that folder, so the user puts the script there.

## Decision

1. **The site's own generator makes the preview:** Astro, Eleventy, Hugo, Jekyll or Zola, with Pressroom's table of commands. Posts marked as
   drafts or dated later are shown too, since the open post is often one. The generator is the one the user has installed. The app installs nothing: it says what is missing, with the command to copy.
2. **The core prepares, the shell runs** (ADR 0011). The core finds the generator, writes the site's files to a folder of the preview's own,
   and gives the command, what it needs and what the folder lacks. It is one call, `PreviewPrepare`, made at the start and again after
   each save. The shell has one interface for running it, with two versions:
   - **Direct download, first:** it starts the generator itself, with the PATH of the user's terminal and the Node version the site asks for.
   - **App Store, second:** it runs the same command through a script that the user saves once, from a save panel that opens in the right
     folder. Until then the window explains this and has the button.
3. **The folder has the published site and the open post's draft over it.** A post is saved to its draft as it is typed (ADR 0179), so after
   each save the core writes what changed, with the draft's pictures, and the generator's own watcher shows it. Other drafts are not in it.
   Only files that differ are written, and only files the core wrote are removed, so installed packages stay.
4. **It has a window of its own on the Mac, and only one.** It follows the post that is open in the main window. Its bar has Reload, the width
   (Phone, Tablet, Full) and Open in Browser. It also shows a missing program, the start, and the end of the log after a failure. It shares the
   main window's `AppModel`, so the reason for one window in 0236 still holds for everything else.
5. **It opens from the post:** Site Preview in the ⋯ menu and in the Post menu. The bar's Preview stays as it is. A single file of the site
   (ADR 0248) can be previewed too; it has no page address, so the front page is shown.
6. **The first preview of a site asks**, since it runs the code in that site's repository on the Mac. The answer is kept on the device: it is
   that the site's preview folder exists.
7. **The server ends** when the window closes, the app quits, the site is removed, or a post of another site is opened. It listens on 127.0.0.1
   only. Eleventy can't be told to, and the window says so.
8. **What the folder lacks is said**: submodules and symbolic links. No file is too large for it, as in Pressroom: a clone has every file
   (ADR 0106).
9. **The iPhone and the iPad have no live preview.** They can't run a generator.

## Order of the work

1. The core: generators and commands, the folder, the plan, and the bridge, with tests.
2. The direct download's runner, then the window.
3. Before the App Store's part: a real Astro site run through the script. That test decides where the folder is, since macOS may ask before
   another program reads an app's container.
4. The App Store's runner and its setup.

## Consequences

- The app runs code from a repository. In the direct download, and through the script, that code can do what the user can.
- The folder can be large, with its packages. It goes when the site is removed from the device.
- The first preview of a site needs its packages installed in that folder, from the terminal.
- After a crash a server can be left running. A note beside the folder has its process and when it started, and the next preview of that
  site ends it.
- Until the App Store's part is built, that build has no Site Preview command.
- Revisit trigger: App Review refuses the script, or the system stops `NSUserUnixTask`.

## Alternatives considered

- **A pane beside the text**, as Pressroom had: no room beside the post's sidebar and fields.
- **Only the browser:** less to build, but it can't follow the open post or say what is missing. Open in Browser is there for who wants it.
- **Node or the generators in the app's bundle:** large, and a site's packages bring programs of their own, which the sandbox stops.
- **No live preview in the App Store build** (0101): those users would miss it for good.

## Verification

Core tests for each generator's command and for the folder, and shell tests of the runner with a small server in place of a generator. The user
checks an Astro site: the first run with its packages missing, typing, a change of post, closing the window, and quitting.
