# 0012: Tests run against an in-process git server; no network in unit tests

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom AGENTS.md rule 7, `docs/design/old-gitsync-review.md` (section "Worth
  keeping", item 7)

## Context

The git layer is the riskiest part of the core, and it has to be trusted before any UI is
built. Tests that reach real hosts are slow, flaky and need credentials. The old repo
solved this with `core/internal/testgit`: a real `git http-backend` behind `httptest`, with
auth included.

## Decision

- The first thing ported is the test server (`core/internal/testgit`), as the test harness
  for `core/repo`.
- Unit tests use only in-process servers and in-memory fakes. No test reaches the network.
- Tests against real hosts (GitHub, GitLab, Bitbucket) are opt-in, run by an environment
  variable, and never part of CI on every change.

## Consequences

- Every git behaviour is testable offline, including auth, redirects, stale pushes and
  conflicts.
- The test server is a dependency of the test suite only; it does not ship in the app.
- Real-host behaviour (rate limits, API quirks) is covered only by the opt-in tests.

## Alternatives considered

- **Test against a real hosted repository in CI**: rejected; it is slow, flaky and needs
  secrets in CI.

## Verification

- `go test ./core/...` makes no outbound network connections (check with a sandboxed run).
- The opt-in real-host tests are listed in the test guide when it exists.
