---
title: Media
description: Where images are stored, how they are resized, and how the image editor fits in.
order: 6
group: Guides
---

Images you add land in the folder your site expects, named and linked for you.

## Where images go

omasiv takes the media folder from your config. It reads `media` in `omasiv.yml` or `.pages.yml`, or `media_folder` and `public_folder` in a Decap config. With none of these, it looks for an existing `static`, `public` or `assets` images folder, and tells you that the folder was guessed.

## Storage, width and metadata settings

In `omasiv.yml`:

- `storage` is `repo` (the default) or `s3`. With `s3` you give an `endpoint`, `bucket`, `region` and a public URL.
- `max_width` shrinks wider images when you add them.
- `strip_exif` removes camera metadata. It is on by default.

## Image editor

The image editor works on an image before it goes into your entry. For object storage, edits are written back to the bucket.

## Previews show draft images

The entry preview reads images through the app, so images in a draft show before you publish.
