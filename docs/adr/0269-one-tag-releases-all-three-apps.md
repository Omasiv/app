# 0269: One version tag releases all three apps: the stores' from Xcode Cloud, the direct download from GitHub

- Status: accepted
- Date: 2026-12-29
- Deciders: Siddharth Mittal (one shared tag, Xcode Cloud for the store apps, GitHub for the direct download, France left out)
- Supersedes: in 0268, that App Store builds are archived and uploaded from Xcode by hand
- Related: 0003, 0101, 0158, 0267, 0268

## Context

Omasiv ships as three apps from one project: the Mac's direct download, the Mac App Store's app and the iOS app. Only the direct download has a
workflow (0268).

- Apple's build service, Xcode Cloud, comes with the developer membership: 25 hours of machine time a month. It signs for the App Store by itself
  and uploads to App Store Connect.
- GitHub's Macs are free for this public repository, but few and slow. A job has waited 15 minutes for one and been given up.
- The Go core is not in the repository. Built for all five targets it is 559 MB, and each of its three libraries is over GitHub's limit of
  100 MB for a file. So each service must build it.
- The project's version is fixed: 1.0, build 1.
- Both store apps have the bundle identifier `com.omasiv.app` (0101), so they can be one app in App Store Connect.

## Decision

1. **One tag on `main` releases all three apps with one version.** The tags stay those of 0268:

   | Tag | Store apps | Direct download |
   |---|---|---|
   | `vX.Y.Z-beta.N` | TestFlight | draft of a GitHub prerelease |
   | `vX.Y.Z` | App Store Connect, ready to submit | draft of a GitHub release |

2. **Xcode Cloud builds the store apps.** One workflow starts only on tags that begin with `v`. It has two archive actions, iOS and macOS, both with
   the scheme `Omasiv Appstore`, and they run side by side. It runs no tests.
3. **GitHub builds the direct download**, as 0268 says.
4. **A person makes every release public.** They submit to App Review and publish the GitHub draft. No workflow does either.
5. **A tag goes only on a commit whose `ci` has passed on `main`.** Xcode Cloud does not wait for GitHub's checks, so this is a rule for the person who
   tags. The steps are in `docs/release-notes/README.md`.
6. **The version comes from the tag.** Xcode Cloud's script checks the tag with `scripts/release/version.sh` and writes `X.Y.Z` in its copy of the
   project. A tag of another form fails the build. Nothing is committed: the project stays at 1.0 for development. The build number is each
   service's own counter, so the store apps and the direct download can have different build numbers for one version.
7. **Each service builds the core from the tagged source, for its own targets only.** On Xcode Cloud, `apple/ci_scripts/ci_post_clone.sh` installs the
   Go that `core/go.mod` asks for and gomobile, then runs `scripts/build-core-xcframework.sh`: `ios/arm64` for iOS, `macos` for the Mac, which keeps
   Intel. The compiles take turns there too, as on GitHub, since Apple's documentation that we found gives no memory size.
8. **No secret of ours is on Xcode Cloud.** Apple signs there. The Developer ID certificate and the API key stay on GitHub.
9. **The App Store leaves France out for now**, so the app declares that it uses no encryption that needs papers (`ITSAppUsesNonExemptEncryption` is
   false). The core has Go's own TLS, not Apple's. For that, Apple asks for a French declaration when an app is sold in France. To add France:
   first the declaration to ANSSI, then the key becomes true, with the code Apple gives.

### What the user sets up

These need the account, and can't be in the repository:

1. The app in App Store Connect, with iOS and macOS, and France not among its countries.
2. Xcode Cloud's access to `Omasiv/app` on GitHub.
3. The workflow of point 2, made in Xcode or App Store Connect.
4. A group of testers in TestFlight.

## Consequences

- One version to talk about, in both stores and on the website.
- A fix for one app gives all three a new version. An app can skip one: its build is then not submitted, or its draft not published.
- After `X.Y.Z` is approved in the App Store, no more builds of `X.Y.Z` can be uploaded: the next beta needs a higher version.
- App Review takes its own time, so the store apps can come out after the direct download.
- The workflow's settings are at Apple, not in git. This ADR is the record of what they should be.
- A release is estimated to use 25 to 30 minutes of the 25 hours, and all three builds to be there about 20 minutes after the tag, if GitHub has a
  free Mac.
- The first upload may be refused for things the project lacks today. To settle first:
  whether an iOS archive accepts `Omasiv-AppStore.entitlements`, which has the Mac sandbox's keys.
- Revisit trigger: an app needs its own schedule for more than one release, the core does not fit in the memory of Apple's machines, or the
  releases use more than 20 of the 25 hours in a month.

## Alternatives considered

- **A tag for each app:** separate schedules, but three histories of versions to follow, and support must ask which one.
- **TestFlight on every merge to `main`:** testers always have the newest build, but it uses the most hours and sends out unfinished work.
- **The direct download on Xcode Cloud too:** it can notarize Mac apps. But signing and notarizing already work on GitHub, where the download is
  published, and Apple's result would have to be brought there.
- **The store apps on GitHub:** more secrets, and two more jobs for the same few Macs.
- **The built core in the repository:** over the file limit, about 153 MB compressed for each copy, and it can differ from the source without a sign.
- **GitHub builds the core once and shares it:** a few minutes less for each app, but the store builds would wait for GitHub's Macs. It is the way out
  if Apple's machines can't build the core.

## Verification

None yet. In this order, by 2027-01-31:

1. On a Mac: the script with the variables Xcode Cloud sets, in a clean clone, then an unsigned archive for iOS and for the Mac with the tag's
   version in the app and its extensions.
2. The signing trial on GitHub passes to its end (0268).
3. The first beta tag: both store apps reach TestFlight, the draft has the disk image, and all three show the same version. The time and the hours
   used are written here.
