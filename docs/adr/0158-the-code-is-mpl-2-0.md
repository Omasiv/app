# 0158: The code is licensed MPL-2.0

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0011, 0106

## Context

The repository had no licence. `AGENTS.md` and ADR 0106 assumed AGPL-3.0-or-later, but nothing was decided (the user,
2026-12-19), and nothing has been pushed.

The app is to be distributed on the App Store, and paid add-ons or a patron tier may come later.

- The FSF holds that the GPL family conflicts with the App Store's terms of use. VLC was removed from the App Store in 2011 over this.
- Under AGPL, closed paid add-ons that use contributors' code would need a CLA from every contributor.
- Every commit so far is by one author, so the licence can be chosen freely.
- All 75 Go modules in the graph were checked on 2026-12-21. The 32 built into the app are MIT, Apache-2.0 or BSD, except
  `filepath-securejoin`, which is BSD-3 and MPL-2.0 file by file. One test-only module is MPL-2.0. None is GPL, LGPL or AGPL.
- The Swift packages under `apple/Packages` are all local and the project has no remote packages (checked 2026-12-21).
  The only third-party code on the Swift side is in `OmasivCore.xcframework`: gomobile's bridge headers and the Go
  runtime and standard library, all BSD-3 (The Go Authors).

## Decision

The code in this repository is licensed under the Mozilla Public License 2.0. The full text is in `LICENSE` at the root.

Rules:
- Paid or closed add-ons live in separate files, in a separate package or private repository, and contain no MPL code.
  They extend the open code through interfaces it defines (as ADR 0011 does for the shells). The public build works without them.
- Code copied from an MPL file stays MPL, wherever it is moved.
- Builds that are distributed, including the App Store build, tell users where to get the source, for example in About.
- Dependencies must be compatible with MPL-2.0 and with distribution on the App Store. GPL and AGPL dependencies are not accepted.

## Consequences

- The App Store build and closed paid add-ons need no CLA or exception.
- Anyone who changes MPL files and distributes them must publish those files. New files of their own can stay closed, and
  others may also ship builds, so the name and brand need protecting separately (a trademark, not the licence).
- There is no network clause: hosted services built on the code have no obligation to publish their source.
- `AGENTS.md` names MPL-2.0 in its dependency rule. ADR 0106's note on go-git compatibility is read against this ADR.
- Revisit trigger: before the first push, if the user changes their mind; after it, only for new code, since released code keeps its licence.

## Alternatives considered

- **AGPL-3.0-or-later with an App Store exception and a CLA**: strongest copyleft, but App Store distribution is unclear for
  anyone else, and contributors would have to sign a CLA.
- **Apache-2.0**: works too, with a patent grant, but changes to the code can be kept closed by anyone.

## Verification

- `LICENSE` is the unmodified MPL-2.0 text (SHA-256 `1f256ecad192880510e84ad60474eab7589218784b9a50bc7ceee34c2b91f1d5`).
- Go modules: checked 2026-12-21, see Context.
- Swift packages: checked 2026-12-21, see Context.
- MIT, BSD and Apache require their notices in the distributed app: an acknowledgements page in About.
