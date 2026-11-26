# 0058: Cross-post destinations share one interface; Micropub is the third

- Status: accepted (2026-11-22); built (token sign-in; IndieAuth later).
- Builds on ADR 0054 (fediverse), ADR 0055 (Bluesky), ADR 0056 (auto cross-post) and ADR 0057 (post text).
- Spec: `docs/superpowers/specs/2026-11-22-destinations-and-micropub-design.md`.

## Context

Each destination (Bluesky, the fediverse) had its own branch in the cross-post orchestrator, the preview and the link-key checks. A third would have meant a third copy of each. Micropub (Micro.blog and many self-hosted servers) is a small, stable protocol and the next most useful target.

## Decision

**One interface in the core.** `crossDest` (`id`, `describe`, `post`, `rules`) and a registry `crossDests`. `publishAndCross`, `GetEntryCrosspost`, `PreviewPostTemplate` and the removal of link keys on duplicate walk the registry. `Schema.CrossKeys()` and `KeyOwner()` replace the per-service key-clash checks (`keyClash`). The typed per-service API stays, since the Wails bindings need it.

**Micropub.** `.pressroom/micropub.yml`: `endpoint` (https), `url` (the site), `key` (default `micropub`, never `crosspost`) and per-collection `post`, `url`, `template`, `title`, `tags`. Posting is a form-encoded `h=entry&content=…` with a bearer token; `title` also sends `name`, `tags` sends one `category[]` each. A 201 or 202 with a `Location` header is success, and the entry's frontmatter gets `micropub: {url: Location}`. The server sets no length limit, so the text is counted, never cut, and the preview shows a count without a bar.

**Sign-in is a pasted endpoint and access token** (`AddMicropub`). The token is checked with `GET endpoint?q=config` before it is kept (401 or 403 is refused) and lives in the keychain as `micropub:<id>`; `micropub.json` holds only which endpoint it is for. A token the server later refuses marks the account signed out, as for the other services. IndieAuth is a later step.

**No double post.** Micropub has no idempotency key. The `Location` is written to the pending file (shared with the fediverse's) as soon as the response arrives, before the link is committed; a retry after a failed commit writes only the link. Known gap: a crash between the server creating the post and the pending write posts twice on retry.

## Not doing

IndieAuth, media upload, editing or deleting a post, `syndicate-to`.

## Consequences

- API: `ListMicropub`, `AddMicropub`, `RemoveMicropub`, `Get/Save/DisableMicropubSettings`, `PreviewMicropubPost`, `PostEntryToMicropub`; `SiteSummary.MicropubEndpoint`; `PostTemplateInput.Kind` accepts `micropub`, and `PostTemplatePreview.Limit` is 0 for no limit. Bindings, bridge, adapter and fake bridge updated.
- UI: a Micropub row in Settings > Open web (same card panel, plus title and tags options), a Micropub page in Settings > Services, a Micropub post dialog, and Micropub in the Cross-post list and Publish notices.
- Tests: `core/micropub`, `core/internal/fakemicropub`, `core/schema/micropub_test.go`, `core/api/micropub_test.go`, `ui/app/test/settings/Micropub.test.tsx`.
- The UI descriptor table lives in `ui/app/src/crosspost/destinations.tsx`. Each destination adds one descriptor, which supplies its label, settings and status presentation.
