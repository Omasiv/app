# Spike: leased, atomic ref updates with go-git v6 (ADR 0007)

Question: can go-git v6 express the push rule in ADR 0007 (every ref update names the value
it replaces; atomic; stale pushes rejected) against a real smart-HTTP server?

## Files

- `main.go.txt`: the spike. Builds a dummy omasiv site repository, serves it with
  `git http-backend` behind `httptest` (ADR 0012), and runs scenarios S0–S9 with a second
  simulated device (a git CLI clone). Not product code.
- `run-output.txt`: the last run, 2026-12-16, with go-git v6.0.0-beta.2: 11/11 as expected.

## Run it

The spike needs `git` on PATH and go-git v6. Use a scratch module so the repo's `go.mod` is
not touched:

```sh
mkdir -p /tmp/leasespike && cd /tmp/leasespike
cp <repo>/docs/spikes/0007-lease-push/main.go.txt main.go
go mod init spike
go get github.com/go-git/go-git/v6@v6.0.0-beta.2
go run .
```

The workspace is created under `work/` in the module folder and kept after the run.

## The dummy site

Built by the spike itself (`buildSite`): a bare repository with `main` (publish branch:
`omasiv.yml`, `hello.md`, `about.md`) and `omasiv/drafts/posts/hello` (one commit whose
message carries the ADR 0008 trailers `Draft-Base:` and `Draft-Touched:`). The server enables
`http.receivepack` and `uploadpack.allowFilter`, as a real host does for partial clones.

## Results

| # | Scenario | Result | Where it is enforced |
|---|---|---|---|
| S0 | Clone with `blob:none`, full history | works; history is local | client |
| S0b | Read a blob the blob:none clone did not fetch | `object not found` | client: go-git does not fetch it |
| S1 | Lease = current remote tip | push succeeds | — |
| S2 | Remote moved, tracking ref stale, lease hash unset | rejected, remote unchanged | client (`checkForceWithLease`) |
| S3 | Remote moved, explicit stale lease hash | rejected, remote unchanged | client |
| S4 | Remote moved between advertisement and receive | rejected: `failed to update ref` | **server** |
| S5 | Atomic, one lease stale | nothing sent; both refs unchanged | client |
| S6 | Atomic, server-side race on one ref | `atomic transaction failed`; both refs unchanged | **server** |
| S7 | Create a new ref (lease unset) | succeeds | — |
| S8 | Create-only race: another device created the ref after advertisement | rejected | **server** |
| S9 | Retry: fetch, rebuild, push with the new tip as lease | first rejected, retry succeeds | — |
| S10 | Create-only, ref exists, lease unset, no tracking ref (probe) | rejected: `non-fast-forward` | client, fails closed |

## Findings that matter for the design

1. **The lease is real and enforced on the server.** The command sent to the server carries
   the advertised old value, so a race after advertisement is caught (S4, S6, S8).
2. **A zero hash in `ForceWithLease` means "not set"**, so go-git falls back to the local
   tracking ref (`checkForceWithLease`, `remote.go`). Product code must always pass an
   explicit `Hash`. Otherwise a stale tracking ref decides the lease (S2).
3. **"Must not exist" cannot be expressed as an explicit lease.** The create-only guarantee
   comes from the server (S8) and fails closed when there is no tracking ref (S10).
4. **Partial clones cannot be checked out.** A `blob:none` clone with a checkout fails with
   `file not found` (probe: `filter` without `NoCheckout`). The worktree-less design
   (ADR 0003) avoids this path. It is a second reason not to use a worktree.
5. **Unfetched blobs are not fetched on demand by go-git.** Reading one returns
   `object not found` (S0b). ADR 0004 assumes on-demand blob fetch; that needs its own design
   (an explicit blob fetch, or a fetch of the file's commit). Open.
6. **beta.1 and beta.2 share the lease code.** The old repo pins beta.1; its
   `checkForceWithLease` is identical to beta.2's, and both have `Atomic`.

## Not covered

- Authentication (ADR 0012's auth on the test server): not in this spike.
- Retry limit (three attempts, ADR 0007): S9 shows one retry; the loop is not built.
- Large repositories and clone time (ADR 0004 measurement): not in this spike.
- Real hosts (GitHub, GitLab): not tested.
