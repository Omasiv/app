# Activity page redesign: Mac, iPad, iPhone and Duo

- Date: 2026-12-19
- Status: approved in conversation by Siddharth Mittal; not built
- Decision record: [ADR 0123](../../adr/0123-activity-page-layout-and-actions.md)

## Intent

The page should show at a glance what changed on this device, and whether anything needs attention. Today it is one
plain list on every device. Adds, removals and fetches look the same, errors are cut to two lines, and no row can be
tapped.

The purpose above is our reading: the product owner approved the design without changing it.

## Goals

- Each row says what happened, to which site, and when.
- A failure shows its whole error and, where it helps, a way to try again.
- The page matches the site list on the Mac and iPad, and is one column everywhere.
- It looks right with two events and with a thousand.

## Non-goals

- Logging new kinds of work. Save and publish are logged when those screens exist (ADR 0104).
- Syncing the log between devices, searching it, or clearing it.
- Putting failures above newer events. The page stays in time order.

## The page

```
Activity                                 [≡]
Today
╭──────────────────────────────────────────╮
│ [C] Fetch failed                   19:02 │
│     crona · Could not reach the host…    │
│     Fetch again                          │
│ [C] Added                          18:55 │
│     crona                                │
╰──────────────────────────────────────────╯
```

### Rows

| Event | Title | Second line |
|---|---|---|
| Added | Added | site name |
| Removed | Removed from this device | site name |
| Fetched | Fetched | site name |
| Several fetches | Fetched 3 times | site name |
| Failed add | Could not add | site name and the full error |
| Failed fetch | Fetch failed | site name and the full error |
| Event from an older log | its saved message, or "Sync failed" | site name, and the full error if it failed |

- The site's badge leads the row and the time ends it.
- A failure's title is red and has a warning symbol, so colour is not the only sign.
- Tapping a row opens the site's overview. If the site is no longer on the device, the row cannot be tapped.
- Only successful fetches of one site, next to each other on the same day, merge. Adds, removals and failures never do.
- "Fetch again" shows on a failed fetch only while it is that site's newest event and the site is still listed. It is
  disabled while the fetch runs. The result is logged as a new row.

### Site filter

- In the toolbar it is an icon button in the page's header, which the system moves to the side rail on the Duo's cover.
  The icon is filled while a site is chosen.
- It offers "All sites", then each listed site. The choice is not saved between launches.
- Removed sites are not offered; their events stay under "All sites".
- If the chosen site is removed, the filter returns to "All sites".

### Each device

| Target | Layout | Filter |
|---|---|---|
| Mac, iPad | A card per day in the site list's column: 900 pt at most, with its shared margins and alignment | Header icon button |
| iPhone, every Duo posture | One full-width list, in sections by day | Header icon button |

An iPad window at iPhone width uses the iPhone layout (ADR 0108). Opening the Duo keeps the chosen filter.

### One site's activity

The sheet and the card on a site's overview use the same rows. They have no filter, and their rows do not open the
site, because it is already open. "Fetch again" works there too.

### Empty states

- Nothing logged: "No activity yet", with today's text.
- Nothing for the chosen site: "No activity for crona". The filter stays available.

### Accessibility

Rows grow with Dynamic Type and errors wrap. VoiceOver reads a row as one item (title, site, time, error), with
"Fetch again" as a separate button. Touch targets on iOS are at least 44 pt.

## Data

Each event gains an optional `action`: `add`, `remove` or `fetch`. `kind` stays as it is. Old logs still load: their
events have no action, show their saved message, and never merge. The old message text is not parsed to guess one.

## Approaches

1. **Cards and rows in time order, in one column, with a site filter in the header. Chosen.** The first version put the
   filter in a split on the open Duo. The product owner saw it and asked for one column.
2. **A list beside an event detail.** Rejected: a successful event has nothing more to show.
3. **Failures pinned on top.** Rejected: old failures that were since fixed would lead the page.

## Where the work lands

- `OmasivKit/Core/Activity.swift`: the `action` field.
- `App/AppModel.swift`: record the action at its five call sites.
- `Sites/ActivityGroups.swift`: merging, filtering, and when "Fetch again" shows.
- `Sites/ActivityView.swift`: the rows, filter and containers.
- `Sites/SitesHome.swift` and `Sites/SiteOverviewView.swift`: opening a site, and the shared rows.

## Testing

- Unit: an old log loads; the action survives a save and load; only fetches merge; an add and a removal stay separate;
  the filter; when "Fetch again" shows.
- Builds: Mac, iPad, iPhone and Duo.
- On screen: each row of the device table, with two events and with many, in light and dark, and at a large text size.

## Calls made while writing this up

These were not discussed, so check them: when "Fetch again" shows, the filter not being saved, how old events appear,
and the wording of the titles and empty states.
