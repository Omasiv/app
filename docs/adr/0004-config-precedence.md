# 0004: Config formats and precedence

- Status: accepted (2026-11-13)

## Decision
Read `pressroom.yml` (our format, renamed with the product) > `.pages.yml` (Pages CMS) > Decap/Sveltia `config.yml` > inferred schema. Never require users to adopt our format; offer to write `pressroom.yml` from an inferred or imported schema. JSON Schema lives in `spec/pressroom.schema.json`.
