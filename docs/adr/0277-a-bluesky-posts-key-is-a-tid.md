# 0277: A Bluesky post's key is a TID made from the entry

- Status: accepted
- Date: 2026-12-31
- Deciders: Siddharth Mittal
- Supersedes: the form of the key in 0028, decision 2 (`omasiv-` plus a hash)
- Related: ADR 0028 (posting to Bluesky), ADR 0253 (the Outbox)

## Context

ADR 0028 derives a post's record key from the account and the entry's path, so that posting again replaces the post
instead of making a second one. Its form was `omasiv-` and a hash. The lexicon of `app.bsky.feed.post` says the key is a
TID, and the PDS now holds a record to that (`validateRecord` in the PDS's `src/repo/prepare.ts`). It refuses every
other key with "400: InvalidRequest", so no post from the app could be made. The fake PDS in the tests took any key.

## Decision

We will make the key with `atproto.StableTID`: a TID whose time and clock come from the hash of the account and the
entry's path. The time in it means nothing. It is always within 2023, as a key from the future can be refused.

A key written to a PDS follows the key type its lexicon names, and `core/internal/fakepds` refuses a post's key that
is not a TID, as a real PDS does.

## Consequences

- Posting again still replaces the post, and nothing is stored on the device.
- The post's own `createdAt` says when it was made. Its key does not, so a list of the account's records in key order
  shows these posts among those of 2023.
- A post made under an old key whose link was never saved is not found again: posting makes a second one.
- Revisit when a service sorts or refuses posts by the time in their key.

## Alternatives considered

- **A TID of the current time**: a retry after an answer was lost would post twice.
- **A TID of the entry's date**: an entry can have no date, and a date can change between two tries.
- **A key kept in the Outbox**: another device, or a post made outside the queue, would not have it.
- **`validate: false` in the request**: it turns off the check of the whole record, and other services can still refuse
  the key.

## Verification

- `go test ./atproto`: a stable key is a valid TID, the same for the same seed, and in the past.
- `go test ./bluesky ./bridge`: posts are made on a fake PDS that refuses other keys.
- A post to a real account from the app: not done yet.
