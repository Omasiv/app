# 0086: Hugo YAML and JSON configs

- Status: accepted
- Date: 2026-12-18
- Supersedes, in part: ADR 0084 decision 1 (Hugo's YAML and JSON configs are reported as not supported). They are read here,
  and YAML is edited; JSON is read but not edited.
- Related: ADR 0084 (Hugo and Zola settings in the config), ADR 0006 (the frontmatter editor and its read-back), ADR 0085
  (Jekyll's YAML config is already edited the same way).

## Context

Hugo accepts its config as TOML, YAML or JSON, in `hugo.*` files (and `config.*` for the older names). ADR 0084 supported
TOML only. A Hugo site with a YAML config got no feed settings from the app.

The frontmatter editor edits YAML and TOML line by line, and it refuses to edit JSON (its JSON form is read-only).

## Decision

1. **Config files.** For Hugo the app reads, in this order: `hugo.toml`, `config.toml`, `hugo.yaml`, `hugo.yml`,
   `config.yaml`, `hugo.json`, `config.json`. The first one present is the config.
2. **Reading by format.** The file's extension sets the decoder: TOML, YAML (`yaml.v3`), or JSON (`encoding/json`). The
   settings the app reads are the same for all three: `disableKinds`, `enableRobotsTXT` and `title`.
3. **Editing YAML** works as for TOML and Jekyll (ADR 0084, ADR 0085): the file is wrapped in `---` delimiters, the changed
   keys are set, and the wrapper is removed. The result is read back before it is saved.
4. **JSON is read, not edited.** The app shows the settings, and a status says the file is read-only. A save that changes
   a setting in a JSON config is refused with `invalid`. A save that changes nothing succeeds with no draft, so the shell can
   save the form it opened without error.
5. **The status says whether the config is editable** (`editable` in `ConfigFeedStatus`). A shell disables the form for a
   JSON config.

## Consequences

- A Hugo site with a YAML config can turn its feed, sitemap and robots.txt on or off, and set its title, as a TOML site can.
- A Hugo site with a JSON config can see its settings but not change them from the app. Changing JSON by hand is the way
  to change it.
- Zola stays TOML only; Zola's config format is TOML.

## Verification

- `go test ./sitefeed -run "HugoYAML|HugoJSON"`: a YAML config is read and edited with its other lines kept; a JSON config is
  read, a change to it is refused, and an unchanged save succeeds.
- `go test ./bridge -run "HugoYAML|HugoJSON"`: a YAML config's save goes to the draft, is published, and reads back.
