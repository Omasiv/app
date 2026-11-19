# 0033: Validation rules

- Status: accepted (2026-11-19)

## Context

Build list item 3 (`docs/plan.md` section 11). The design shows field errors under the form, a Validation tab in Health, and rule rows in Settings > Collections. Today a field can only be `required`, and nothing checks it: the form marks the label with `*`, no screen reports a missing value, and Health does not look. Rules must hold for entries written by hand or by another tool, not only for what the form saves.

Facts that shape it:

- A save is local and cheap (ADR 0032), and a draft is work in progress. A rule that blocked saving would stop people from writing.
- The list summaries cut strings at 200 characters and lists at 20 items (`cutValue`), so a length or count rule cannot be judged from them. Entries must be read from their files.
- The form edits one entry; a `unique` rule needs the rest of the collection.
- The UI is TypeScript and the core is Go: two regular-expression engines (RE2 and JavaScript's) disagree on some patterns.

## Decision

- **Five rules on a field**, written to `pressroom.yml` beside `required` (which already exists) and read by the same parser: `min`, `max`, `pattern`, `unique`, and an optional `message` that replaces the default wording of the field's rules.
  - `min` and `max` mean what the type suggests: the **length in characters** of a `string` or `text`, the **value** of a `number`, the **count of items** of a `list`. Any other type with `min` or `max` is a config error.
  - `pattern` is a Go (RE2) regular expression a `string` value must match as a whole. Invalid patterns and patterns on other types are config errors, found when the schema loads or saves.
  - `unique` says no other entry of the collection has the same value for the field (compared after trimming white space, case-sensitive). An empty value is never a duplicate.
  - Rules apply to top-level fields and to the fields of an `object`. Fields inside lists of objects are not checked yet.
  - An empty or missing value passes every rule except `required`: a rule describes what a value looks like, not whether there must be one.
- **`schema.Field` gains** `Min *float64`, `Max *float64`, `Pattern string`, `Unique bool`, `Message string` (JSON `min`, `max`, `pattern`, `unique`, `message`, all omitted when unset). `Validate` checks them; `WritePressroom` writes them; `spec/pressroom.schema.json` lists them.
- **One evaluator, in core.** `core/validate` (pure, no OS) takes a schema's fields, one entry's values and the values other entries have for `unique` fields, and returns `Issue{Field, Rule, Message}` where `Rule` is `required`, `min`, `max`, `pattern` or `unique`. Default wording is plain ("Title is required", "Summary is 214 characters; 160 at most", "Slug is already used by posts/hello"). The UI never evaluates a rule itself, so the two engines cannot disagree.
- **Where it runs.**
  - `ValidateEntry(siteID, EntryEdit) []Issue`: the entry as it would be after the edit (the same patching as a save), against the collection's published entries and drafts. Local, no network. The form calls it after a short pause in typing and when it opens, and shows each issue under its field (`FieldError`).
  - `CheckHealth` gains a **Validation** check over every entry (read from their files, not the summaries), with `unique` computed once per collection. Issues are capped per check as the others are. A rule added later flags old entries, which is the point.
  - `CheckDraft` (the publish review's fix-first list) gains the same issues for the entries a draft changes.
- **Rules inform, they do not block.** A save always succeeds (a draft may be half finished) and publishing is not refused: issues are shown inline, in the publish review's fix-first list and in Health. A queued publish is blocked by `CheckDraft` as before, now including these issues, so an offline publish never goes out with a known problem. A per-rule "block publishing" level is left out until someone asks for it.
- **Settings > Collections** gets a rule row per field: Min, Max (shown for the types that take them), Pattern with a "test a value" box that calls the core, Unique, and Message. A bad pattern is refused on save with the compiler's message.
- **Components** (presentational, wiring later): `FieldError` (under an input, `aria-describedby`), `ValidationList` (issues grouped by entry with Open, used by Health and the review), and the rule row.
- **Other tools' configs.** Decap and Pages CMS `pattern`, `min` and `max` are not read yet; `required` already is.

## As built (2026-11-19)

- `core/schema`: `Field.Min/Max/Pattern/Unique/Message`, parsed, written (`min`/`max` as numbers), checked by `validateRules` (whole numbers for lengths and counts, min not above max, patterns compile with RE2, unique on strings and numbers, a message needs a rule). `core/validate`: `Entry`, `Index`, `Issue`. `core/api`: `ValidateEntry`, `TestPattern`, `HealthIssue` check `validation`, `DraftIssue` check `validation`; values are read from the files.
- UI: `FieldError` and `ValidationList` (`ui/forms`), `EntryForm` `issues` (under each field, `aria-invalid` and `aria-describedby`, nested objects by `seo.description` path), the entry screen asks `validateEntry` after a 400 ms pause and shows a summary with "Go to field", Health's Validation tab and tile, the fix-first list, and `FieldRules` in Settings > Collections (limits for the type, pattern with a tester, unique, message).
- Not done: the new-entry screen (`NewEntry`) does not show rules yet; PublishMany does not run the check.

## Left out

Rules on fields inside lists of objects; cross-field rules (end after start); case-insensitive uniqueness; a per-rule severity or "block publishing"; date ranges for `min` and `max`; reading the other tools' rules; custom code.

## Decided with the proposal (2026-11-19)

1. Rules inform; they do not block saving or publishing (a queued offline publish is still held by the draft check).
2. The form gets live feedback from a core call after a pause in typing; there is no TypeScript evaluator.
3. `unique` counts other entries' drafts as well as published entries in the form and the review, and published entries only in Health.

## Consequences

- A config with these keys is read only by this version; there are no users yet, so no fallback.
- Health reads every entry file for this check; with the link scan and the image scan that is three passes, which should share one read (a refactor, not a change of behaviour).
- `required` becomes a rule that is actually checked, so sites will see new Health issues for entries that never had a value.
