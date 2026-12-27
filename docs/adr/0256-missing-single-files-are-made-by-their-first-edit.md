# 0256: A single file the site does not have is made by its first edit

- Status: accepted
- Date: 2026-12-27
- Deciders: the user (asked for it from the parity list)
- Supersedes: nothing; replaces the last part of point 5 of 0248 for these files
- Related: 0184, 0189, 0248

## Context

`files:` in `omasiv.yml` can name a file that is not there yet, such as an About page of a new site. The app listed it and
opened it read-only (ADR 0248), so it had to be made by hand first. Pressroom makes it.

## Decision

1. **It opens empty and can be edited**, with a line that says the site does not have it yet.
2. **The first save makes it, in its draft**, `_files/<name>`, and Publish puts it on the site. Opening it writes nothing.
3. **What it starts as**: a page has an empty YAML front matter block, YAML and TOML files are empty, a section is added to an
   empty file, and JSON is an empty object indented by two spaces.
4. **A data file with no fields in the config stays read-only**, as there is nothing to fill in. So does an MDX page.
5. **A file that was there when it was opened and is gone since is a conflict**, and is not made again.

## Consequences

- A new site can be filled in from the app.
- `Entry.Source` is "" for such a file, and the editor's status line says "Not on the site yet".

## Alternatives considered

- **A Create button**: one more step, and a file with nothing in it.

## Verification

`core/content/sitefile_test.go` has the exact text each kind starts with, and the conflict. `core/bridge/sitefile_test.go`
makes, edits and publishes one. How it looks is the user's check.
