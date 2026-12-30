# Release notes

One file for each release, `vX.Y.Z.md` or `vX.Y.Z-beta.N.md`, on `main` before the tag is pushed. The release workflow puts it in
the draft release (ADR 0268). The website's changelog shows only the lines that start with `-`, so write each change as one.

The app's What's New is separate: one to three features for a version, written by hand in
`apple/Packages/OmasivUI/Sources/OmasivUI/App/WhatsNew.swift` before the tag (ADR 0272). A version that only fixes things needs none.

## Making a release

One tag releases all three apps (ADR 0269).

1. Merge `dev` to `main` by a pull request, with the notes for this version. A version that the App Store has approved can't be used again.
2. Wait until `ci` has passed on `main` for that commit. Xcode Cloud doesn't check this.
3. Tag that commit and push the tag: `git tag v0.1.0-beta.1 <commit> && git push origin v0.1.0-beta.1`.
4. GitHub makes a draft release with the disk image. Read it and publish it.
5. Xcode Cloud uploads the iOS app and the Mac App Store app to App Store Connect. A beta goes to the testers in TestFlight. For a release, choose the
   builds there and submit them to App Review.
