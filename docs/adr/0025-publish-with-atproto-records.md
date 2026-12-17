# 0025: Publishing a draft with its atproto document records

- Status: accepted (the flow is tested against a real site and the fake PDS; signing in to a real PDS is not yet run)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0008 (publish and its atomic push), ADR 0018 (the product layer and its link planning), ADR 0023
  and 0024 (entries and drafts), pressroom ADR 0016 and its `content_publish.go` and `atproto_documents.go`

## Context

Publishing an entry to atproto means three writes that must agree: the entry's link (its document record URI) on
the publish branch, the document record on the PDS, and the removal of the record when the entry is deleted. The
link has to be on the branch before the record refers to it, and the record has to be written again if the PDS
write fails, without a second record being made. Pressroom does this with the entry's file as the only state: a
retry reads the link back from the file.

## Decision

1. **A publish is planned, then executed.** `publish.Prepare` reads the draft and works out, for each touched entry
   on a publishing collection: the planned file (with its link written in, from `standardsite.PlanEntry`), the
   document record to put, and the record to delete when the draft removes the entry. Nothing is written in this
   step. A site with no settings file gets a plan that only publishes the draft.
2. **The link goes into the publish commit.** `core/site` `Publish` takes `Override`, the file content to commit for
   each touched path, in place of the draft's. An override for a path the draft does not touch is an error. Choosing
   the publish branch's side for a linked path is refused, since that would drop the link while the record is put.
3. **A moved draft is refused.** `PublishOptions.ExpectTip` is the tip the plan was made from. A different tip is
   `ErrDraftMoved`, and nothing is published or written. Planning again is the caller's job.
4. **Records follow the branch.** After the publish succeeds, each planned record is put, then each deleted record
   is removed. The result is an outcome per entry: `published` (with the record's URI), `pending` (the record could
   not be built or written, with the reason), `signedOut` (no session: the record waits), or `deleted`.
5. **The file is the state.** Nothing is stored outside the repository. A pending or signed-out record is retried
   with `publish.Retry`, which reads the link from the entry's file on the publish branch and puts the record again.
   The record key is the link's, so a retry replaces the same record. An entry without a link cannot be retried; it
   needs a publish first, because its link has to reach the branch.
6. **Sessions are the caller's.** `publish.Target` holds the session by pointer. A refreshed session is stored back
   into it, so the next call uses it. A nil session is signed out.

## Consequences

- A link is never on the publish branch without its record being written or waiting, and never the reverse: a
  record is never written for an entry whose link the branch does not have.
- Deleting an entry removes its record only after the publish, so a failed publish keeps the record.
- **Bluesky post reference.** A document record is written whole, so a `bskyPostRef` already on the record would be
  dropped by the next put. `put` therefore reads the record at the same key and carries its `bskyPostRef` into the
  new record, unless the new record has one already. A failed read marks the entry pending rather than writing
  without the reference. The reference is read from the record, not from the entry's file, because the Bluesky
  settings that name the file's key (pressroom's `bluesky` default) are not ported yet. When they are, the Bluesky
  slice should pass that key to `DocumentFromEntry` so the file's reference wins; the carry stays as the fallback.
- The publication record and the well-known file are not written here. A publish to a site whose publication
  record does not exist yet is `pending` with the reason, and the enable flow (ADR 0018) is the next slice.
- Bluesky posts for entries are not published here either (ADR 0018, deferred).

## Alternatives considered

- **Store pending records in a local database.** Pressroom's state is partly in its database. The file is enough,
  survives a reinstall, and is shared between devices through the repository. Rejected.
- **Write the link in a second commit after the publish.** The record could then point at a link that is not yet on
  the branch, and a failed second commit would leave the two out of step. Rejected: one commit keeps them together.
- **Put records before the publish.** A record for an entry the publish then refuses would be an orphan. Rejected.

## Verification

- `go test ./publish`: the link and the record written by one publish, with the record read back from the PDS; a
  republish keeps a Bluesky reference that was added to the record; a
  signed-out publish and a retry after signing in; deleting an entry removes its record; a pending record keeps
  its link and says why; a site without settings only publishes; a moved draft is refused; a missing draft is
  not found; a broken settings file is named in the error.
- `go test ./site -run TestPublishOverride|TestPublishRefuses`: the override lands in the publish commit; a moved
  tip is refused; an override for an untouched path is refused.
- `go test ./standardsite`: the settings loader and the document builder (fields, dates, tags, text, the fallbacks).
