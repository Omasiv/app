# 0004: Config formats and precedence

- Status: accepted (2026-11-13)

## Decision
Read `omasiv.yml` (our format, renamed with the product) > `.pages.yml` (Pages CMS) > Decap/Sveltia `config.yml` > inferred schema. Never require users to adopt our format; offer to write `omasiv.yml` from an inferred or imported schema. JSON Schema lives in `spec/omasiv.schema.json`.
