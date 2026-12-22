# 0190: The site's pages share the grouped form

- Status: accepted
- Date: 2026-12-22
- Deciders: the user (chose "grouped sections")
- Supersedes: none (narrows ADR 0124's cards for Health and the overview's own page on the Mac and the iPad)
- Related: 0111, 0116, 0118, 0124, 0181; `settingsForm()` (AppSettingsPage.swift)

## Context

On the Mac the site's pages each had their own look: the overview a column of its own with a card of activity, Health
a 900 pt column of cards, Deploys a plain list from edge to edge, and Settings a grouped form in the window's grey, with
a ✓ for Save. The collections are tables (ADR 0181). The app's own settings pages already share one look: a grouped
form on the page's colour with sunk rows (`settingsForm()`).

## Decision

On the Mac and the iPad, the Overview, Health, Deploys and Settings pages are each a grouped form in the app's settings
look (`settingsForm()`, rows on `Palette.sunk`), which gives them one centred column, titled sections and the page's
colour:

- **Overview:** the site's badge, name and address, and its figures, open the page without a row background; then a
  Status section (last fetched, last deploy) and an Activity section of the recent events.
- **Health:** a section per problem, titled with its name and count, after a line of what was checked.
- **Deploys:** the last build as a section of labelled rows, as before, in the form.
- **Settings:** its form on the page's colour; Save is a word in the bar, not a ✓.

The collections stay tables. The phone and the Duo keep their lists.

## Consequences

- One look to keep for the site's pages; a new site page starts from `settingsForm()`.
- The overview's activity no longer collapses into a button in a narrow window; the form scrolls.
- Revisit if a page needs a wide layout the form's column cannot give.

## Alternatives considered

- **Cards for all (the overview's look):** Settings' controls would sit in hand-made cards.
- **Full-width lists for all (Deploys' look):** the overview and Settings lose their column.

## Verification

The iOS and macOS builds; the user checks the pages side by side.
