# 0197: The Open web settings page: a site's cross-post destinations

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (a sheet per destination; settings now, posting next)
- Supersedes: none
- Related: 0047, 0048, 0049, 0053, 0128, 0192; Pressroom `ui/app/src/settings/OpenWeb.tsx`, `CrossPostPanel.tsx`

## Context

ADR 0192 lists Open web as a site's settings page. The core keeps each cross-post destination's settings in the site's
`omasiv.yml` and has, for Bluesky, the fediverse, Micropub and dev.to, a status (the settings, a suggestion, and a
problem when the file is invalid), a save and a turn-off; each writes one commit on the publish branch and pushes it.
The accounts are the app's (ADR 0128), signed in under Settings; their secrets stay in the shell's keychain and are
passed per call. Nothing in the app posts yet.

## Decision

1. **The page** lists the four destinations, each with its state, the way Pressroom did: On, Off, Signed out (on, but
   its account is not on this device), or Fix needed (the settings file is invalid), and one line of what it does.
2. **A destination opens in a sheet** with Cancel and Save, and Turn Off when it is on:
   - the account, chosen from the app's accounts for that service; with none, a note to sign in under Settings;
   - the site's live address, which post links are made from;
   - per collection, how it posts (Off, Ask on each publish, Automatically), its link pattern, and for Bluesky, the
     fediverse and Micropub the post's text template; then the service's own options: Bluesky's link card, the
     fediverse visibility, Micropub's title and tags, dev.to's publish, tags and cover.
   The frontmatter key that holds a post's link is kept as the core suggests and is not shown.
   The post text is edited with the values it can use as chips to insert ({title}, {url}, {summary}, {body}, {tags},
   {date}, and the collection's own fields), and a **preview** below it: the post the template makes from the
   collection's newest published entry (or example values when there is none), with its length against the service's
   limit, as Pressroom showed it. `PostTemplatePreview` builds it in the core, from this device's copy, for a template
   that is not saved yet.
3. **Saving and turning off** commit and push at once, as the core does. A Bluesky or fediverse save passes the
   account's session or token from the keychain; Micropub and dev.to name the account only.
4. **Posting** is the next step: Publish will post to the destinations set to post automatically, and offer the ones
   set to ask. Until then the page only keeps the settings.

Standard.site publishing stays left out (ADR 0192).

## Consequences

- A save is a commit on the publish branch, and so a deploy.
- The settings travel with the site, so every device and Pressroom read the same ones.

## Verification

`CrossPostFormTests` (OmasivUI): each service's settings into the form and back, and the destinations' states;
`TestPreviewTemplateUsesTheNewestPublishedEntry`, `TestPreviewTemplateWithNoEntryUsesExamplesAndRefusesAnUnknownToken`
(core/fediversepost) and `TestPostTemplatePreviewFillsTheTemplate` (core/bridge).
