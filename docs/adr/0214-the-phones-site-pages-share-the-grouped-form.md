# 0214: The phone's site pages share the grouped form

- Status: accepted
- Date: 2026-12-26
- Deciders: Siddharth Mittal
- Supersedes: the part of 0190 that leaves the phone and the Duo out, and the part of 0124 that gives them a plain,
  full-width Health list
- Related: 0105, 0115, 0124, 0130, 0190, 0205; Pressroom `mobile/app/(tabs)/sites/[siteId]/health.tsx`

## Context

ADR 0190 gave the site's pages one look on the Mac and the iPad, and left the phone and the Duo as they were. There the
Overview, Health and Deploys are three tabs of one page, and each looked different: a column with hand-made cards, a
plain list from edge to edge, and a grouped form. The tabs were a capsule drawn for that page, the activity opened in a
sheet of its own making, and the post's sheet (ADR 0205) showed its lists in the system's grey. Pressroom's phone shows
Health as grouped rows too.

## Decision

On the iPhone and every Duo posture:

1. **Overview and Health are the grouped forms the Mac and the iPad have** (`settingsForm()`, rows on `Palette.sunk`),
   as Deploys already is. The three take the same width from the registry: full width on the phone, a readable column on
   the open Duo.
2. **The overview lists the five newest events**, as on the iPad. When the site has more, a row, All Activity, opens
   them in a sheet.
3. **The tabs are `PillSegments`**, the app's one control for a choice between a few.
4. **The site's activity opens in `formSheet`** (ADR 0130).
5. **In the phone's post sheet the lists have the settings' look.** In the sidebar they keep the sidebar's.

## Consequences

- One Overview and one Health view for every target; the phone's own versions go.
- Revisit trigger: a page needs a width or a layout that the form cannot give on a phone.

## Alternatives considered

- **Keep the phone's lists and only restyle them**: two versions of each page to keep in step.

## Verification

`SiteLayoutsTests` (the three pages share a layout), the OmasivUI tests, and the iOS and Mac builds. The user checks the
pages on the iPhone and the Duo.
