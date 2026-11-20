# 0050: Build marker for deploy status, and focus writing

- Status: accepted (2026-11-21)

## Context
Deploy status (ADR 0013 and `DeployStatus`) reads GitHub commit statuses and checks. A site on another host, or on GitHub without a reported check, shows nothing. The backlog asked for a way to see a deploy land with no host integration.

## Decision
**Build marker.** A small file the built site serves, which every publish rewrites with a fresh random token:
- Path: `/pressroom-build.json`, `{"build":"<token>"}`. Kept in the generator's static folder: `static/` (Hugo, Zola), the root (Jekyll), `public/` (Astro); for Eleventy a `pressroom-build.11ty.cjs` template with a fixed permalink, like the sitemap and robots.txt files (ADR 0021).
- The token can't be the commit hash (a commit can't contain its own hash), so the publish commit carries a new random token instead. `Repo.PublishWithExtra` adds the marker to the squash commit without requiring the draft to touch it; `SaveDirect` adds it too. Other commits that go to the publish branch (SEO, feed, media) leave it alone.
- `DeployStatus` adds a "Live site" check when the commit at `rev` has a marker and the site's address is known: it fetches the live file with a cache-busting query and reports `success` when the token matches, `pending` otherwise. It never reports `failure`: a marker that does not match yet may only mean the deploy is still running. Host checks and the marker combine: the worst state wins. Sites with no host API and no marker still get `ErrNoHostAPI`.
- Off by default. Settings > Deploy > Deploy check turns it on (commits the file) or off (removes it). `GetBuildMarker` / `SaveBuildMarker`.
- The address to look at is the **live site address** set in the same card (`SetLiveURL`, kept on this device like the save-history choice, never committed); empty means the address in the site's own config (the place the feed and SEO read). A site with neither gets a "neutral" Live site check and a note to set one.

**Focus writing.** The existing Focus button (hides the fields and inspector) now also lights only the current paragraph (others at about a third opacity), keeps the cursor line in the middle (typewriter scrolling) and narrows the column. ⌘⇧F toggles it; Esc leaves it. Its Esc binding is a highest-precedence CodeMirror key, because the editor consumes Esc before the app's shortcut layer sees it.

## Consequences
- Every publish on a marker-enabled site changes one extra file, so its history shows a marker change per publish. That is what makes the check work; turning the marker off stops it.
- Hosts that cache `/pressroom-build.json` aggressively can show "waiting" longer; the query string avoids most caches.
- A site whose generator the app doesn't recognise can't have a marker.
