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
   drafts or dated later are shown too, since the open post is often one. The generator is the one the user has installed.
   The app says what is missing, with the command to copy, and installs nothing itself, but for one thing: **in the App Store build, Install in the window installs the site's packages.** It runs the
   command that the window shows, through the script, and only when the user clicks it. Terminal can't do it there (see the trials). Programs
   such as Node are always the user's to install.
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

## The trial through the script (2026-12-29)

A small sandboxed app ran this repository's Astro site through a script in its Application Scripts folder:

- **The folder can be in the app's container.** The script installed the packages there, Astro served the site, and an edit by the app showed.
- **The script needs no list of paths.** It asks the user's shell for the PATH, and found the Node that nvm installs.
- **The app stops the server by closing the script's input.** The script then ends the generator's process group. The same happens when the app
  crashes, so nothing is left running. The app must keep the task and its pipes until the script ends, or it is refused.
- **A script that the app writes itself does not run.** macOS puts its files in quarantine, and `NSUserUnixTask` refuses those. An
  AppleScript in quarantine does run.

- **A script saved from a save panel does run**, with the entitlement for saving executable files
  (`com.apple.security.files.user-selected.executable`). The user saved one, and it had no quarantine mark.

So the App Store build keeps the preview's folder where the direct download has it, in the app's own data. Its runner works like this:

- The window asks for the script before anything else, and Show Script shows all of it, for the user and for App Review. A script saved
  under another name or in another folder is refused, with the reason.
- The app compares the saved script with its own text. When a new version of the app changes the text, the window asks for it again.
- The script finds the PATH and the Node version, since the app can't read those folders. The app reads which version the site asks for.
- The app may not listen on a port, so it can't ask the system for a free one. It takes a random port that nothing answers on.

The scheme `Omasiv Appstore` runs this build from Xcode with a fifth configuration, `Debug-AppStore` (it adds to the four of 0101): Debug,
with the App Store's sandbox and entitlements. The scheme archives with `Release-AppStore`. The debug build has Debug's bundle identifier, and its data is in its container.

**Terminal can't install the packages.** macOS guards the container of an app signed by a team, and Terminal got "Operation not permitted"
without a question. The first trial missed this, since its app had no team. In a second trial, with a signed app, the script could still read and
write there: it installed the packages and Astro served the site. So the
window has the Install button of point 1. The same signed app also ran `pnpm install` through it, and a command that fails, whose log it got.

## Consequences

- The app runs code from a repository. In the direct download, and through the script, that code can do what the user can.
- The folder can be large, with its packages. It goes when the site is removed from the device.
- The first preview of a site needs its packages installed in that folder: from the terminal, or with Install in the App Store build.
- Packages can bring code that runs when they are installed. The user has already let the site's code run, and Install says so again.
- Closing the window during an install ends it. The next Install goes on with what is there.
- After a crash a server can be left running. A note beside the folder has its process and when it started, and the next preview of that
  site ends it.
- The user can read the script, and delete it. The preview then asks for it again.
- Revisit trigger: App Review refuses the script, or the system stops `NSUserUnixTask`.

## Alternatives considered

- **A pane beside the text**, as Pressroom had: no room beside the post's sidebar and fields.
- **Only the browser:** less to build, but it can't follow the open post or say what is missing. Open in Browser is there for who wants it.
- **Node or the generators in the app's bundle:** large, and a site's packages bring programs of their own, which the sandbox stops.
- **No live preview in the App Store build** (0101): those users would miss it for good.

## Verification

Core tests for each generator's command and for the folder, and shell tests of both runners with a small server in place of a generator.
The App Store runner also ran this repository's Astro site from a small sandboxed app, with the app quitting and crashing. The user
checks an Astro site: the first run with its packages missing, typing, a change of post, closing the window, and quitting.
