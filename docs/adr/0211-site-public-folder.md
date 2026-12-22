# 0211: A site's public folder is one setting, inferred until it is chosen

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0192, 0193, 0202, 0206

## Context

A static site serves one folder from its root: `static/` for Hugo, `public/` for Astro and Eleventy setups, the repository root for a plain site. The core guessed it in three places, each its own way: media targets (`schema.guessMedia`, `static`, `public`, then `assets`), the Standard.site well-known file (`atprotosite.suggestWellKnown`, `static` then `public`) and the overview's image check (`overview.resolves`, both `static` and `public`). A site with both folders, or neither, could get three different answers, and the user could neither see nor fix them. Pressroom had no such setting.

## Decision

1. **One value.** `schema.Schema.Public` is the folder the site serves from its root, as a path in the repository; `.` is the root itself. `omasiv.yml` may set it with a top-level `public:` key. Without one, `schema.Load` infers it: `static`, then `public`, when the folder exists, otherwise `.`; `PublicInferred` says so.
2. **Every guess reads it.** Media targets guessed from folders, the suggested well-known path and the overview's image check use `Public` and nothing else.
3. **Writing it.** `schema.WritePublic` sets or removes only the `public:` key of `omasiv.yml`, or writes a new `omasiv.yml` for a site that has none, as Media does. The bridge's `PublicSettings` returns the value, whether it is inferred and the site's top-level folders; `SavePublicSettings` saves it to the `site-files/general` draft, refusing a stale page.
4. **The page.** The General settings page shows the folder in a picker of the site's top-level folders and the root, with the inferred one marked. Choosing the inferred folder removes the key, so the site keeps following the guess.

## Consequences

- One answer everywhere, visible and fixable from General.
- A site with both `static/` and `public/` now checks images under one of them only, the chosen one.
- A folder deeper than the top level can be set in `omasiv.yml` but not picked from the page.
- Revisit trigger: a generator that serves more than one folder from the root.

## Alternatives considered

- **Show it only**: the three guesses would still disagree with what the page says.
- **A free text field**: a typo would quietly break media and the well-known file; the folders that exist are the useful choices.

## Verification

Tests in `core/schema` (reading, inferring and writing `public:`, golden for the untouched rest of the file), `core/atprotosite` and `core/overview` (they follow `Public`), and `core/bridge` (read, save, stale).
