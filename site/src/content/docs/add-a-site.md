---
title: Add a site
description: Connect a repository, and see how Omasiv finds your posts.
order: 2
group: Start here
---

Choose **Add site** on the Sites page.

## Choose the repository

Sign in to GitHub or GitLab in your browser and choose a repository from the list. For Bitbucket and other hosts, paste the repository's https address and a token.

Omasiv asks for the branch your site is published from, usually `main`. If you give the site's live address too, links to your pages work and the site gets its own icon.

The app then makes a copy of the repository on your device, so you can write without a connection.

## How your posts are found

Omasiv looks for these, in this order of preference:

1. `omasiv.yml`, its own settings file
2. The settings of Pages CMS or Decap CMS
3. The site itself: its folders and the fields your posts already have

You do not have to write a settings file. When you change a setting in the app, it goes in `omasiv.yml`. The [reference](/docs/config/) has every key.

## On your other devices

Turn on iCloud sync in the settings, and your list of sites is on your other devices too. The posts themselves come from the repository.
