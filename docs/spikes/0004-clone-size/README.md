# Spike: clone size and time for the ADR 0004 design

Question: how large and how slow is a `blob:none` clone with full history, compared with a
plain full clone, on a site with a long history and large images? ADR 0004 left the size
threshold open until this was measured.

## Files

- `make-site.sh`: builds the dummy site repository (500 commits, 41 random 3 MB images, all kept
  in history).
- `clone_size_test.go.txt`: the measurement. Copy it into a copy of `core/` as
  `core/repo/clone_size_test.go`; it is skipped unless `SIZE_SITE` is set.
- `run-output.txt`: the last run, 2026-12-17, go-git v6.0.0-beta.2, loopback server.

## Reproduce

```sh
docs/spikes/0004-clone-size/make-site.sh /tmp/site-dummy 500 40 3   # use a scratch path
cp -R core/. <scratch>/core/ && cp docs/spikes/0004-clone-size/clone_size_test.go.txt <scratch>/core/repo/clone_size_test.go
cd <scratch>/core && SIZE_SITE=/tmp/site-dummy go test ./repo/ -run TestCloneSize -v -count=1 -timeout 25m
```

## Results

| | Clone time | On disk |
|---|---|---|
| `blob:none`, full history (ADR 0004) | 0.67 s | 0.3 MB |
| plain full clone (baseline) | 5.0 s | 123.4 MB |

| Operation | Time |
|---|---|
| Walk 500 commits locally | 6 ms |
| Fetch one post from 400 commits back (`FetchFile`) | 54 ms |
| Fetch one 3 MB image at HEAD (`FetchFile`) | 107 ms |
| Fetch after one remote commit | 98 ms |

## What the numbers say

- The partial clone is about 400 times smaller on disk for this site, and clones about 7 times
  faster. Its size is set by commits and trees, not by the images.
- Each blob costs one round trip. On loopback a 3 MB image takes about 100 ms. Over a real
  network the round-trip time adds to that for every blob, so a page that shows 40 images
  costs 40 round trips. The reader should fetch in parallel or cache thumbnails (not yet
  designed).

## Not covered

- Real hosts. The server is the in-process test server on loopback; real latency and host
  limits are not in these times.
- Real sites. The images are random bytes and the posts are generated; the size of a real
  site's history is unknown. The threshold in ADR 0004 is still open for that reason.
- Concurrent blob fetches and the cost of 40 image fetches in parallel.
- Memory use on a phone.
