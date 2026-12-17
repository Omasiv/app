# File over App

omasiv follows **File over App** as closely as it can. Every decision that touches data should
ask whether it keeps the user's data in files they own, in formats another tool can read, and
whether the app can be replaced without losing anything.

In practice:

- **Your content is files.** Entries, pages, notes, saved items and subscriptions are plain text
  (Markdown, YAML, OPML) in a git repository. Nothing the user writes is stored only in an app
  database.
- **The format comes first.** A new kind of data gets a documented, versioned file format before
  it gets a screen. An app that reads the format today and a tool written tomorrow must both be
  able to read it.
- **Git is the sync layer.** Devices share content through the repository's remote (ADR 0002),
  not through a service of ours. A user can clone the repository and open it with any editor.
- **Device-only state stays small and replaceable.** Cache, fetched copies and per-device marks
  live under the data directory and can be deleted without loss. Anything the user would miss is
  in the repository.
- **Secrets stay out of files the user shares.** Tokens and keys live in the platform's secret
  store (ADR 0011). A repository, an export or a backup never contains them.
- **The core never owns the user's data.** The Go core reads and writes files the shell points it
  at. It does not keep a private copy, and a shell can be swapped without a migration.

Where a feature cannot follow this rule completely, the ADR that adds it says so and why. A
deviation is a decision to record, not a default to drift into.
