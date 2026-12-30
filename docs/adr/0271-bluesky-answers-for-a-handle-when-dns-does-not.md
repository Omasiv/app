# 0271: Bluesky is asked for a handle's account when DNS and the handle's site have no answer

- Status: accepted
- Date: 2026-12-30
- Deciders: user (accepted), Claude Code (proposed)
- Supersedes: none
- Related: 0017 (the atproto client), 0129 (Bluesky sign-in), 0155 (Bluesky feeds), 0011 (the core has no OS code)

## Context

A handle leads to its account by a DNS record or by a file on the handle's own site. On the iPhone, a handle on someone's own domain ended in
a 404, while the Mac found it. Go asks DNS for such a record with its own resolver, never the system's, and reads the servers from
`/etc/resolv.conf`. iOS has no such file for an app, so Go asks 127.0.0.1, where nothing answers. The core then asked the handle's site, and
most have only the DNS record. With a DNS question that fails, `bsky.app` gave the same 404 on a Mac.

## Decision

1. **The core asks in this order:** DNS, the handle's own site, then Bluesky's public service (`com.atproto.identity.resolveHandle` at
   `public.api.bsky.app`). It asks Bluesky only when the first two have no answer.
2. **Bluesky's answer is not trusted by itself.** The account's own document must name the handle, as for the other two.

## Consequences

- Handles work on the phone, and on networks that block DNS questions.
- On the phone, Bluesky learns which handle was looked up. The Reader already asks the same service for the posts of the accounts it follows.
- Revisit trigger: that service stops answering without a sign-in, or something else in the core needs DNS records on a phone.

## Alternatives considered

- **The shell asks the system's resolver:** nobody else is asked, but it needs a new interface over the bridge, for one question.
- **DNS over HTTPS:** another company would learn the handle.

## Verification

`TestResolveHandleWithoutDNSAsksBluesky` in `core/atproto`. On 2026-12-30 three handles on their own domains were found from a Mac with a DNS
question that fails. Not verified yet: the app on an iPhone.
