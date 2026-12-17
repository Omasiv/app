# 0038: Held work: Bluesky replies and reactions, and auto posting on publish

- Status: accepted (decision to hold; nothing is built)
- Date: 2026-12-17
- Related: ADR 0028 (Bluesky posting), ADR 0031 and 0035–0036 (the other destinations' posting), ADR 0027 (settings)

## Context

Two pieces of planned work are not in the core, and are held on purpose:

- **Bluesky replies and reactions.** Reading the replies and likes a Bluesky post has, and possibly replying to them
  from the app. The fediverse slice reads replies and counts (ADR 0031); Bluesky does not yet.
- **Auto posting on publish.** Posting an entry to the destinations the moment it is published, without the user
  choosing to. Every destination today posts only when the user asks (the `explicit` mode), and the `auto` mode in the
  settings files is parsed but not acted on.

Neither has a use case the team has confirmed, and neither has been asked for.

## Decision

Hold both. Do not build them, and do not add settings or UI for them, until one of the conditions below is met:

- **Replies and reactions:** a user or a test site needs to see replies to a Bluesky post in the app, or to answer
  one from it; or the fediverse reply view is in use and Bluesky should match it.
- **Auto posting:** a site owner asks to post every new entry without choosing, and names which destinations; or a
  publish flow needs it to avoid a missed post.

The `auto` mode stays in the settings format so existing files stay valid. The posting code refuses only `off`, so an
`auto` collection posts when the user asks, as an `explicit` one does. A shell should not offer automatic posting until
this decision is lifted.

## Consequences

- No code, settings or UI changes for either. The core's posting APIs stay manual.
- When picked up, auto posting needs a decision on what happens when a post fails at publish time (the entry is
  already published), and whether a retry is automatic. The retry rules already in place for manual posts (ADR 0031,
  0035, 0036) are the starting point.
- When picked up, Bluesky replies need a read path like the fediverse's (`Read`) and a rule for what the app may post
  (a reply is a post the user writes, so it follows the same refusal rules).

## Verification

Nothing is built, so there is nothing to test. The held `auto` mode is checked by the existing schema tests, which
still parse it.
