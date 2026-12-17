# 0026: Turning a site's atproto publishing on, changing it, and off

- Status: accepted (tested against a real origin and the fake PDS; the live well-known check is tested against a local TLS server, not a deployed site)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Related: ADR 0018 (the product layer), ADR 0025 (publishing a draft), pressroom's `api/atproto_site.go`

## Context

A site publishes to atproto once it has three things: a publication record on the user's PDS, the settings file on
the publish branch (`.omasiv/atproto.yml`), and a well-known file that proves to readers that the site belongs to
that publication. Turning it on writes all three; turning it off removes two of them and then the record. The
order matters: a record that exists with no settings file is an orphan, and settings with no record would send
readers to a publication that does not exist.

## Decision

1. **Enable** (`atprotosite.Enable`): refuse if the site is already on, or if there is no signed-in account. Build the
   settings and check them against the site's collections (`Validate`) and the record's text limits (name up to 300
   characters, description up to 3000) before anything is written. Create the publication record, then commit the
   settings file and the well-known file to the publish branch. If that commit fails, delete the record again.
2. **Update**: rewrite the publication record and commit the settings. The DID, the record and the frontmatter key
   stay fixed; a different key is refused, because changing it would orphan every entry's reference. A well-known file
   that moves is removed in the same commit.
3. **Disable**: remove the settings file and the well-known file in one commit, then delete the record, best effort.
   Document records stay: entries keep their references, as pressroom does. An unreadable settings file can still be
   turned off, since that is how a user gets out of a broken one; only a missing file means "not on".
4. **Well-known file**: placed under the site's `static/` or `public/` folder when it has one, else at the root,
   matching pressroom. Its body is the publication URI. A path that escapes the site is refused.
5. **Publish-branch writes use a base check.** `site.CommitPublished` commits on top of the revision the caller read,
   and refuses with `ErrPublishMoved` if the branch moved since. That is the same protection a draft publish has.
6. **Live check** (`atprotosite.CheckLive`): fetch the deployed site's well-known file and compare it with the
   publication URI. An unreachable site or a 404 is a report in `Detail`, not an error, since a site often has not
   been deployed yet.

## Consequences

- A failed enable leaves no record behind (tested by moving the branch after the site was opened).
- A signed-out disable turns the site off and leaves the record for later. The record is then an orphan that the user
  can remove from their PDS; the flow does not keep a list of them.
- Collection suggestions match pressroom's: each collection publishes all its entries at `/<folder>/{slug}/`.

## Not included

- The Bluesky post reference is carried by publishing (ADR 0025), but the Bluesky settings that name its frontmatter key are not read yet.
- Product sections in `Schema` for atproto are still not read by `core/schema`; the settings file is read by
  `standardsite`. This keeps the flow to one reader.
- The host-side well-known file is not verified against a real deployment yet.

## Verification

`go test ./atprotosite`: enable writes the settings, the well-known file and the record, and the static folder is
suggested when present; a refused enable (already on, signed out, a bad URL or name) writes no record; a moved
branch takes the record back; update moves the well-known file and refuses a key change; disable removes both files
and the record, and a second disable reports the site is off; disable signed out keeps the record; the live check
compares the served publication; the well-known suggestion follows the site's folders.
