# Reader Reactions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** Like and Comment on Bluesky and Standard.site posts in the Reader, from the user's atproto identity.

**Architecture:** A reactions module in `core/api` (target resolution, like store, like/reply writes) over the existing atproto XRPC client; a new OAuth capability for likes; Reader action-bar UI.

**Tech Stack:** Go (`core/atproto`, `core/api`), React/TS, vitest.

**Spec:** `docs/superpowers/specs/2026-11-20-reader-reactions-design.md`

## Global Constraints
- Like scope exactly `repo:app.bsky.feed.like?action=create&action=delete`; replies use the existing `repo:app.bsky.feed.post?action=create`.
- Reply max 300 graphemes (`maxPostGraphemes`), trimmed, non-empty. RSS items: no buttons.
- `core/` cgo-free; no network in unit tests; API change = bindings + `ui/bridge` + `wails.ts` + fake bridge together.

## Review Focus
- Like twice → one record; unlike without a stored like → no error. (Task 3)
- Reply to a post that is itself a reply → root is the thread root, parent is the post. (Task 4)
- Standard.site document with no `bskyPostRef` → unavailable with a reason, no write. (Task 2)
- Identity signed in before the like scope existed → `CanReact` false, write refused with a clear error. (Task 1, 3)
- Several identities and none chosen → error, not a guess. (Task 3)

## Tasks
### Task 1: Permission — `core/atproto/capabilities.go`, `core/api/atproto_identity.go`
Produces `CapabilityBlueskyReactions` and its scope; `atprotoScopes()` adds it; `AtprotoIdentity.CanReact bool` set by `ListAtproto` from the stored session scope. Tests: scope set contains the like scope; an identity whose session scope lacks it lists `CanReact:false`.

### Task 2: Target resolution — `core/api/reader_react.go`
Produces `type reactionTarget struct{URI, CID, RootURI, RootCID string}`, `func (s *Service) reactionTarget(ctx, src reader.Source, item reader.Item) (reactionTarget, string, error)` (string = reason when unavailable). Tests (httptest AppView/PDS): Bluesky post; Bluesky reply gives root; Standard.site with `bskyPostRef`; without it → reason; RSS → reason.

### Task 3: Like — `core/api/reader_react.go`
Produces `ReactionState`, `GetReactions(sourceID, itemID string) (ReactionState, error)`, `LikeFeedItem(ctx, sourceID, itemID, identityID string, like bool) (ReactionState, error)`; likes stored in `<dataDir>/reader/likes.json`. Tests with `fakepds`: like creates `app.bsky.feed.like` with subject uri+cid; again = no second record; unlike deletes; missing scope refused; several identities, none chosen, refused.

### Task 4: Comment — `core/api/reader_react.go`
Produces `ReplyResult{URI, URL string}`, `ReplyToFeedItem(ctx, sourceID, itemID, identityID, text string) (ReplyResult, error)`. Tests: reply record has `reply.root/parent`; reply-to-reply uses thread root; empty and 301-grapheme text refused.

### Task 5: Bridge + bindings (`pnpm bindings`, `ui/bridge`, `wails.ts`, fake bridge).

### Task 6: UI — action bar Like/Comment, comment box, permission and identity states, tests; remove Bookmark/Quote slots.

### Task 7: ADR 0044, AGENTS.md focus, plan.md.
