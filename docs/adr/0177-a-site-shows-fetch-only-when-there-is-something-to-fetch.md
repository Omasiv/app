# 0177: A site shows Fetch only when there is something to fetch

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0003, 0004, 0169, 0176

## Context

A site's overview always had Fetch in the bar, next to the sites list's Refresh, and on the open Duo they read as one
button twice. Pulling the overview down only reread the clone. The Library and the Reader already ask their remote,
without fetching, whether another device sent changes (ADR 0169).

## Decision

1. **`repo.Behind` asks the remote for its branches and compares them with `refs/remotes/origin/*`**, what the last
   fetch copied. A new commit, a new branch or a deleted one means a fetch would bring something. It fetches nothing,
   the same kind of call as ADR 0169's incoming check, which AGENTS.md rule 2 allows. A push from this device moves its
   tracking ref, so it is not reported.
2. **The bridge's `SiteIncoming(dir, username, token)`** returns `wire.SyncIncoming`. Kit has `SiteClient.incoming`.
3. **The overview asks when it opens.** Fetch is in the bar only when the answer is yes, or while fetching, with a
   down arrow onto a line (`arrow.down.to.line`). After a fetch it goes.
4. **Pulling the overview down fetches**, whether or not the check said there is something, so fetching is always at
   hand. Offline or signed out, the check fails quietly and Fetch stays hidden.

## Consequences

- One network round trip (a ref listing) each time a site's overview opens.
- The bar shows Fetch only when it would do something.
- Revisit trigger: the check is slow on a large host, or the user wants it to repeat while the page is open.

## Alternatives considered

- **Always show Fetch**: two arrows beside each other on the open Duo, and a button that often does nothing.
- **Hide Fetch and rely on pull-to-refresh**: nothing would say that the remote has changes.

## Verification

`TestBehindSaysWhenTheRemoteHasSomethingToFetch` (core/repo), `TestSiteIncomingSaysWhenAFetchWouldBringSomething`
(core/bridge).
