# Copy an entry to another connected site

Status: approved by the user on 2026-11-28. M7 owned-site cross-posting; scope in `docs/m7.md`.

## Intent and agreed behavior

An independent **Copy to another site…** entry action prepares a new draft in another connected site. The author chooses the destination site and collection, reviews automatically suggested field mappings, supplies missing required values, chooses media handling, and optionally attributes the source through a canonical field. They then edit and publish the destination draft through the existing workflows. Subsequent edits to either entry never propagate to the other.

Agreed with the user:

- This is an independent action, separate from publishing the source.
- The user chooses between retaining source media links and copying media.
- Copied repository media goes into the destination repository's configured media location. Missing configuration is explained; multiple destinations are presented for selection.
- Object-storage media is reused when both sites use the same storage destination. When destinations differ, copy the objects. Offer target choices when multiple or none are configured.
- Suggest compatible frontmatter mappings, allow review, and ask for missing required values.
- Offer the source entry's known public URL as optional canonical attribution through a destination field. Do not insert an attribution paragraph into the body automatically.

The concrete defaults below were included in the approved design; implementation planning supplies their technical interfaces.

## Approaches

1. **Independent reviewed copy:** the selected approach. It works before or after source publication, adapts to the destination schema, and leaves an ordinary draft to review.
2. **Copy as part of source Publish:** not selected; it couples two publishing workflows and makes destination adaptation harder to review independently.
3. **Blind repository-file duplication:** unsuitable across differing frontmatter, collection filename patterns, media layouts and generators.

Use a read-only preparation followed by an explicit create operation. Preparation has no draft, configuration, upload or network-write side effects.

## Entry point and source version

- Put the action in the entry's existing actions menu and command registry, using the same availability rules as duplicating editable Markdown entries.
- Destination must be another connected site, with a writable collection. Show why a site or collection is unavailable. No destination: offer opening/adding a site through the existing flow.
- Prepare from the source's current saved draft when present, otherwise its current local publish-branch version, including held changes. Identify the source version in the preparation result.
- If the editor contains unsaved changes, offer **Save and continue** or cancel; do not silently copy older content or discard edits. Saving uses normal local draft semantics.
- Recheck the pinned source revision and destination schema/base before creation. If either changed in a way that affects the plan, refresh preparation and retain valid user choices for review. Never silently switch source revisions midway.
- The source content and its files are never changed by copying. An explicitly requested save before copying is a separate normal save.

## Review and field adaptation

Review has destination, fields, media and attribution sections, followed by **Create draft**. The author may change the destination before creation. Show the generated filename and any conflicts before committing.

- Suggest mappings by exact field name and compatible type, recursively for supported structured values. Keep meaningful values such as false, zero and empty lists. Do not guess from similar display labels or coerce incompatible values silently.
- Compatibility is conservative: equal scalar types, string/text interchange without content conversion, select values that exist in the destination options, lists with compatible item types, and recursively reviewed objects. Markdown maps to Markdown; image values participate in media adaptation. Raw fields require explicit review. Relation/ref fields (including lists) are not automatically copied merely because their types match: their values must resolve against the destination collection/data file before inclusion.
- The author can change a mapping, edit a destination value or omit an optional field. Initialize unmapped fields using existing new-entry initialization behavior; the schema has no configurable default-value property, and adding one is outside this feature. Validate the resulting values using the destination's existing required/enum/type/range rules.
- Show unmatched source fields as omitted with an explanation; do not dump unknown source frontmatter into the destination. Preserve explicitly reviewed structured values without flattening them.
- A destination field must not receive multiple source mappings without an explicit resolution.
- Drop publishing/integration identity and delivery metadata: atproto identifiers, Mastodon/Micropub/dev.to post records, Outbox records, source draft branch identity and source-specific delivery state. The destination becomes an independent entry. Preserve ordinary user-authored content only through reviewed mapping.
- Dates follow compatible source mappings when selected; otherwise use existing destination new-entry initialization. Destination filename patterns use the final reviewed values and slug.
- Destination path collisions block creation until the author chooses another slug/path; never overwrite an existing entry or draft. Same-site duplication remains the existing Duplicate action.

## Canonical attribution

- If a reliable source public entry URL is known, suggest it and let the author omit it.
- The current schema has no universal canonical-field semantic or distinct URL field type. Use an explicit destination-field choice in review, with conservative suggestions for compatible string fields. Do not silently invent `canonical`, change the destination schema or assume its generator consumes an arbitrary field.
- Without an appropriate field, explain that canonical attribution is unavailable until the destination is configured; the author can continue without it. Never inject text into the body as a fallback.
- Proposed availability rule: the source must have a counterpart on its local publish branch, a configured public base, and a reliable address computed from that counterpart. A renamed or new unpublished draft alone does not establish a public source URL. This is local evidence, not a claim that a deployment has been verified; this flow performs no live-site probe. Otherwise disable source-URL attribution and explain why.

## Media inventory and choices

Preparation inventories supported Markdown image/attachment references, media-valued mapped fields, and referenced supported page-bundle assets against the pinned source tree and configured media targets. Do not recursively copy unrelated bundle files or nested entries. Distinguish repository files, managed object-storage objects and unrelated external URLs. Present copy/reuse/unresolved counts and affected target groups.

The user chooses **Keep source links** or **Copy media** as the initial policy. Review may show explicit per-group exceptions: for example, copy private repository assets while retaining existing public links. No exception is silently enabled. Preserve unrelated external absolute URLs by default; downloading arbitrary external hosts is outside this initial feature.

### Keep source links

- Preserve absolute public links. Resolve supported relative media references against the source's known public entry/site URL so they still refer to source assets from the destination.
- If an asset has no resolvable public source URL, flag it as unresolved and require a copy destination or an explicit reference correction. Never claim success while leaving a known broken local path.

### Copy repository media

- Repository files go to an explicitly configured repository media target of the destination. An inferred/guessed target is not sufficient for this operation.
- One eligible target can be suggested visibly. Multiple eligible targets require a choice per source/media group; reuse the choice for all assets in that group. Respect destination media-field restrictions.
- No eligible repository target: explain the missing configuration and offer configuring destination media, retaining resolvable source links, or cancelling. Do not silently switch repository media to object storage or create a guessed folder.
- Include copied bytes and the rewritten entry in the destination draft tree, not as held publish-branch uploads. Preserve source file bytes; do not resize or re-encode while copying.
- Use collision-safe names and rewrite only inventoried references to the resulting public or bundle-relative paths. Never overwrite an unrelated asset. Deduplicate by source asset and chosen destination target, so incompatible field target restrictions are respected.

### Object storage

- Identify a storage destination by its effective normalized endpoint/provider and bucket, plus the referenced object's actual key and usable public URL. Resolve an omitted schema endpoint from the bound storage identity. Unknown or unequal endpoints are conservatively different; do not guess provider alias equivalence. Sharing a saved credential identity alone does not establish that two targets use the same storage destination; different buckets still require copying.
- When both sites can use the same existing object, reuse it without a write, even when their configured upload prefixes differ. Retain a public URL that reaches the actual object; do not rewrite to a destination prefix where the object does not exist.
- Different object-storage destinations require an eligible configured object-storage target and credentials selected through the existing keychain binding flow. Multiple eligible targets require an explicit choice. None: explain and offer configuration, retaining public links, or cancellation.
- Read managed source objects through authenticated storage clients where necessary. Copy original bytes to collision-safe destination keys, using provider-side copy only when actually supported and authorized; otherwise transfer through the core storage abstraction.
- Use a dedicated bounded asset-read/transfer capability rather than the existing image-preview API. Initial engineering limits are 20 MiB per copied asset and 100 MiB total per operation; enforce them before writes where sizes are known and while reading otherwise. Exceeding them is an actionable blocking diagnostic, not silent omission.
- Report inaccessible/private assets and missing credentials before creation where possible. Unsupported assets must be resolved explicitly, never omitted silently.

### Reference fidelity and limitations

Use parsed references and source spans rather than broad string replacement. Preserve query strings/fragments and unrelated Markdown text. Rewrite relative non-media links to source content to known absolute source URLs when possible; do not imply those linked entries were copied too.

Generator shortcodes, raw HTML, CSS URLs and other unsupported reference forms must be detected where feasible and disclosed as portability warnings requiring explicit acknowledgment before creation. Known missing or unresolved supported assets block creation until corrected. This distinguishes an unverified generator construct from a known broken reference. Do not pretend arbitrary generator syntax has been converted. Existing read-only/unsupported-source rules, including unsupported MDX, remain in force.

## Creation, retry and failures

- **Create draft** is the only mutating action in this flow. Creating the draft never publishes it, pushes git, triggers another destination's Outbox, or modifies the source repository.
- New core orchestration owns source snapshots, mapping validation, reference adaptation and destination writes. Do not chain existing UI uploads: UploadMedia may write held publish-branch changes or object storage, which does not provide the required draft boundary.
- Construct entry plus repository media as one local destination draft update. Use normal destination author identity, frontmatter format, slug/path generation and validation. Core stays worktree-less, OS-free and cgo-free.
- Cross-site operations are not cross-repository transactions. Object-storage writes also cannot be atomic with git. Preparation must explain that choosing storage copy requires network access, even though draft creation itself is local.
- Use an operation identity and durable local receipt to make repeated confirmation or a lost response reopen the same created draft rather than create duplicates, including after app restart. Pin the reviewed source/destination payload to that identity; reject reuse with a different payload. A deliberate second copy gets a new operation identity. If a completed draft was subsequently published or deleted, report that outcome instead of recreating it. Receipts are local operation state, not metadata copied into the author's frontmatter.
- Object writes must use operation-owned collision-safe keys and retry bookkeeping. On failure, expose what was uploaded and allow retry without creating a second draft or overwriting unrelated objects. Only clean up objects proven created by this operation, best-effort; never delete reused objects or objects belonging to another operation.
- Revalidate destination base/path before final commit. If local draft commit fails after object uploads, preserve retry bookkeeping and report the incomplete operation. Do not return a successful draft result.
- Double clicks are blocked while creating, and core idempotency covers retries beyond the UI. Successful creation opens the destination editor and refreshes its draft list; the source remains independently available.

## API and UI boundaries

Proposed API shape (names and final types belong to implementation planning): prepare a copy plan with source/version, destination/schema, mapping suggestions, asset inventory and diagnostics; validate reviewed choices; create idempotently from a pinned reviewed plan, returning a destination DraftRef and copy/reuse/warning results.

All public types are JSON-serializable under core/api. Regenerate committed bindings and update ui/bridge plus desktop's bridge adapter in the same change. Shared UI uses Dialog/fields/notices/commands from the existing component packages; missing reusable pieces get tests and gallery entries. Do not add raw screen controls or global keyboard listeners.

## Validation requirements

- Pure mapping tests: compatible and incompatible types, nested data, false/zero/empty values, defaults, required fields, metadata exclusion and canonical selection.
- Golden reference/frontmatter tests: Markdown inline/reference links and images, mapped media fields, bundle paths, repeated refs, fragments, collisions, unsupported syntax, byte-identical source and unrelated text.
- In-process git/API tests: local-only draft creation, one draft update including assets, source unchanged, destination collisions/stale versions, held changes, local checkouts, retry/lost response and no publication/Outbox side effects.
- Fake object-storage tests: shared bucket reuse without upload, differing buckets/endpoints, prefixes, missing/multiple targets, credential failures, transfer retries and partial failure without destructive cleanup. No external network in unit tests.
- UI flow tests: independent action, destination changes, field corrections, both media choices, target/configuration choices, optional canonical field, busy/retry and successful destination navigation.
- Required integration checks: bindings, Go/UI tests, typechecks, vet, mobile-safe build, formatting and running-app visual review of the new flow.

## Non-goals

Automatic publication, bulk/multi-destination copying, persistent mapping presets, ongoing synchronization, later update propagation, arbitrary external-media crawling, generator-template conversion, and automatic destination configuration changes are outside this first implementation.
