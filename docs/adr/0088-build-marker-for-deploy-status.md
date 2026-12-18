# 0088: Build marker for deploy status

- Status: accepted
- Date: 2026-12-18
- Related: pressroom ADR 0050 (the build marker and its live check), ADR 0014 (deploy providers, which read host build
  status and do not start builds), ADR 0045 (publish), ADR 0083 to 0086 (the generator-specific files and their
  ownership rule), ADR 0011 (the core does no OS or network work of its own; the shell passes what it needs).

## Context

Deploy status (ADR 0014) reads the host's build records. A site on a host the app has no adapter for, or a host whose
build record is not yet written, shows nothing. The app needs a way to see that a publish has reached the live site,
whatever the host.

Pressroom's ADR 0050 solves it with a small file the built site serves, holding a random token that every publish
rewrites. The live site is checked for that token. The commit hash cannot be the token, because a commit cannot contain
its own hash, so each publish carries a fresh random one.

## Decision

1. **The file** is `omasiv-build.json`, holding `{"build":"<token>"}`, in the folder the generator copies to the site root:
   - Astro: `public/`
   - Hugo and Zola: `static/`
   - Jekyll: the site root
   - Eleventy: a `omasiv-build.11ty.cjs` template in the input folder, with permalink `/omasiv-build.json`, rendering the
     same JSON.
   Other generators have no marker, and the status says so.
2. **Enabling** is a draft (`site-files/build-marker`, as the feed drafts are, ADR 0083) that writes the file with a fresh
   token. **Disabling** is a draft that deletes it. Publishing the draft makes the change live, as for any change.
3. **Each publish rewrites the token.** While the marker is on the publish branch, a publish whose draft does not touch
   the marker adds a new one, so every publish has its own token. This is a new option on `site.PublishOptions`,
   `Extra`: files added to the publish commit whatever the draft touches. A draft that touches the marker (to enable or
   disable it) is published as it is, with no extra token, so a disable is not undone by the publish that carries it.
4. **The live check** is done by the core, given the live address by the shell. The shell keeps the address on the device
   and does not commit it. The core fetches `<address>/omasiv-build.json` with a random query string (to defeat caches)
   and compares the token with the published one. The states are:
   - `success`: the live token equals the published token.
   - `pending`: the live token differs (the deploy may still be running).
   - `neutral`: the marker is off, the generator has none, or no address was given.
   - `unknown`: the fetch failed.
   A check never reports a failure: a mismatch can mean the deploy is still running.
5. **Errors** follow the core's codes. A marker that the site wrote itself is not changed and is reported as the site's own
   (ADR 0083's ownership rule).

## Consequences

- With the marker on, the publish history shows one extra file change per publish. That is what the check relies on, and
  disabling the marker stops it.
- The fallback to an address in the site's config (pressroom ADR 0050's "address the site's config holds") is not built.
  Each generator would need its own config read. For now the shell must supply the address.
- Hosts that cache the file for a long time may show `pending` longer. The random query string avoids most caches.
- A site that sets the address to the wrong place will show `pending` indefinitely, not `failure`.

## Verification

- `go test ./buildmarker`: the path for each generator; the JSON and Eleventy renderings (the Eleventy template is checked
  with `node --check`); the ownership rule, including an edited file; the token format; the live check against a test
  server for `success`, `pending`, `unknown`, and `neutral`.
- `go test ./bridge -run BuildMarker`: the token changes on each publish, including a publish of another draft; the live
  check matches and differs; turning it off removes the file and a later publish leaves it off; a site's own file at the
  marker path is never replaced or removed.
- Not tested: an extra file that replaces the draft's own version of the same path (`withChange`), and the Eleventy path
  through the bridge. Both are covered only by reading the code.
