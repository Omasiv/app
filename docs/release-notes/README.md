# Release notes

Each release has one file here, named after its tag: `docs/release-notes/<tag>.md`
(for example `v0.1.0.md`). Write it before you push the tag.

The release workflow fails in its first job if the file is missing or empty. It uses
the file as the body of the draft release, unchanged, and adds a short **Build status**
section at the end (signing, Linux format, update signatures), which it writes itself.

Write for people who use the app: what changed, what to know before updating, and
anything that needs action. Keep it short.
