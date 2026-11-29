# 0069: Copy an entry between owned sites

- Status: accepted (2026-11-29)
- Builds on local draft saves (ADR 0032), media targets (ADR 0039), and cross-post destination presentation (ADR 0060).

## Context

An author may maintain several connected sites with different collection schemas and media storage. They need to adapt an existing entry into another site's draft without publishing it or establishing ongoing synchronization.

## Decision

- Copy to another site is an independent entry action. Preparation and review are read-only; confirmation creates one local destination draft. It does not publish, push, enqueue an Outbox delivery, or edit the source.
- Preparation pins the saved source revision and destination schema. Review maps compatible fields, accepts explicit destination values, validates required fields and references, and shows unsupported-content warnings. Delivery metadata configured by either site's cross-post schema is excluded. Canonical attribution is optional and uses a known published source URL and an explicitly selected destination text field.
- The author chooses whether to keep reachable media links or copy assets, with choices per asset. Repository assets copy to explicitly configured repository targets; object-storage assets use explicitly configured object-storage targets. Missing configuration is shown to the author rather than inferred.
- Matching effective object-storage endpoint and bucket means an existing reachable object can be reused, even when upload prefixes differ. Separate storage requires a bounded read and conditional creation of the original bytes. Credentials remain in the existing secret store and target bindings.
- Supported Markdown references are rewritten by source spans so unrelated body bytes remain unchanged. Unsupported generator syntax is reported for explicit acknowledgment; unresolved supported references block creation. Arbitrary external media is not crawled.
- Copy limits are 20 MiB per asset and 100 MiB per operation. Repository media and entry content are written through one destination draft save. Object writes happen outside repository locks and cannot be atomic with the git save.
- A client-generated operation UUID identifies a durable local receipt. It binds the reviewed payload, records object transfers and draft creation, and supports recovery after a lost response. Conditional object creation prevents overwrites. Retrying an identical operation reuses its identity; changed payloads require a new operation.
- Operation status distinguishes a recoverable draft from publication, deletion, and an unavailable destination. Draft ancestry and an operation marker establish ownership; matching content or a reused branch name alone does not.
- Core exposes preparation, review, creation, and status through `core/api`; shells use the shared bridge. The UI persists minimal pending operation context so it can query recovery status after reopening.

## Consequences

- The destination becomes an independent draft. Later edits on either site do not propagate.
- A failed operation can leave uploaded objects. Receipts permit safe retry and explain incomplete work; there is no automatic destructive cleanup.
- This is a single-entry workflow. Bulk copying, mapping presets, automatic publishing, and generator-specific content translation remain outside its scope.
