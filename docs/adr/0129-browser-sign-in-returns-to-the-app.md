# 0129: A browser sign-in returns to the app's own address, and Bluesky knows the app by a file on omasiv.com

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal (chose the return address and the file)
- Supersedes: none. Amends ADR 0017 (decision 3, the development client; and the loopback address), 0050 and 0051.
- Related: ADR 0011, 0101, 0128. Design: `docs/superpowers/specs/2026-12-19-services-design.md`

## Context

Bluesky and fediverse sign-ins end with the browser going back to the app. The ADRs so far assume a listener on 127.0.0.1. A
sandboxed Mac app needs an extra entitlement for one, and iOS can suspend the app that runs it.

Bluesky's development client needs no hosting but accepts only a loopback address. The atproto specification says servers need not
accept it. A real client is a public JSON file whose address is the app's identity. A native client may use a custom scheme, if it
is the file's host name reversed.

## Decision

1. **The app signs in with Apple's `ASWebAuthenticationSession`**, on every target. Only this app receives the answer, and no
   listener or URL type is needed.
2. **The return address is `com.omasiv:/oauth/callback`** for both services.
3. **The client file is `https://omasiv.com/oauth/client-metadata.json`**, from `site/public`. A core test holds it to what the core
   sends. The address never changes.
4. **The file lists likes as well as what the app asks for today.** A sign-in asks only for what the app uses.
5. **A fediverse server that refuses the address gets the code flow** of ADR 0050.
6. **The app stays a public client.** The specification limits its sessions to two weeks, renewals included. The app says when a
   sign-in has reached that age.
7. **The development client stays for loopback addresses**, for tests.
8. **Bluesky is not shown in a build until the file is live and has been checked.**

## Consequences

- A person signs in to Bluesky again at least every two weeks, on each device.
- If omasiv.com is down, a new sign-in can fail, and so can a renewal. Servers may keep a copy for a while.
- Changing the domain would sign everyone out.
- Revisit if Omasiv ever has a server, or if atproto gives native apps longer sessions.

## Alternatives considered

- **A listener on 127.0.0.1:** see Context.
- **A confidential client, for sessions without the two-week limit:** it needs a server that holds a key and takes part in every
  renewal. Omasiv has no backend server.
- **An https return address (universal links):** it needs a second public file tied to the app's signing team, and gains nothing
  inside Apple's sheet.
- **Bluesky app passwords:** no browser and no limit, but the person gives the app a password with broad access, and atproto is
  replacing them.

## Verification

2026-12-19: tests with a fake browser, a fake PDS and fake services cover approving, closing the page, declining, an answer without
a state, a server that refuses the address, another account, and leaving during the exchange. A core test holds the client file to
the client id, return address and scopes the core sends, and the built site contains the file unchanged.

Not verified: a real sign-in on any server, Apple's sheet on each device, and the file on omasiv.com, which is not published.
Bluesky stays hidden (`Service.blueskyIsReady`) until it is. Read on this date: the atproto OAuth specification (session limits, custom
schemes, and how the client file is served).

2026-12-29: the file is live on omasiv.com, the same as in the repository. Bluesky's server accepted a sign-in request with the client id,
the app's own return address and all the scopes, and opened its page. So Bluesky is now shown in every build. Still not verified: a whole
sign-in in a release build, with the return to the app, on each device.
