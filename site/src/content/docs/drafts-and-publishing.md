---
title: Drafts and publishing
description: Saves are local commits on a draft branch. Publish is one commit on your publish branch.
order: 4
group: Getting started
---

omasiv separates three actions so that nothing reaches your live site by accident.

## Save a draft

Saving makes a local commit on a draft branch. The branch is named `omasiv/drafts/<collection>/<slug>`, and you can change the `omasiv/drafts/` prefix in the config. Saving never touches the network, so it works offline.

A draft started on one computer reaches another after a sync, because the draft is a branch in your repository. Each save is a commit, so the history of a draft is ordinary git history.

## Sync pushes drafts in batches

Sync fetches once and pushes once for every draft that is ahead of the host. It runs in the background, in batches.

## Publish makes one commit

Publish is the one write that goes to the host when you ask for it. It turns the draft into a single commit on the publish branch and pushes it in one push, which also deletes the draft branch. Your host then builds and deploys the site as it always has.

If you are offline, publish becomes a queued request and runs when you reconnect.

## Direct saves are held

Direct edits to the publish branch, including settings, are committed locally first. They go to the host when you choose **Push changes** or when you publish, in one push.

## When the host changed the same file

Drafts have one writer, so conflicts are rare. If the host changed the same file, you choose which version to keep for each file.

For the longer explanation, read [How omasiv works](/docs/how-omasiv-works/).
