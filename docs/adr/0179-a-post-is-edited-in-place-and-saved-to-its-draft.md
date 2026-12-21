# 0179: A post is edited in the app, saved to its draft as it is typed, with its fields in an inspector

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0044, 0172, 0178

## Context

ADR 0178 opened a site's posts to read, with the title as the text's first heading. The core already saves an edit to
an entry in its draft (`SaveEntry`, ADR 0044): a local commit on the draft branch, refused as a conflict when the entry
or its draft changed since it was opened. Publishing is separate. The app had no site writes yet.

## Decision

1. **A post opens in the app's Markdown editor**, the notes' editor, unless the core says it is read-only (then it is
   read as before).
2. **The title is a field of its own above the text**, as a note's is and as Pressroom's was, saved to the title
   field; the inspector leaves it out. The text is the file's body, as it is. This applies only when the schema has a
   `title` field.
3. **Edits are saved to the draft as they are typed**, after a short pause, as notes are, and at once when the post is
   closed or the app leaves the screen. Each save sends the base the
   last one returned, so the core can refuse a change made elsewhere; a refusal stops saving until the post is opened again.
   A line at the foot says where the edits are: Not saved yet, Saving…, Saved to the draft at a time, or why a save was
   refused. Publishing and discarding are a later round.
4. **The schema's other fields are in an inspector** (the system's: a sheet on the phone, a column on the Mac and the
   iPad), opened from the bar. Text, long text, numbers, yes or no, dates, choices and lists of words are edited there;
   images, nested objects, raw values and links to other entries are shown and edited later.
5. **The commit author is the site's account's author name and email**, else its username.

## Consequences

- Posts can be written in the app; nothing reaches the site until a publish.
- No core change. Kit reads the field definitions from `CollectionDefinitions` in a shape of its own.
- Revisit trigger: images or relations are wanted in the inspector, or the title field has another name.

## Alternatives considered

- **The title as the text's first `#` heading** (tried first): it could be mistaken for a heading the post really
  has, and Pressroom and the notes both use a field.
- **A Save button**: notes save as typed; the user chose the same.

## Verification

`PostFieldTests` and `PostDraftTests` (OmasivUI): field values, and what each save sends.
