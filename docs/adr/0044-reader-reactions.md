# 0044: Reader reactions: like and comment on atproto posts

- Status: accepted (2026-11-20)

## Context
The Reader's action bar had disabled Reply, Like, Bookmark and Quote slots (ADR 0042 left them out). The user scoped the first version to Like and Comment, on atproto feeds only. Design and plan: `docs/superpowers/specs/2026-11-20-reader-reactions-design.md`, `docs/superpowers/plans/2026-11-20-reader-reactions.md`.

## Decision
- **Straight to the network, nothing in git.** Like writes an `app.bsky.feed.like` record; Comment writes an `app.bsky.feed.post` reply with `reply {root, parent}`, from a signed-in atproto account (ADR 0016). Reactions are not mirrored as site entries (this supersedes the plan §10 note for this slice).
- **Targets.** A Bluesky item is its own post, read from the AppView for its content hash and thread root. A Standard.site item reacts through the document's `bskyPostRef`; with no link it is unavailable, with a reason. RSS, Atom and JSON Feed items have no reactions.
- **Permission.** New capability `CapabilityBlueskyReactions` (`repo:app.bsky.feed.like?action=create&action=delete`), asked at sign-in. `AtprotoIdentity.CanReact` is true when the session's scope allows likes (the new scope or the legacy `transition:generic`). An older sign-in shows "Allow likes and replies" and signs in again.
- **Likes are remembered on the device** (`<dataDir>/reader/likes.json`, post URI to like record), so a post shows as liked and Unlike deletes the record. Liking twice writes once.
- **Replies** are trimmed, non-empty, at most 300 graphemes.
- **Accounts.** With several, the UI asks which (remembered per device); the core never guesses.
- **API:** `GetReactions`, `LikeFeedItem`, `ReplyToFeedItem`. Bookmark and Quote are dropped from the action bar, and not planned: Save to Library and the editor's link and quote inserts (ADR 0022) already do both.
- Fixed on the way: `identityResolver` could not look up a DID, so Standard.site fetches by DID failed; it now uses `atproto.Client.ResolveDID`.

## Consequences
Likes made elsewhere are not shown (only this device's). A Standard.site post cannot be reacted to until its author links a Bluesky post. The fake PDS now answers public reads (`getRecord`, `getPosts`).
