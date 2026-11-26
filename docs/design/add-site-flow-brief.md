# Historical design prompt: the Add Site flow

_This prompt records an earlier Add Site design exercise. Its instructions describe the target at that time; use the current app and `AGENTS.md` for present behavior._

Paste everything below the line into the "Pressroom app UI" canvas.

---

Redesign the **Add site** flow for Pressroom (codename), a desktop app (macOS and Linux first, mobile later) for writing and publishing static sites that live in git. There is no server: the app talks to GitHub directly. Match the existing "Pressroom app UI" canvas: the floating-pill header, the icon rail / full sidebar, rounded panels with hairline borders, the indigo accent, and both light and dark themes. Keep branding neutral.

## Who and when

One person running their own sites. They see this flow in two situations:
1. **First run.** The app is empty. They have not signed in to anything. This is the app's first impression, so it should feel like a short, confident setup, not a form.
2. **Later**, from the sidebar's "+" or the Home screen: they already have sites and want another, often another folder of a repository they already added (monorepo).

## What the flow does today (replace all of it)

A single plain page: a "Sign in with GitHub" button; once signed in, a filterable list of repositories (name plus badges: Private, Archived, Read only, Added); picking one shows a branch dropdown and an optional "Folder" field for monorepos; an "Add site" button; and a collapsed "Other git host" section (repository URL plus an optional access token). While it clones there is only a small ring that shows four steps (validating, cloning, checking, registering) and a Cancel button. It looks like a settings form and tells the person nothing about what the app found.

## Steps to design

1. **Welcome / sign in.** GitHub sign-in uses a device code: the app shows a short code, opens the browser, and waits. Show the code large and copyable, a clear waiting state, cancel, and failure with retry. Other hosts (GitLab, Bitbucket, any git URL with a token) are a secondary path, not hidden in a disclosure.
2. **Choose a repository.** Searchable list from the person's GitHub installations. Per repo: full name, private/public, default branch, and whether the app can push (read-only repos can be added but not published to). States: already added (but another folder may still be addable), archived, and "repository missing? install the app on it" (opens GitHub). The list may be truncated: say so and offer adding by URL. Loading, empty and error states.
3. **Set up the site.** Branch (defaults to the repo's default), optional **folder** for monorepos (explain it cannot be changed later), and a name. Make the monorepo case easy to understand without cluttering the common one.
4. **Cloning.** Runs in the background so the person can keep using the app. Steps: validating, cloning, checking, registering; no byte counts exist, so show steps, not a percentage. Cancel anywhere. Show progress on the Home site card and in the sidebar, not only on this screen. Failure shows a plain reason and a retry (not installed on the repo, no access, offline, bad URL, token rejected).
5. **What we found** (new). After cloning the core detects the generator (Hugo, Zola, Jekyll, Astro, Eleventy) and proposes collections and the media folder from the repository. Show this as a confirmation: "Hugo site, 3 collections (Posts, Pages, Notes), images in static/images", each editable later in Settings. Handle "nothing detected": offer to start with a blank setup. End by opening the site (its Overview, or its first collection).

Also design **offline** (adding needs a connection: say so, keep what was typed), the **second site** case (sites already exist; this is a sheet or page launched from the sidebar, with the way back), and **narrow widths** (the same flow must work in a phone-sized layout later).

## Principles

- Keyboard first: every step reachable and completable without a mouse; visible focus; WCAG AA contrast.
- One decision per step, with the primary action obvious; the person can always go back without losing input.
- Plain language, no git jargon on the happy path (say "folder in the repository", not "sparse checkout").
- Show what is happening and what was found; never a silent spinner.

## Deliver

Desktop frames for each step in light and dark, the first-run and "add another site" entry points, every state listed above (loading, empty, error, offline, read-only, already added, cancelled, success), and a short note on motion for the step transitions and the progress. Use the existing components and tokens where they fit, and call out any new ones you introduce.
