# M5c Identities Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The app manages identities in two groups: **git identities** (today's accounts, plus a label, an avatar and an optional commit author name and email) and **object storage identities** (provider accounts: endpoint, region and keys). Each site uses one git identity and can upload to several named media targets. Each S3 target is bound on this device to a storage identity. A Settings screen manages both groups. **Atproto identities** are reserved but deferred: a placeholder tab and a reserved kind, and no code.

**Architecture:**
- Git identities stay the `Account` type in `core/api`. Only the interface says "git identity"; renaming the type would churn every binding for no behaviour change.
- New `StorageIdentity` records sit in `storage.json` next to `accounts.json`, with keys in the keychain under `storage:<id>`.
- The site config's media becomes a list of named targets. Image and rich-text fields can name one; the first is the default.
- `SiteSummary` gains device-local `StorageBindings` (media name → storage identity). They live in `sites.json` and are never committed.
- `AddMedia` takes a media name.
- Today's per-site S3 keys (`media-s3:<siteID>`) are migrated into a storage identity once, at start.

**Tech stack:** Go (`core/api`, `core/schema`, `core/hosts`), React and TypeScript, Vitest with the fake bridge.

**User decisions (2026-11-17):**
- A storage identity is a provider account: endpoint, region and keys. Bucket, public URL and prefix stay in the site config.
- A site can have several storages through named media in the config.
- A git identity gains a display label, an avatar, and a commit author name and email override.
- Identities are managed on a Settings screen.
- Atproto is deferred.

## Decisions made in this plan (flag in review)

1. **No type rename.** `Account` stays as it is in code and bindings. The interface and docs call it a "git identity". ADR 0015 records the mapping.
2. **Endpoint lives on the identity.**
   - An S3 media target in the config names `bucket`, `publicUrl`, `prefix` and, optionally, `endpoint`.
   - If the config gives an endpoint and the bound identity's endpoint differs, the binding is refused with a message naming both.
   - Configs written for M5b (which put `endpoint` and `region` in the config) keep working: those values are used when the identity has none.
3. **Auto-binding.**
   - If exactly one storage identity matches an S3 target's endpoint (or there is exactly one identity and the target names no endpoint), the first upload binds it and says so.
   - Otherwise the upload asks the user to choose an identity or add one.
4. **Removing an identity that is in use is refused.** The message names the sites that use it, for both git and storage identities.
5. **Avatar.**
   - GitHub sign-ins record `avatar_url` from `/user` at sign-in and on refresh.
   - Token accounts on other hosts have no avatar, so the interface shows initials.
   - The avatar is a URL loaded by the webview. Nothing is cached in the core.
6. **Author override.**
   - `commitAuthor` uses `AuthorName` and `AuthorEmail` when they are set, and falls back to today's rules otherwise.
   - An email must contain `@`, and both fields are trimmed.
7. **Migration of M5b keys.**
   - At `New`, each `media-s3:<siteID>` secret becomes a storage identity labelled "S3 keys from <site name>", using the endpoint of that site's first S3 target.
   - The site's S3 targets are bound to it and the old secret is deleted.
   - This is idempotent, and a failure leaves the old secret in place.
8. **Atproto.** The storage-kind enum reserves nothing. A separate `Identity` group is not built yet. The Settings screen shows an "Atproto (coming later)" tab with no controls.

## Global Constraints

- Hard rules apply:
  - `core/` stays cgo- and OS-free.
  - Secrets go only through `core/secrets`. They never appear in JSON files, errors or logs, and `StorageIdentity` never holds keys.
  - No network in unit tests.
  - API changes come with bindings, both bridges and the fake bridge in the same commit.
- `sites.json` and `accounts.json` stay readable after the upgrade: new fields are optional.
- Interface: functional and tested, not polished. Branch `m5c/identities`, commit bodies end with `M5`.

## Review Focus

1. **Keys never leave the keychain.** `storage.json`, `sites.json`, API results and error messages contain no access key or secret. Test: `TestStorageIdentityNoSecretsOnDisk`.
2. **Migration.** A data dir with `media-s3:site1` → one storage identity, the site's S3 targets bound to it, the old secret gone, uploads still work. Running it a second time changes nothing. Test: `TestMigrateMediaKeys`.
3. **Removing identities in use.** A storage identity bound to a site, or a git account used by a site → refused, with the site named. Tests: `TestRemoveStorageInUse`, existing account test extended.
4. **Choosing the target.**
   - A field with `media: covers` uploads to `covers`.
   - The body uses the default target.
   - An unknown name is a clear error, not a silent fallback.
   - Test: `TestAddMediaNamedTarget`.
5. **Author override.** A commit after setting an author name and email shows them. Clearing them returns to the host default. Test: `TestCommitAuthorOverride`.

---

### Task 1: schema — named media targets

**Files:** `core/schema/media.go`, `schema.go`, `pagescms.go`, `pressroom.go`, `decap.go`, `load.go`; tests.

- `Schema.Media []Media` (was `*Media`); `Media.Name string` (`"default"` when unnamed); first = default. `Field.Media string` (image and markdown fields; `.pages.yml` `options.media`, `pressroom.yml` `media:` on a field).
- `.pages.yml`: keep all list entries, not just the first, and remove the "only the first is used" warning.
- `pressroom.yml`: `media:` is either a mapping (one target) or a list of named targets. `S3Config.Endpoint` and `Region` become optional.
- Validation:
  - Names must be unique.
  - A field's `media` must name a target, otherwise `ErrConfig` naming the field.
  - An s3 target needs `bucket` and `publicUrl`.
- `guessMedia` returns a one-element list.

- [ ] Failing tests (lists from both configs, a field's media option, an unknown name, duplicate names, s3 without an endpoint) → implement → update the M5b callers so they compile → `go test ./core/...` → commit "Read named media targets from site configs".

### Task 2: git identities — label, avatar, author

**Files:** `core/api/api_types.go`, `api_accounts.go`, `content_save.go` (`commitAuthor`), `api_signin.go`/`credentials.go` (avatar on sign-in and refresh), `core/hosts` (user `avatar_url`); tests.

- `Account` gains `AvatarURL`, `AuthorName` and `AuthorEmail`, all optional.
- `UpdateAccount(id string, u AccountUpdate) (Account, error)`. `AccountUpdate{ Label, AuthorName, AuthorEmail *string }`: nil = unchanged, "" = clear (except Label).
- `RemoveAccount` refused while a site uses it, with the site named. Today it is already refused; the message gains the names.

- [ ] Failing tests: `TestCommitAuthorOverride`; `UpdateAccount` validation (a bad email, an empty label); a GitHub sign-in through `fakegithub` stores `avatar_url`. Then bindings, bridges, fake → commit "Give git identities a label, avatar and commit author".

### Task 3: storage identities

**Files:** create `core/api/storage.go`, `storage_test.go`; modify `api.go` (load and save `storage.json`, run the migration in `New`).

- `StorageIdentity{ ID, Label, Kind /* "s3" */, Endpoint, Region, CreatedAt, AccessKeyHint /* last 4 characters of the access key, for recognising it */ }`.
- `AddStorage(req AddStorageRequest{Label, Endpoint, Region, AccessKey, Secret}) (StorageIdentity, error)`: the endpoint must be http(s); keys are required.
- `UpdateStorage(id, StorageUpdate{Label, Endpoint, Region *string; AccessKey, Secret *string})`: changing keys needs both.
- `ListStorage()` and `RemoveStorage(id)`. Remove is refused while bound, with the sites named.
- `TestStorageIdentityNoSecretsOnDisk` scans the data dir for the key and the secret.

- [ ] Failing tests (CRUD, validation, refused removal, no secrets on disk, `TestMigrateMediaKeys`) → implement → bindings, bridges, fake → commit "Add object storage identities".

### Task 4: site bindings and uploads per target

**Files:** `core/api/media.go`, `sites.go`, `api_types.go`; tests.

- `SiteSummary.StorageBindings map[string]string`, omitted when empty. `BindStorage(siteID, media, storageID string) error`: "" unbinds. It checks that the target exists and is S3, and that the endpoints agree (decision 2).
- `MediaUpload.Media string`: "" = the default target.
- `AddMedia` resolves the target by name:
  - A repo target works as in M5b.
  - An S3 target uses the bound identity's keys, auto-binds per decision 3, and otherwise returns `ErrStorageNotBound` with the target named in a tag: `[media-unbound:<name>]`.
- `MediaStatus` returns `[]MediaTarget{ Name, Storage, Input, Output, Bucket, Inferred, BoundTo /* storage ID or "" */, Default bool }`.
- `GetMedia` looks through the repo targets in config order.
- `SetMediaCredentials` is removed. The migration covers existing users.

- [ ] Failing tests: `TestAddMediaNamedTarget`; S3 upload through a bound identity (`httptest`); auto-bind with one matching identity; an unbound target with two identities → `ErrStorageNotBound` with its tag; an endpoint mismatch refused; bindings survive a restart (reload `sites.json`). Then bindings, bridges, fake → commit "Bind storage identities to sites and upload per target".

### Task 5: Interface — Settings, bindings, upload prompt

**Files:**
- Create `ui/app/src/settings/{Settings.tsx, GitIdentities.tsx, StorageIdentities.tsx, SiteSettings.tsx}` and tests.
- Modify `nav.ts` (screen `settings`, with a tab), `Sidebar.tsx` (a Settings entry), `EntryScreen.tsx` (target per field; the bind prompt replaces the keys dialog), `ui/forms` (an image field passes its `field.media` to `upload`).

- **Settings → Git identities.** A list with avatar or initials, label, host and user name. Edit label and author. Remove (shows the refusal message). Add, through the existing GitHub sign-in or token flows.
- **Settings → Object storage.** A list (label, endpoint, key hint). An add form (label, endpoint, region, access key, secret) and an edit form (keys are blank and replaced only when both are filled). Remove.
- **Settings → This site.** The git identity in use, read-only for now. Each S3 media target with a select of storage identities, "Add new…", and the binding state.
- **Settings → Atproto.** "Coming later."
- **Upload to an unbound target:** a dialog to choose an identity or add one inline, then bind and retry. Every upload waiting on that target shares the one dialog, as the keys dialog did in M5b.
- `MediaHooks.upload(file, media?)`: the image field passes `field.media`, and the body passes nothing.

- [ ] Failing tests (fake bridge): add, edit and remove a storage identity; removal refused shows the sites; bind a target in site settings; the first upload to an unbound S3 target asks once, then succeeds; an image field with `media: covers` calls `addMedia` with `media: "covers"`; edit the git identity's author fields; the Atproto tab shows its placeholder.
- [ ] `pnpm test` → commit "Manage identities in Settings".

### Task 6: Docs

- ADR 0015 "Identities" records decisions 1–8 and the user's choices. Update the `docs/plan.md` API sketch and the M5 row, and AGENTS.md §7.
- [ ] `pnpm test`, `go vet`, the mobile build → commit "Record ADR 0015 identities".

---

## Out of scope (later)

- Atproto identities and integration.
- Re-binding a site to a different git identity (needs a clone credential switch). It is shown read-only for now.
- Storage kinds other than S3-compatible (Cloudinary, Bunny…).
- Sharing identities across devices. They are per device on purpose: keys stay in each device's keychain.
