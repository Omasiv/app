# 0080: Validation rules and missing images in the site overview

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0063 (the site overview, whose issue list this extends), ADR 0064 (search), ADR 0041 (links and backlinks,
  whose broken-link check the overview already runs), ADR 0019 (frontmatter patching). In pressroom: ADR 0028 (health checks)
  and ADR 0033 (validation rules), in `core/health` and `core/validate`.

## Context

Pressroom's health checks and validation rules have two parts. The health checks list what on a site needs attention; Omasiv's
overview (ADR 0063) already lists old drafts, missing descriptions, large images and broken links. The validation rules are a
field's `min`, `max`, `pattern`, `unique` and `message`, which Omasiv's schema already reads and writes (`schema/rules_test.go`),
but nothing evaluates them yet, and `required` is never checked.

This slice adds the two missing parts: the rules are evaluated in core, and the overview reports missing images.

## Decision

1. **Rules are evaluated in one pure package, `core/validate`.** It takes a collection's fields, one entry's values and an
   index of the values other entries use for `unique` fields, and returns `Issue{Field, Rule, Message}`, where `Rule` is
   `required`, `min`, `max`, `pattern` or `unique`. The shells never evaluate a rule themselves.
2. **Rule semantics** follow ADR 0033 in pressroom. `min` and `max` are the length in characters of a `string` or `text`, the
   value of a `number`, and the item count of a `list`; `pattern` is a Go (RE2) expression a `string` must match as a whole;
   `unique` compares strings after trimming white space (case-sensitive) and numbers by value, and an empty value is never a
   duplicate. A value that is empty or missing (blank, after trimming, for a string) passes every rule except `required`.
   Rules apply to top-level fields and to the fields of an `object`; fields inside lists of objects are not checked yet.
3. **Default wording is plain**, for example "Title is required", "Title is 2 characters; 3 at least", "Tags has 9 items; 8 at
   most", "Slug does not match the pattern ^[a-z0-9-]+$", "Slug is already used by posts/hello". A field's `message` replaces the
   wording of every rule on that field, including `required`.
4. **`content.ValidateEntry(snap, c, path, fields)`** evaluates an entry as it would be after an edit, against the collection's
   entries as the snapshot shows them (drafts applied). An entry is never a duplicate of itself. It reads the other entries only
   when the collection has a `unique` field. Local, no network. Bridge: `ValidateEntry`, which returns the issues as
   `ValidationIssue` values, never null.
5. **The overview reports two more checks**, with the same issue list as ADR 0063:
   - `validation`: each entry's issues from rule 4, with `Field` set to the dotted path of the field (`seo.description`).
   - `missingImage`: an image reference in the body (`![](…)`, `<img src>`) or in an `image` field (or a list of them) that
     resolves to no file. A reference resolves to a file at the media target whose output path it names (repo targets only),
     at `static/`, at `public/`, or, for a relative reference, in the entry's folder, after URL-decoding and dropping any query or fragment. External
     addresses, `data:` and `mailto:` links, templated references and object-storage targets are not checked. A reference
     that leaves the site is reported as missing.
6. **Entries are read once.** The overview's entry pass opens each entry once, for descriptions, validation and images, and
   builds the `unique` index from the entries it has opened. This replaces the description-only loop from ADR 0063 with the same
   counts (`Entries`, `Skipped`) and the same `seo` issues.
7. **One view across checks.** The overview evaluates the entries as its other checks do, drafts applied. This differs from
   pressroom ADR 0033, decision 3, which counts published entries only in Health: here a draft that duplicates a published
   value is flagged in Health as well as in the form. The deviation is recorded so it can be reversed on request.
8. Each check caps its issues at 500 (`Truncated`), as ADR 0063 does.

## Consequences

- Entries that were valid under no rule can now show `required` issues in Health. Sites will see new issues for entries that
  never had a value in a required field; this is the intent of the rule.
- An entry with a `unique` field costs one read of each entry of its collection for the index. The overview already reads each
  entry; the form reads the collection's entries on each check.
- A rule added later flags old entries when Health runs.

## Not in this slice

- **The form's live feedback.** The shell calls `ValidateEntry` after a pause in typing; the UI is last.
- **The publish review and queued publishes.** The draft check does not yet include validation issues, so a publish is not
  blocked by a rule. Rules inform, as ADR 0033 decides.
- **The large-image check** is already in the overview (ADR 0063); this ADR does not change it.
- **Reading other tools' rules** (Decap, Pages CMS `pattern`, `min`, `max`).
- **Fields inside lists of objects**, cross-field rules and case-insensitive uniqueness.

## Verification

- `go test ./validate`: each rule and its wording; the message override; empty values passing all rules but `required`; an
  object's fields checked; `unique` across entries, with an entry not a duplicate of itself, and empty values never duplicates.
- `go test ./content -run ValidateEntry`: a duplicate of a published entry and of a draft is reported; the entry itself is not.
- `go test ./overview -run "RuleIssues|ImagesThat|Resolves"`: a required field, a pattern and a duplicate are reported with their field;
  a missing body image and a missing image field are reported; existing images, external addresses and `static/` files are
  not; the existing overview tests still pass.
- `go test ./bridge -run ValidateEntry`: the issues come back through the bridge, with an empty list rather than null.
