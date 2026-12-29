---
title: omasiv.yml
description: The settings file of a site, for when you want to write it by hand.
order: 9
group: Reference
---

`omasiv.yml` is in the root of the site's repository. You don't need one: without it, Omasiv works out the settings from the site. The app writes it when you change a site's settings.

```yaml
version: 1
public: public
media:
  - name: images
    input: public/images
    output: /images
    maxWidth: 1600
collections:
  - name: walks
    label: Walks
    path: src/content/walks
    filename: "{slug}.md"
    url: /walks/{slug}/
    view:
      fields: [date, tags]
      default: { sort: date, order: desc }
    fields:
      - { name: title, type: string, required: true }
      - { name: date, type: date }
      - { name: cover, type: image }
      - { name: tags, type: list, of: string }
```

## The top of the file

| Key | What it is |
|---|---|
| `version` | Always `1`. The file is not read without it |
| `public` | The folder that the site serves from its root. `.` is the repository's root |
| `media` | Where pictures and files go. The first is the default |
| `collections` | Groups of posts or pages, each in a folder |
| `files` | Single files, such as a page or a data file |

Keys that Omasiv does not know are ignored.

## A collection

| Key | What it is |
|---|---|
| `name`, `path` | Required: a name, and the folder with the posts |
| `label`, `icon` | How it shows in the sidebar |
| `filename` | The name of a new file. It can use `{slug}`, `{year}`, `{month}` and `{day}` |
| `url` | The address of a post on the site, such as `/walks/{slug}/` |
| `format` | `yaml-frontmatter`, `toml-frontmatter` or `json-frontmatter` |
| `view` | The list's columns, and the order it opens in |
| `fields` | What each post has |

## A field

Each field has a `name` and a `type`. The types are `string`, `text`, `markdown`, `number`, `boolean`, `date`, `datetime`, `select`, `list`, `image`, `object`, `relation`, `ref` and `raw`.

- `select` needs `options`.
- `list` can say what its items are with `of`, or with `fields` for a list of objects.
- `object` needs `fields`.

These are the rules a field can have: `required`, `min`, `max`, `pattern` and `unique`. `message` is your own text for when one is broken. A post that breaks a rule can't be published.

## Media

`input` is the folder in the repository, and `output` is its address on the site. `maxWidth` is the largest width that added pictures are made at.
