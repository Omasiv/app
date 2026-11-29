---
title: Add a site
description: Connect a repository or open a local folder, and tell omasiv where your content lives.
order: 3
group: Getting started
---

You need a static site in git. omasiv edits the content of sites built with Hugo, Jekyll, Astro, Eleventy and Zola.

## Connect a repository

Add the site from a repository on GitHub, GitLab, Bitbucket or any other git host. For GitHub and GitLab you sign in in the browser. The app keeps your token in the system keychain: Keychain on macOS, Secret Service on Linux, Credential Manager on Windows. It never writes tokens to `.git/config` or to logs.

Choose the branch your site deploys from, usually `main`. That is the publish branch.

## Open a local folder

If you already have the site cloned, open that folder instead. There is no second clone and no account to connect. omasiv reads the repository in the folder and commits there. Commits use the git identity set for the site, or the repository's `user.name` and `user.email`.

## How omasiv learns your content

omasiv looks for a schema in one of these formats: `omasiv.yml`, `.pages.yml` (Pages CMS) or a Decap config. If it finds none, it infers a schema from your front matter and lets you accept it. Settings you change in the app are written to `omasiv.yml`.

You do not need your generator installed to edit. You need it for the live preview, which runs your own generator.

## Where to go from here

- [Your first draft](/docs/drafts-and-publishing/) covers saving and publishing.
- [omasiv.yml](/docs/config/) lists every option in the config file.
