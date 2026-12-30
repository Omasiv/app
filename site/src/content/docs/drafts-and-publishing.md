---
title: Drafts and publishing
description: How drafts, sync and publishing work, and how to restore an earlier version.
order: 3
group: Start here
---

## Writing saves a draft

Omasiv saves as you type. The first change to a published post makes a draft of it, and the site stays as it is.

A draft is a branch in your repository. It is on your device until you sync, so writing works without a connection.

## Sync takes drafts to your other devices

**Sync** gets what is new on the host and sends your drafts. The button's arrows say which of the two is waiting.

If a file changed in two places, Omasiv shows both versions and you keep one. Nothing is sent until you choose.

## Publish shows the changes first

**Publish** opens a review:

- what has to be fixed, such as a required field that is empty
- each line and field that changes
- the pictures that go along
- the [cross-posts](/docs/cross-posting/), if the site has any

Then the draft becomes one commit on the branch your site is published from, and your host builds the site as it always does.

To publish several drafts together, use **Changes to publish** on the site's page. Each keeps its own commit, and they go out in one push.

## Follow the deploy

Connect your deploy host in the site's settings, and Omasiv shows each build with its log.

## Restore an earlier version

A post's **History** has its earlier versions. The one you restore takes the place of your draft. The site changes only when you publish.
