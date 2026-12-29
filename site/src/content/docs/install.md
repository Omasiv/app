---
title: Install
description: Get the Mac beta, check the file, and see what you need first.
order: 1
group: Start here
---

Omasiv runs on macOS 14 or later, on Apple silicon and Intel. Versions for the iPhone and the iPad are coming.

## Install it

1. Get the disk image from the [download page](/download/).
2. Open it and drag Omasiv to Applications.
3. Open Omasiv and [add your site](/docs/add-a-site/).

The app is signed and notarized by Apple.

## Check the file

Each release has a `SHA256SUMS` file. Compare its line for the disk image with what this prints:

```sh
shasum -a 256 ~/Downloads/omasiv-*-macos.dmg
```

## What you need

- A static site made with Astro, Eleventy, Hugo, Jekyll or Zola.
- Its repository on GitHub, GitLab, Bitbucket or any git host with an https address.
- For the [live preview](/docs/live-preview/), the site's generator on your Mac. Nothing else needs it.

## When something goes wrong

This is a beta. [Open an issue](https://github.com/Omasiv/app/issues) and say what you did just before. Leave out tokens and private text.
