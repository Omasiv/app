---
title: Maps
description: Mind maps over your entries, notes and tags, stored as plain files in your Library repository.
order: 9
group: Guides
---

A map shows how your writing connects. Nodes can be entries, Library notes, saved items and tags.

## How connections are found

omasiv finds connections from explicit links and shared tags, and states the reason for each one. You can also draw your own. Discovered and manual connections stay in separate layers, so refreshing a map keeps your edits.

## Where maps live

A map is a folder in your Library repository, `maps/<id>/`, holding `index.md`, `map.yml`, `layout.yml` and `discovered.yml`. It stays readable without the app.

You open maps from the Maps tab in the Library. You can change the scope of a map after you create it.

## Export to SVG and Mermaid

Export writes an SVG and a Mermaid flowchart to `maps/<id>/renders/` in one local commit.

Turning a planned node into a draft is not built yet.
