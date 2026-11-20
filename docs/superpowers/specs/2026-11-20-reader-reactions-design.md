# Reader reactions: Like and Comment on atproto posts

Status: approved in conversation (2026-11-20). Short design; builds on ADR 0042 (Reader) and ADR 0016 (atproto).

## Intent and why
The Reader's action bar has disabled Reply, Like, Bookmark and Quote slots. The user wants Like and Comment, on atproto feeds only (Bluesky accounts and Standard.site publications), not on RSS: reading becomes a place to answer back, from the user's own atproto identity.

## Goals
- Like or unlike a post; comment on it (a Bluesky reply).
- Works on Bluesky items directly, and on Standard.site items through the document's `bskyPostRef` (the linked Bluesky post the app already writes when publishing).
- Clear states: signed out, missing permission, no Bluesky link, sending, failed.

## Non-goals / anti-goals
- RSS, Atom and JSON Feed items get no reaction buttons. Bookmark and Quote are removed from the action bar for atproto posts too.
- No mirroring of reactions as entries on a site (plan §10 note is superseded for this slice), no offline queue, no reaction counts, no threads view.
- Never write under an identity the user did not choose; never post an empty or over-long reply.

## Approaches
1. **Straight to the network (chosen).** Like writes `app.bsky.feed.like`; Comment writes an `app.bsky.feed.post` with `reply {root, parent}`. Nothing touches sites or git.
2. Also mirror each reaction as a site entry: needs a site, collection, drafts. Rejected: large, and out of the scoped request.
3. Queue offline and send later: a sync model for one tiny request. Rejected.

## Design
- **Permission.** New capability `CapabilityBlueskyReactions` = scope `repo:app.bsky.feed.like?action=create&action=delete`; `atprotoScopes()` includes it. Replies need only the existing post-create scope. An identity signed in before this lacks it: `AtprotoIdentity.CanReact` is true only when its stored session scope contains the like scope. The UI shows "Allow likes and replies" and runs the normal sign-in again (same identity; `saveAtprotoLogin` upserts).
- **Target.** Bluesky item: its post URI, then `app.bsky.feed.getPosts` (AppView) for the cid and the post's own `reply` root. Standard.site item: the document record's `bskyPostRef` (uri, cid), read from the author's PDS; no ref means unavailable, with a reason. RSS/other: unavailable.
- **Identity.** `identityID` "" uses the only atproto identity; several without a choice is an error the UI resolves with a small menu (last choice remembered per device by the UI).
- **Likes** are remembered on the device (`<dataDir>/reader/likes.json`: target uri → {did, like record uri}), so a post shows liked and Unlike deletes the record. Liking twice is a no-op.
- **Comment**: trimmed, non-empty, at most 300 graphemes (`api.Graphemes`, `maxPostGraphemes`); root is the target's root if it is itself a reply, else the target; parent is the target.
- **API (`core/api`).** `GetReactions(sourceID, itemID) (ReactionState)`, `LikeFeedItem(ctx, sourceID, itemID, identityID, like bool) (ReactionState, error)`, `ReplyToFeedItem(ctx, sourceID, itemID, identityID, text string) (ReplyResult, error)`. `ReactionState{Available bool, Reason string, Liked bool, CanReact bool, Identities []AtprotoIdentity}`.
- **UI.** Action bar: Like (toggle, `aria-pressed`) and Comment (opens a box under the article, 300 limit counter, Reply). Hidden for RSS; disabled with the reason for a Standard.site post with no link; "Allow likes and replies" when the permission is missing.

## Constraints
`core/` cgo-free, no network in unit tests (`fakepds` and httptest), tokens only through `core/secrets`; API change = bindings + bridge + wails adapter + fake bridge together.

## Left to the builder
Exact wording of reasons and errors, the identity menu's look, how likes.json is locked.
