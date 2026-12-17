# Documentation

Documentation for omasiv, a git-backed Markdown CMS for static sites: a Go core with native
Swift apps.

## Start here

- [Architecture decisions](adr/README.md): the decisions that shape the code, numbered in
  order. Start with [0001](adr/0001-go-core-native-swift-shells.md).
- [File over App](philosophy.md): the principle every decision follows as closely as it can, and
  what it means for data, formats, sync and secrets.
- [Old git layer review](design/old-gitsync-review.md): what the previous `core/gitsync`
  did, what to keep and what to drop. The basis for ADRs 0003 to 0009.

## Layout

- `adr/`: architecture decisions. Use [`adr/TEMPLATE.md`](adr/TEMPLATE.md) for a new one.
- `design/`: research, reviews and briefs. Each one is dated and records its context. They
  are not specifications; the ADRs are.
- `spikes/`: small, runnable experiments that answer one question each, with their output. Each
  has a README stating the question, the results and what is not covered.
- `guides/`: how-to documents for people using the app or its tools. Empty for now.
- `milestones/`: the plan for each milestone. Empty for now.

## How this is kept

- A decision that changes architecture, data format or a public interface gets an ADR
  before the code lands. A later ADR supersedes an earlier one; do not edit an accepted
  ADR's decision to change it, write a new one.
- Status is one of `proposed`, `accepted`, `superseded by NNNN`, `deprecated`.
- Facts in an ADR must cite their source: a file, a command or a measurement.
- Carried-over decisions cite the pressroom ADR they came from, so the old reasoning can be
  checked.

## Old project

The previous project is at `~/Projects/pressroom`. Its docs (`docs/adr`, `docs/design`,
`docs/foundation.md`) are the reference for decisions not yet restated here. Nothing is
copied from it unchanged; each carried-over decision is restated in its own ADR.
