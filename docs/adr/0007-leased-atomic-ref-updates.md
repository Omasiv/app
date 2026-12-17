# 0007: Every ref update states the value it replaces (leased, atomic)

- Status: accepted (rule and mechanism verified 2026-12-16; see Verification)
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0005 (draft metadata and push leases), ADR 0003, ADR 0004,
  spike `docs/spikes/0007-lease-push/`

## Context

With no server, several devices can push to one site repository. Without a lease, a stale
device can overwrite a newer ref. The old core solved this with a hand-written receive-pack
client that sent, for each ref, the old hash it was built on, in one atomic push. That
client existed because go-git's `Remote.Push` was thought unable to express the lease, and
its fast-forward check was wrong in shallow clones. With ADR 0004 the history is local, and
the spike below checked what go-git v6 now does.

## Decision

- Every ref update in `core/repo` names the old value it expects to replace, as an explicit
  hash. The zero hash is never used to mean "unset" (see Consequences).
- All refs changed by one operation go out in one atomic push.
- On a lease failure, fetch, rebuild the commits on the new tip, and push again, up to
  three times. After three failures, return a typed error (ADR 0010).
- The product layer never assumes a push succeeded from a generic error; it fetches and
  compares (old AGENTS.md rule 4, kept).
- **Mechanism: go-git's `PushOptions.RequireRemoteRefs` (one entry per ref) and `Atomic`.**
  The hand-written receive-pack client is not carried over.

  *Amendment, 2026-12-17.* The first version named `ForceWithLease`. Reading go-git v6
  beta.2 showed that `ForceWithLease` carries one ref and one hash, so a multi-ref publish
  would leave every other ref with only the server's check. `RequireRemoteRefs` gives each
  ref its own expected value, checked against the same advertisement the server then
  enforces. `ForceWithLease` is not used. The rule above is unchanged.

## Consequences

- Multi-device sync is safe without a server: the server rejects a stale update (S4, S6, S8).
- The retry loop is part of `core/repo`, because it is git behaviour.
- Every lease is passed with an explicit `Hash`. go-git treats a zero `Hash` as "not set"
  and falls back to the local tracking ref, which may be stale (S2). The `repo` package
  must reject a lease with a zero hash for an existing ref.
- "Must not exist" is not an explicit lease in go-git. Create-only is enforced by the
  server (S8), and a create with no tracking ref fails closed (S10). Create paths need a test
  that exercises both.
- The go-git pin: beta.1 (used by the old repo) and beta.2 have the same lease code. Pin
  beta.2, the newer one, and record the pin in `core/go.mod`.

## Alternatives considered

- **Plain push and retry on error**: rejected; it can overwrite a newer ref silently.
- **Force push**: rejected; it can lose another device's changes.
- **Hand-written receive-pack client (old design)**: not needed. go-git's lease works
  against the server's advertisement and enforces the old value on receive.

## Verification

Spike: `docs/spikes/0007-lease-push/` (go-git v6.0.0-beta.2, a real `git http-backend`
server, a dummy omasiv site with a draft branch and ADR 0008 trailers). Run 2026-12-16:
**11 of 11 scenarios as expected** (`run-output.txt`).

| Claim | Scenario | Result |
|---|---|---|
| A lease equal to the remote tip is accepted | S1 | pass |
| A stale lease is rejected, and the remote is unchanged | S2, S3 | pass (client check) |
| A race after the client reads the remote is rejected by the server | S4 | pass (`failed to update ref`) |
| An atomic push with one bad lease moves no ref | S5 | pass (nothing sent) |
| An atomic push with a server-side race moves no ref | S6 | pass (`atomic transaction failed`) |
| Create-only is enforced when another device creates the ref first | S8 | pass (server) |
| Fetch, rebuild and retry succeeds after a rejected lease | S9 | pass |
| Create-only with no tracking ref fails closed | S10 | pass (probe) |

The three-attempt loop is built as `repo.PushWithRetry` and tested in `core/repo/retry_test.go`
(2026-12-17): a retry rebuilds on the newer tip; three refusals return `CodeStale`; a
non-stale error and a build error are not retried. Not yet verified: real hosts (GitHub,
GitLab, Bitbucket). The real-host test is opt-in, as ADR 0012 says.

Findings that changed the design, from the spike: a zero `Hash` means "not set"; partial
clones cannot be checked out (see ADR 0004 and the spike README).
