# 0268: main is the new app, with checks, releases and the site's deploy on GitHub

- Status: accepted
- Date: 2026-12-29
- Deciders: Siddharth Mittal (the force push, the Mac release, the site's deploy from main)
- Supersedes: none. The workflows of the earlier app (Pressroom's 0072) end with its code
- Related: 0001, 0095, 0101, 0106, 0158, 0267

## Context

`main` in Omasiv/app had the earlier app: Wails for the desktop, a mobile app and their web interface, 1,251 commits. The new app was built on
`dev`, which has no commit in common with it. The workflows on `main` build the earlier app, and `dev` had none.

## Decision

1. **`dev` replaces `main` by a force push, once.** The history of `main` is then the new app's alone. The earlier code stays on the branch
   `legacy` and in the tags `v0.0.1-beta.1` to `v0.0.1-beta.9`, with their releases. After this, `main` is not force-pushed again: work
   happens on `dev`, and gets to `main` by a pull request.
2. **`ci` checks every push to `main` and `dev`, and every pull request.** The core and its linter run on Linux, which also shows that the core
   needs no Mac. The packages' tests and unsigned builds for the Mac and iOS run on GitHub's image with Xcode 27. The site is built. GitHub's
   Macs are few and slow, so a push to `dev` leaves them out until its pull request, and they build only Apple silicon.
   A pull request that changes only `site/`, `docs/` and the documents in the root leaves them out too: neither is part of the apps.
   A push to `main` doesn't repeat the Mac job when it has exactly the files that passed in its pull request.
3. **A version tag on `main` makes a release of the direct download** (0101): the same checks, unless `ci` passed on `main` for that commit, then an archive with `Release-DeveloperID`, signed
   with the Developer ID, notarized, in a disk image with its checksum. It makes a draft, and a person publishes it. The notes are a file in
   `docs/release-notes/`, there before the tag. Started by hand, the workflow leaves out the checks and the release, to try the signing.
4. **Signing in a release is manual**, by a file of settings that the script writes. The project's automatic signing needs a developer's account.
   Two Developer ID profiles are secrets, for the app and its share extension, since iCloud and the app group need them.
5. **The site deploys when `site/` changes on `main`, and when a release is published.** The download page shows Linux and Windows only when the newest
   release has files for them.

## Consequences

- Clones of the old `main` must be made again.
- The earlier app looks for updates in the same releases. It installs only what has its own signature, which these releases don't have, so its
  users must download the new app themselves.
- Homebrew and Scoop stay at `v0.0.1-beta.9`, as the workflow that updated them is gone.
- App Store builds are archived and uploaded from Xcode, with the scheme `Omasiv Appstore`.
- Revisit trigger: the App Store builds are uploaded often enough to be worth a workflow.

## Alternatives considered

- **A joining commit with both histories as parents:** no force push, but the log and blame of the new app would carry 1,251 commits of code
  that is not in it.
- **A new repository:** it would lose the releases, the links and the stars.
- **The API key makes the profiles on the runner:** fewer secrets, but the key would need the right to change certificates and profiles.

## Verification

On 2026-12-29 the core's and the site's checks passed on GitHub before `main` was replaced. The Mac job did not run: GitHub had no free machine with
Xcode 27, twice. Its package tests and both app builds had passed on a Mac the same day, and the user chose to go on. The site was deployed by hand
once, since GitHub can't tell what changed between two histories without a common commit. The signing is checked by starting `release` by hand.
