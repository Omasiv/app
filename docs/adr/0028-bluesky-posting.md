# 0028: Posting an entry to Bluesky, and fetching entries before they are read

- Status: accepted (tested against a real origin and the fake PDS; no real Bluesky account has been used)
- Date: 2026-12-17
- Related: ADR 0025 (publish, the reference carry), ADR 0026 (atproto on and off), ADR 0027 (Bluesky settings),
  pressroom ADR 0016 (Bluesky posting) and 0055 (cross-posting)

## Context

With the settings read (ADR 0027), the core can post an entry to Bluesky on the user's explicit action. Pressroom's
flow does five things: check the entry, write the post, commit the post's reference to the entry's file, write the
document record again with that reference, and retry without posting twice. Pressroom keeps a local pending key for
the retry; the core keeps no local state (ADR 0025).

Writing this also showed a gap that affects every flow that reads an entry: a blob-free clone lists the entries but
holds the contents of only the files already fetched. `content.Open`, `Save`, `Delete`, the publish path and the
Bluesky flow read entries directly, and would fail on a real clone. The tests fetched those files by hand, as ADR
0027 describes for the config files.

## Decision

1. **Posting** (`bluesky.Post`) takes an entry on the publish branch and a session for the account the settings name.
   It refuses, before anything is written: a site with no Bluesky settings, a collection that does not post, a draft
   that changes the entry, an entry already linked to a post, a session for another account, and an entry whose
   frontmatter cannot take the link (JSON). The last check is a probe of the file, run before the post exists.
2. **The post's key is derived** from the account and the entry's path (`omasiv-` plus a hash). A retry after a
   failed commit writes the same record, so it replaces the post instead of making a second one. This replaces
   pressroom's local pending key without storing anything.
3. **The reference is committed** to the entry's file under the site's Bluesky key, with `site.CommitPublished` on the
   revision the post was planned from. If the branch moved, the post exists but is not linked: the error says to post
   again, which links it with the same key.
4. **The document record is written again** when the entry is published on the same account (`publish.Retry`, from a
   fresh snapshot). Its `bskyPostRef` comes from the file under the key, so the record holds the reference rather than
   the carry from ADR 0025.
5. **The preview** (`bluesky.Suggest`) uses the collection's template through `fediverse.BuildText`, the link from the
   site's URL and the collection's address rule, and the entry's fields.
6. **Entries are fetched before they are read.** `content.Snapshot` has an `Ensure(paths...)` method that fetches
   files of the publish branch at the snapshot's revision. Every read of a main-branch entry calls it first: `Open`,
   `Save`, `Delete`, the publish path's link and retry reads, and the Bluesky flow. Listing does not fetch. A listing
   reads names, and titles only from entries already local, so listing a large site does not download every entry.
   A snapshot built in memory has nothing to fetch, and `Ensure` does nothing for it.

## Consequences

- An entry that is posted and published carries its reference on both the file and the record.
- A post that could not be linked is not lost: it stays at its key, and posting again links it.
- Reads of an entry cost one fetch per entry, once per revision, instead of failing.

## Not included

- Images in posts, and thumbnails for link cards (the card has no thumbnail for now). Pressroom posts an entry's
  images and uses the card thumbnail; both are ported later.
- Automatic posting on publish for `auto` collections (ADR 0055/0056). The post is only made on the user's action.
- Replies, likes and the reader's reactions (pressroom's `reader_react.go`).
- The Fediverse, Micropub and Devto cross-posts; they share the skip key and the key-ownership rule (ADR 0027).

## Verification

- `go test ./bluesky`: a post is written at its key with the card and the text, and the entry links to it on the
  publish branch; the preview uses the template and the link; a second post is refused; a draft, a collection that
  does not post, no settings, signed out, another account and a JSON entry are each refused (the JSON case writes no
  record); a published entry's document record is written again with the post's reference.
- `go test ./content ./publish ./site ./atprotosite ./standardsite ./schema`: unchanged behaviour, now without the
  manual fetches the tests used to need.
