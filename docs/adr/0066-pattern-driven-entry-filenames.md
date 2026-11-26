# 0066: New entries follow the collection's filename pattern

- Status: accepted (2026-11-26); built.
- Extends ADR 0011 (new-entry paths) and 0018 (collection settings).

## Context

A collection may name entries by timestamp, a field value or a nested path rather than a title-derived slug. Requiring a slug for every new entry blocks body-only notes and timestamp-based collections even though their configured pattern can already produce a filename. Computing media links from an assumed `<slug>.md` path also gives incorrect relative links for nested patterns.

## Decision

- **The collection pattern determines whether a slug is needed.** An empty `filename` means `{slug}.md`. If the effective pattern contains `{slug}`, New Entry derives a slug from the title until the person edits it and requires a nonempty slug before creating a draft. Otherwise it shows the filename pattern and an example instead of a slug input; an empty title does not itself block draft creation.
- **Generate the final path in the core.** `core/api/content_save.go` (`newEntryPath`) expands `{slug}`, `{year}`, `{month}`, `{day}`, `{hour}`, `{minute}` and `{second}`. Date and time tokens use the service clock when the draft is created. Other tokens name fields, either directly (`{updatedAt}`) or with the `fields.` prefix (`{fields.title}`); their values are converted to slugs. A missing field value returns an error naming the field.
- **Validate the expanded path and refuse collisions.** The path must name an entry inside the collection. A path already present on the publish branch or in a draft returns `ErrExists`. Timestamp patterns do not automatically gain counters or retries: two creations can collide, and the existing entry is never overwritten.
- **Treat the UI example as a hint.** `exampleName()` in `NewEntry.tsx` fills the pattern using the current device time and entered fields. It is not a reservation; time can advance before Save, and the core decides the actual path. Once created, edits continue using the returned `EntryRef`, including the draft created for a first image upload.
- **Use the pattern for picked-media references too.** `newEntryMediaPath()` gives the media picker the expanded prospective path, including nested directories, so relative links are calculated from that directory rather than an assumed flat filename. Unsaved entries still have a prospective path: changes to directory-driving fields or the time between picking media and creating the draft can change it.

## Consequences

- Patterns such as `{year}/{month}/{day}-{hour}{minute}{second}.md`, `{updatedAt}.md` and `{slug}/index.md` can serve different collection workflows without a universal slug requirement.
- Fields needed by a pattern are still needed to create a draft. General publishing validation remains separate; allowing an empty title here does not make an entry publishable.
- Changing a title, date or collection pattern does not rename an existing draft. Renaming and moving remain explicit entry operations.
- Core tests cover field expansion, missing values, safe paths and collisions; UI tests cover creation without a slug and nested prospective media paths. The UI example and core expansion must stay aligned as tokens evolve.
- Reserving a filename before media selection, or rebasing relative links when the prospective directory changes, is not implemented.
