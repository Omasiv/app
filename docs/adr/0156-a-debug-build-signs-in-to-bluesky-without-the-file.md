# 0156: A debug build signs in to Bluesky without the file

- Status: accepted
- Date: 2026-12-21
- Deciders: the user
- Supersedes: none. Amends ADR 0129 (decisions 1, 7 and 8, for debug builds only) and ADR 0051 (decision 3).
- Related: 0017, 0128, 0155

## Context

Bluesky is hidden until the app's file is on omasiv.com (0129), so nothing that needs an account can be tried. Bluesky has a development
client that needs no file. It comes back only to an address on the device itself.

## Decision

1. **A debug build uses the development client** for Bluesky, and shows Bluesky in the settings.
2. **It listens on 127.0.0.1**, on a free port, from the start of a sign-in to its end. It takes one path, and the core checks the state, the
   issuer and the proof key as before.
3. **None of this is in a release build.** The code is compiled for debug only. A release build shows Bluesky when the file is live.
4. **A sign-in also asks to read the timeline** of who the user follows, for the Following feed. The file names this too.

## Consequences

- A development sign-in ends sooner than the two weeks of 0129, so the date that a debug build shows for it can be too late.
- An account that signed in before has to sign in again before its timeline can be read.

## Verification

`LocalCallbackTests` in OmasivUI, and `TestClientFileMatchesTheCore` in the core. A real host accepted the first step of the sign-in. Whether it
grants the timeline is known only after a person signs in.
