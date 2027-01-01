---
title: How Omasiv works
description: Git does the syncing, your files stay files, and there is no server.
order: 10
group: Reference
---

## Your files come first

Posts, notes, maps and feed lists are plain files in formats that other tools read: Markdown, YAML and OPML. An edit changes only what it has to, and the rest of the file stays as it was.

If you stop using Omasiv, there is nothing to export.

## Git does the syncing

Omasiv talks to your git host directly. Your content does not pass through a server of ours, because there is none.

| In the app | In git |
|---|---|
| Typing in a post | Commits on a draft branch, `omasiv/drafts/<collection>/<post>`, on your device |
| Sync | A fetch, then one push of your drafts |
| Publish | One commit for each post on your site's branch, and one push |

`omasiv` in the branch name is a folder you can change when you add the site.

## Sign-ins

Tokens and passwords are in the system's keychain. They are never written to a repository, to a git setting or to a log. With iCloud sync on, most sign-ins move to iCloud Keychain, which Apple encrypts end to end. A Bluesky sign-in stays on its device.

## iCloud

iCloud sync is off until you turn it on. It syncs your list of sites, accounts and pinned collections, the queue of cross-posts with the text of each, and which posts you have read in the Reader. The posts on your site are not in it.
