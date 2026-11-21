# Destinations and Micropub: plan

Spec: docs/superpowers/specs/2026-11-22-destinations-and-micropub-design.md. Test-first; a commit per task; `pnpm bindings` after core/api changes.

1. **Go interface + registry.** Test first: `Schema.CrossKeys`, `BuildText` limit 0. Then `crossDest` with Bluesky and fediverse implementations; `crossState`, `autoCrosspost`, `crossPost`, `PreviewPostTemplate`, `withoutLinks`, key-clash checks loop over it. Proof: existing crosspost/bluesky/fediverse tests unchanged and green.
2. **UI descriptor.** `destinations.ts`; `CrosspostDialog`, `PublishReview` names and Open web rows read it. Proof: existing UI tests unchanged and green.
3. **core/micropub + fakemicropub.** Client `Config(ctx)`, `Create(ctx, Post) (location)`; tests against the fake: bearer required, 401 refused, 201 + Location, 202, form fields (content, name, category[]), no Location is an error.
4. **Schema `micropub.yml`.** Parse/validate/marshal/load (`Schema.Micropub`, `MicropubError`), key `crosspost` refused, token check via `CheckTemplateTokens`, `CrossKeys` includes it.
5. **API.** Accounts (`ListMicropub`, `AddMicropub(endpoint, token)`, `RemoveMicropub`, signed-out), site settings (`Get/Save/DisableMicropubSettings`), `crossDest` implementation (describe, post with pending Location), `PreviewMicropubPost`, `PostEntryToMicropub`, duplicate drops its link. Tests with fakemicropub: auto-post once, retry after failed link commit writes the link only, signed-out, ask mode, skip.
6. **Bridge + UI.** Types, Wails adapter, fake bridge; Settings › Services "Micropub accounts"; Open web row; `MicropubPost` dialog; panel options (title, tags) and no-limit preview; tests.
7. **Docs.** ADR 0058, AGENTS.md, handoff.
