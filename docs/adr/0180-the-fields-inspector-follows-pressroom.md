# 0180: The fields inspector follows Pressroom's field pane

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: 0179 (point 4 only)
- Related: 0179

## Context

ADR 0179 put a post's fields in the inspector with the system's form controls. On the phone a text field in a form
shows no label once it has a value, so the description, tags and numbers lost their names. Pressroom's field pane, which
the user pointed to, had solved this and covered more kinds.

## Decision

1. **Text, long text and numbers have their label above them**, as a caption; a required field's name ends in `*`.
2. **A date shows Set Date until it has one**, then the compact picker with Clear, so today is never shown as if it were
   the value. A date the picker can't hold stays as written, in a text field.
3. **A list of words is a row of its words that opens its own page**, to add words and swipe them away.
4. **An object (SEO and the like) is a row saying how many fields it has**, which opens its fields on a page of their
   own, as deep as it goes.
5. **A field the app can't edit yet shows its value** and says so. **Keys the schema doesn't describe are listed under
   Other Fields**, read-only. The title, body and cross-posting keys are never listed.
6. **Clearing a field removes it from the file**, rather than writing an empty value.

## Consequences

- Kit reads an object's own fields from the schema, and `saveEntry` takes the fields to remove.
- Revisit trigger: images or relations are wanted in the inspector.

## Verification

`PostFieldTests` and `PostDraftTests` (OmasivUI): numbers, nested values, other keys, and a cleared field sent as a
removal.
