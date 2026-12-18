# 0081: Rules from Decap and Pages CMS, and blocking a publish that breaks them

- Status: accepted
- Date: 2026-12-18
- Supersedes, in part: ADR 0080 decision 2 (a pattern applies to strings only; here it also applies to text, as both
  Decap and Pages CMS document) and the "rules inform, they do not block publishing" part of ADR 0080's "Not in this slice"
  (here a publish is refused when the draft breaks a rule).
- Related: ADR 0080 (validation rules and the overview), ADR 0033 (pressroom, the rules this carries over), ADR 0007 (the
  schema adapters, whose readers this extends), ADR 0045 (publish and sync), ADR 0011 (the core takes no OS input).

## Context

Omasiv reads the rules of its own `omasiv.yml` (ADR 0080). A site that uses Decap or Pages CMS keeps its rules in those
tools' config, and the readers ignored them, which left `required` as the only one Decap sites had enforced. The source
docs (decapcms.org/docs/widgets, and pagescms.org/docs/configuration/fields) give the formats used below.

Publishing is the one place a broken entry reaches the site. Rules were shown but never stopped it (ADR 0080), so a
known problem could go out. The user asked for the publish to be blocked on a rule failure.

## Decision

1. **Decap CMS rules are read, when the widget supports them.**
   - `pattern: [regex, message]` (or `[regex]`) on a string or text field: the regex and the message.
   - `min` and `max` on a `number` widget: the value bounds.
   - `min` and `max` on a `list` widget: the item count bounds. Decap applies them only when both are set, so a single one is
     dropped with a warning.
   - Any other `min`, `max` or `pattern` is dropped with a warning, because Decap does not apply it.
   - `required` keeps Decap's default of true, as the reader already did. This is now enforced, so an empty Decap field
     counts as a problem. This is Decap's own rule, and it is the largest behaviour change in this ADR.
2. **Pages CMS rules are read.**
   - `pattern` at field level: a string (the regex) or `{regex, message}`. On a string or text field.
   - `options.minlength` and `options.maxlength` on a string or text field: the character bounds.
   - `options.min` and `options.max` on a number field: the value bounds.
   - `list: {min, max}`: the item count bounds, which replace any bounds on the items.
   - `required` keeps Pages CMS's default of false, as the reader already did.
3. **A pattern from these tools is unanchored**, because both tools test a value for a match anywhere in it. Such a rule is
   marked `Partial` on `schema.Field` (JSON `partial`, written by these readers only), and `validate` matches it anywhere in
   the value. A pattern from `omasiv.yml` stays whole-value.
4. **A pattern that Go's RE2 engine cannot compile is dropped with a warning**, since the source tool accepted it and the
   rule cannot be enforced here. The site still loads.
5. **A publish is refused when the draft breaks a rule.** `content.Publish` checks each entry the draft touches, as it
   would be after the publish, and returns a `RulesError` before anything is pushed. Entries are checked against the
   publish branch with that one draft applied, so a unique value is compared with the other published entries and not with
   other drafts. A path the caller resolves to the publish branch's side (`Theirs`) is not checked: that side is not
   published from the draft. Nothing is published when a rule fails.
6. **The reply** carries the code `rulesFailed` and a detail: the draft, and for each entry its collection, path, title and
   issues.
7. **Live feedback in the form** is already the core call `ValidateEntry` (ADR 0080). The form itself is UI and comes
   last; nothing here builds it.

## Consequences

- A Decap site with an empty field now fails to publish until the field has a value. That matches Decap's own editor, which
  also will not save a required field that is empty.
- A pattern that uses JavaScript-only syntax (for example a lookahead) is dropped with a warning. The site still loads, and
  the rule is not enforced until it is rewritten in RE2 syntax.
- A publish checks only the entries the draft touches. An entry that was already broken on the publish branch is not
  blocked, since this publish does not change it.
- A publish with a `unique` field reads the other published entries once per touched entry in that collection.

## Not in this slice

- **Per-rule severity.** Every rule blocks publishing; a level per rule is left out until someone asks for it.
- **Rules on fields inside lists of objects**, as ADR 0080.
- **Overriding a block.** There is no way to publish past a rule failure from the app. A rule that is wrong is fixed in the
  config.
- **Queued and offline publishes.** Omasiv publishes at once; the Outbox is a later slice.

## Verification

- `go test ./schema -run "Decap|Pages"`: a Decap `pattern` array, its message, the `number` and `list` bounds, a dropped
  `min` on a list, a dropped pattern with a warning when it does not compile; a Pages `pattern` string and object,
  `minlength`/`maxlength`, number `options` bounds, `list: {min,max}`, and the default `required`.
- `go test ./validate -run Partial`: an unanchored pattern matches anywhere; a whole-value pattern still does not.
- `go test ./content -run "Publish|Resolved"`: a draft that breaks a rule is refused and the publish branch is unchanged; a fixed draft
  publishes; a path resolved to the publish branch is not checked.
- `go test ./bridge -run Publish`: the refusal comes back as `rulesFailed` with the issues in the detail, and origin is
  unchanged.
