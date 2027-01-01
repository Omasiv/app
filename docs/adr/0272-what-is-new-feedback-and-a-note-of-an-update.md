# 0272: The app shows what is new, helps the user write feedback, and tells the direct download of an update

- Status: accepted
- Date: 2026-12-30
- Deciders: user (chose the three options, accepted), Claude Code (proposed the details)
- Supersedes: none. It adds one network check to those that ADR 0003 and ADR 0169 allow
- Related: 0010 (the bridge), 0101 (store and direct builds), 0112 (device settings), 0158 (dependencies), 0268 and 0269 (releases);
  Pressroom ADR 0072 (its updater); the What's New of Pebbles for iOS, whose shape this takes

## Context

The beta has testers. They can't see in the app what a new build changed, how to report a problem, or, with the direct download, that
there is a newer one.

- **The app doesn't know its full version.** Apple's version field holds only `0.1.0`, so every beta of 0.1.0 looks the same.
  `scripts/release/version.sh` has the full version, but no build gets it.
- **The same tag makes all three apps** (ADR 0269). TestFlight and the App Store update their own apps. Nothing updates the direct
  download.
- **TestFlight takes feedback with a screenshot by itself.** The direct download has nothing like it.
- **There is no server**, and the privacy page says that the app sends us nothing.
- GitHub lists published releases without a sign-in, 60 requests an hour for one address. Drafts are not in the list.

## Decision

### The full version

1. A release build has its full version, such as `0.1.0-beta.3`, in `Info.plist` as `OmasivVersion`. The tag sets it, in `macos.sh` and in
   `ci_post_clone.sh`. Any other build has none. About shows it.
2. The core compares versions: `0.1.0-beta.3` is before `0.1.0-beta.10`, and both are before `0.1.0`.
3. **A build without a full version looks for no update and shows no sheet.** So a development build does neither.

### What's New

4. **What's New is not the release notes.** The notes are Markdown for GitHub and the website, and list everything. The app never shows them.
5. `WhatsNew.swift` has, for each version, one to three features written by hand: a symbol, a title of four words at most, and one plain sentence.
   Amended on 2027-01-01 by the user: one to five.
   A test holds these limits. A version that only fixes things needs none, and shows nothing.
6. After an update a sheet shows this version's features, once, with **Continue**. It counts as seen when it is on the screen. The device keeps
   the version in its settings, and doesn't sync it. Going back to an older version shows nothing.
7. A first install shows nothing. A device that already has sites but no version seen comes from an earlier beta, and gets this version's.
8. The sheet waits until the sites have loaded, and never covers the onboarding or an open post. A **What's New** page in About has every
   version, newest first, also in a development build.

### Feedback

9. **Send Feedback** in About opens a form: the message, and under it the details that go with it. They are the full version and build, the
   system and its version, the kind of device, and whether the app is the direct download or a store's.
10. The user then chooses **Email**, to me@webxsid.com, or **GitHub Issue**. The app opens a filled-in email or issue page, and the user
    sends it there. The form says that an issue is public.
11. **The app sends nothing itself.** It never adds names or addresses of sites, accounts, file names, text of the user's or error logs.
12. When no email app can open, the form says so and offers to copy the text. What is typed stays in the form until it is closed.

### A note of an update

13. Only the direct download looks for updates: a Mac build outside the sandbox (ADR 0101) that has a full version.
14. It asks GitHub for the list of releases when the app comes to the front, at most once in 24 hours. The request has no name, account or
    id of the user. A failed check is quiet.
15. A beta is told of newer betas and releases. A release is told only of releases. One without a disk image doesn't count.
16. A note at the top of the sites list names the version, with **Download**, which opens the disk image in the browser, and **Release Notes**,
    which opens its page. Dismissing it hides that version for good. The user installs it by hand.
17. **Check for updates** in About turns this off. It is on at first, and the privacy page says so.

### Where the code goes

18. `core/release` has the versions and the check, with tests against a local server. What's New is text and symbols for the screen, so it is in
    the shell.
19. The screens use what is there: the onboarding's `WelcomePoint` and `FilledPillLabel` for What's New, `formSheet` and `settingsForm` for
    feedback, and `StatusNote` with `pillStyle()` for the update, in the place that the sign-in note has.

The order is: the full version, What's New, feedback, the update. All four are for beta.3.

## Consequences

- Testers see what changed, and a report says which build it is about.
- The direct download makes one request a day that the user didn't ask for. GitHub sees the address it comes from.
- The privacy page gets two lines, the check and the emails that people send us. They go live with beta.3, not before.
- Each release with something new needs two texts: the notes, and the few features for the app.
- People on beta.2 are not told of beta.3, as beta.2 has no check.
- The email address is in the app. It changes with the owner, should Omasiv move to a company.
- Revisit trigger: people stay on old direct downloads. Then Sparkle can take the place of the note.

## Alternatives considered

- **The release notes in the app:** one text for both, and built first. But they are long lists in Markdown, not something to greet a user with.
- **Texts read from GitHub:** they could be corrected after a release, but need a connection just after an update.
- **Feedback to a server of ours:** the easiest to send, but there is no server, and we would keep what people write.
- **Only TestFlight's feedback:** no work, but the direct download has none.
- **Sparkle, which installs updates itself:** a better update, with a dependency, a signing key to keep safe and a new release step. It can
  come later.
- **An update note in the store builds too:** TestFlight and the App Store do this, and a version can be on GitHub before Apple has it.
- **Asking Apple whether this is TestFlight:** developers report that the check fails on the Mac. The full version says that it is a beta.

## Verification

- `core/release`: the order of versions, what counts as an update, and no answer.
- OmasivUI: when the sheet is due (first install, an update, an older version, an open post), the features' length and symbols, the feedback text holding only the listed details, and the 24 hours.
- The release scripts: the built app has the tag's full version.
- By the user, on a device: the sheet after a real update, and an email and an issue that open filled in.
