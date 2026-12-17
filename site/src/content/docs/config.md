---
title: omasiv.yml
description: Every top-level option in the omasiv config file, with the field types it supports.
order: 5
group: Reference
---

`omasiv.yml` lives at the root of your repository. It is optional. Without it, omasiv reads a Pages CMS or Decap config, or infers a schema. Changes you make in the app's settings are written here.

```yaml
version: 1
site:
  name: Field notes
  url: https://example.org
  branch: main
drafts:
  branch_prefix: omasiv/drafts/
media:
  storage: repo
  max_width: 1600
  strip_exif: true
collections:
  - name: posts
    label: Posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - { name: title, type: string, required: true }
      - { name: date, type: date }
      - { name: draft, type: boolean }
```

## Top-level keys

| Key | What it holds |
|---|---|
| `version` | The config version |
| `site` | `name`, `url` and `branch` (default `main`) |
| `drafts` | `branch_prefix`, default `omasiv/drafts/` |
| `media` | Where images go and how they are processed. See [Media](/docs/media/) |
| `collections` | Groups of entries, such as posts or pages |
| `files` | Single files, such as a data or settings file |

## Describe a collection

A collection has a `name`, `label`, `icon`, `path`, `filename`, `format`, `sort` and `fields`.

`filename` is a pattern. An empty value means `{slug}.md`. You can also use `{year}`, `{month}`, `{day}`, `{hour}`, `{minute}` and `{second}`, or a field name such as `{updatedAt}`. A pattern like `{year}/{month}/{day}-{hour}{minute}{second}.md` names entries by time, and `{slug}/index.md` gives each entry its own folder. omasiv never overwrites an existing entry: if the path is taken, creating the entry fails.

## Field types and rules

Each field has a `name` and a `type`, and may set `label`, `required`, `min`, `max`, `pattern`, `unique` and `message`. The types are:

`string`, `text`, `markdown`, `number`, `boolean`, `date`, `datetime`, `select`, `list`, `image`, `object`, `raw`, `relation` and `ref`.

Use `options` for a `select`, `of` for the items in a `list`, and `fields` for the members of an `object`.

## Single files

A `file` entry has a `name`, `label`, `path`, `section` and `fields`. Use it for data files that you edit as one document.
