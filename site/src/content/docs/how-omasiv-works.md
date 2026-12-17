---
title: How omasiv works
description: Git is the sync layer. Drafts live on branches, publish is one commit, and there is no server.
order: 10
group: Reference
---

omasiv is a desktop app for editing the Markdown of a static site. You point it at a repository on GitHub, GitLab, Bitbucket or any other git host. It then edits Hugo, Jekyll, Astro, Eleventy or Zola content through proper fields.

## Git is the sync layer

There is no omasiv server. The app talks to git directly, and your content stays in your repository. Removing the app does not affect the content, which remains Markdown in a repository you own.

## Save, sync and publish

Each action does one thing:

- **Save** makes a local commit on a draft branch, named `<prefix>/drafts/<collection>/<slug>`. Saving never touches the network.
- **Sync** fetches once and pushes once for all drafts that are ahead. It runs in the background, in batches.
- **Publish** is the one write that goes to the host on request. It squashes the draft into a single commit on the publish branch and pushes it in one push, which also deletes the draft branch. If you are offline, publish becomes a queued request.

Drafts are written by one person at a time, so conflicts are rare. When one happens, you choose per file.

## Where tokens are stored

Access tokens are stored in the operating system keychain. They are never written to `.git/config`, to logs or to fixtures.
