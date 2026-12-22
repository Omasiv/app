# 0195: The Deploy settings page, with the build marker as a switch that publishes

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("start on the deploy page")
- Supersedes: none
- Related: 0088, 0126, 0192; Pressroom `ui/app/src/settings/DeployCheck.tsx` (`BuildMarkerCard`)

## Context

ADR 0192's Deploy page held the hosting project only. Pressroom's had a second card, the deploy check: a switch for
the build marker (ADR 0088), the file each publish rewrites so the app can see a publish go live on any host. The core
has `BuildMarkerStatus` and `BuildMarkerSet`; the second saves the change as the draft `site-files/build-marker`, which
must be published to take effect.

## Decision

The Deploy page has two sections: **Hosting project** (the host, token and project, saved with Save as before), and
**Deploy check**:

- A **Build marker** switch, with the marker's state from `BuildMarkerStatus` (given the site's live address): Live,
  Waiting for the deploy, Couldn't check, or Off, and where the file is kept.
- **Turning it on or off publishes.** The switch saves the marker draft and publishes it at once, as one step: a
  marker that waits in a draft does nothing, and the person asked for it on or off. The footer says the switch
  publishes.
- If the publish fails, the draft stays, and the section says the change is waiting, with **Publish** and **Discard**.
  The same row shows for a marker draft left from another device.
- A generator with no marker says so, and the switch is not shown. With the marker on and no live address, the section
  says to set the address in General.

## Consequences

- One switch turns the deploy check on, without a trip to the drafts.
- The switch makes a commit on the publish branch, and so a deploy.

## Alternatives considered

- **The switch only saves the draft:** the person would have to find and publish a draft they did not write.

## Verification

`BuildMarkerStateTests` (OmasivUI) for the state words; the core's build marker tests (ADR 0088).
