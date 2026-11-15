# 0008: Reading a site's schema from a git revision

- Status: accepted (2026-11-15, revised the same day after review)

## Decision

**A file view of a revision.** `gitsync.Repo.FS(rev)` returns an `io/fs.FS` over one commit's tree, so any package that reads a site through `fs.FS` (`core/schema` first) can read a clone. It follows ADR 0003: it reads the object database only, with no worktree and no network. Its rules:

- It implements `fs.ReadDirFS` and `fs.StatFS`. Listings are sorted by name (git orders folders differently). Paths must be valid `fs.FS` paths.
- A file whose blob was left out of the partial clone is listed and can be stat'ed, with size 0, but opening it fails with `gitsync.ErrBlobNotLocal`. The view never fetches.
- Symlinks and submodules are reported as such and are never followed or opened. A repository cannot point a reader outside itself.
- Tree entries whose name is not one path part (empty, `.`, `..`, or holding `/` or a NUL byte) are left out, and of several entries with one name only the first is kept. Only a hand-written tree has these.
- A revision is a full lower-case hash; anything else is `ErrNotFound`.
- Files stream from the blob, so a reader that stops at a limit does not load a large file.
- Each folder's tree is read from the object database once per view and kept, so walking a large site is linear in its size.
- The view is a snapshot of its revision. It must not be used while another goroutine writes to the repository; `core/api` holds the site's lock for the whole read.

**An offline view is enough for schemas.** `core/api` clones with `blobLimit` = 1 MiB. `core/schema` refuses config files over `MaxConfigBytes` (1 MiB) and skips content files over `MaxSampleBytes` (256 KiB). The clone leaves out blobs of 1 MiB **or more**, so a blob that is not local is one the schema package would refuse for its size anyway, with one exception: a config of exactly 1 MiB is within `MaxConfigBytes` but is not local. Either way a config that large is an error naming the file, never a silent fallback to inference.

**The API.** `GetSchema(siteID)` runs `schema.Load` and `ProposeSchema(siteID)` runs `schema.Infer`, both over the last synced revision of the publish branch. Neither takes a context or touches the network; the UI calls `Sync` first when it wants the remote's latest. `ProposeSchema` ignores config files, so a proposal can be offered next to a broken or foreign config.

**One set of schema types.** `api.Schema`, `Collection`, `Field`, `FieldType`, `Format` and `SchemaSource` are aliases of the `core/schema` types. The Wails generator follows the aliases and emits the models under `bindings/.../core/schema`. `@pressroom/bridge` declares its own plain TypeScript types, and the desktop bridge copies the generated classes into them.

## Consequences

- `core/content` can list and read entries through the same view. When it needs a file over the blob limit (an image, a very large post) it must fetch the blob itself with `Repo.FetchFile`.
- `blobLimit` in `core/api` must stay at or above `schema.MaxConfigBytes` and above `schema.MaxSampleBytes`. Lowering it would make ordinary configs unreadable offline.
- Because the API's schema types are the `core/schema` types, changing an exported field there is an API change: hard rule 8 applies (regenerate bindings, update the bridge).
- A schema is recomputed on every call; there is no cache per revision yet.
- Errors reach the UI as messages. A broken config's message names the file and line, but the UI cannot yet tell error kinds apart; error codes across the bridge are a separate piece of work.
- Schemas of draft branches are not served; `GetSchema` reads the publish branch only.
- `SaveSchema` (writing `pressroom.yml`) is not built.
