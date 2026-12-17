# 0015: Object storage is a hand-written SigV4 S3 client in the core

- Status: accepted (verified against AWS's example; not yet run against a real bucket)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0011 (keys held by the shell's Secrets), ADR 0012 (opt-in real-host tests), ADR 0014
  (the same provider-error codes), pressroom ADR 0015 (storage identities), pressroom `core/media/s3*.go`

## Context

Sites keep their media in an S3-compatible bucket (AWS S3, Cloudflare R2, MinIO, B2, Wasabi). Pressroom
already does this with a small client over `net/http`: one SigV4-signed request per operation, path style
except on AWS, and no SDK (`core/media/s3.go`, `s3_list.go`, `s3_copy.go`). That client works against R2 in
use. The core must stay cgo-free and OS-free (ADR 0001, ADR 0011), and the core's dependency list is
already long, so an SDK would be a large addition for five calls.

## Decision

We will port the client as `core/storage`, keeping the same design, with these rules:

- **No SDK.** Requests are signed with SigV4 in `sign.go`. The signer is checked against AWS's published
  example for S3 (`TestSigV4AWSExample`), not only against a fake server.
- **Keys are passed in, never stored.** The `S3` value carries the access key and secret for one call.
  The shell keeps them in Secrets (ADR 0011). No error, log line or result contains them
  (`TestRefusedKeysAreAuthAndLeakNothing`).
- **Redirects are never followed.** A signed request sent to another host would reach a host it was not
  signed for. `TestRedirectsAreNotFollowed` checks this.
- **Errors use the shared codes.** 401 and 403 map to `auth`, 404 to `notFound`, anything else to
  `network`, and a bad endpoint or key to `invalid` (`repo.Error`, as ADR 0014 does). A conditional create
  that finds an object returns `ErrExists`; it is never retried as an overwrite.
- **Reads have a hard limit.** `Read` enforces its limit whether or not the storage sends Content-Length.
- **Keys are validated** before they reach a URL: no empty key, leading slash, `..`, backslash or control
  characters.

## Consequences

- The core has no new dependency; the SDK's weight is avoided.
- We own the signer. A future SigV4 change in a provider would fall to us.
- `ErrExists` is a plain sentinel for now. It needs a stable Swift code when the bridge carries it
  (ADR 0010); that is decided with the bridge slice.
- Not in this slice: multipart upload (objects are limited to what fits in one PUT, which is the old
  behaviour), storage identities and their file (`storage.json`, the product layer's job, in
  `core/site` or a later package), and image processing (`core/media`, a separate slice).

## Alternatives considered

- **AWS SDK for Go v2**: correct and maintained, but it pulls in a large dependency tree for five calls,
  and it needs its own retry and credential chain that the core does not want (ADR 0011: secrets come from
  the shell).
- **minio-go**: smaller than the AWS SDK, but still a dependency for the same five calls, and it also
  adds a credential model the shell already covers.
- **Shell-side upload**: the shell would upload itself. That splits the publish flow between the core and
  the shell and loses the shared tests, so it was rejected.

## Verification

- `go test ./storage`: the SigV4 example, the canonical helpers, round trips, `PutIfAbsent` refusing an
  overwrite, listing, the read limit, auth mapping without leaking the secret, redirects, endpoint and key
  validation, and the date template.
- `OMASIV_REAL_S3=1 ... go test ./storage -run RealS3 -v` writes, lists and removes one object in a real
  bucket. Not yet run; it needs a bucket and keys from the user. Until it runs, the status stays
  "verified against AWS's example".
