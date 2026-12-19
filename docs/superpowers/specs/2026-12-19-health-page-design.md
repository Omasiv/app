# Health page redesign: Mac, iPad, iPhone and Duo

- Date: 2026-12-19
- Status: approved in conversation by Siddharth Mittal; not built
- Decision record: [ADR 0124](../../adr/0124-health-page-groups-issues-by-problem.md)

## Intent

The page should show what is wrong on a site and where, so the person can go and fix it. Today it is a flat list of
titles. On the Mac the reason under each title does not show, and nothing says which file an issue is in.

## Goals

- One problem is one group, so a single cause behind many entries reads as one thing.
- Each row says where the issue is: the collection and the file.
- The page says what was checked, when, and what was left out.
- An image that is in the site is never reported as missing because its path has a space.

## Non-goals

- Tap and long-press actions. Rows are plain until the in-app pages they will open exist (the product owner's decision).
- New checks, fixing issues from the app, and caching.

## The page

```
Health                                  [↻]
4 to fix · 25 entries checked at 21:47

Missing images                            1
╭──────────────────────────────────────────╮
│ A note                                   │
│ /images/gone.png is not in the site      │
│ Notes · a-note.md                        │
╰──────────────────────────────────────────╯
Draft is required                         3
╭──────────────────────────────────────────╮
│ Owning your data again                   │
│ Writing · owning-your-data-again.md      │
╰──────────────────────────────────────────╯
```

### Groups, in this order

| Check | Group title | Reason on the row | Where |
|---|---|---|---|
| `missingImage` | Missing images | yes | collection and file |
| `brokenLink` | Broken links | yes | collection and file |
| `validation` | the rule's message, such as "Draft is required" | no, it is the title | collection and file |
| `seo` | No description | no, it is the title | collection and file |
| `largeImage` | Large images | yes (the size) | the image's path |
| `draft` | Old drafts | yes (its age) | none |
| anything else | Other | yes | whatever it has |

Within a check, groups and rows keep the core's order. A rule error has one group per message. The collection shows its
label, or its name when it has no label.

### The summary and what was left out

- The first line is "4 to fix · 25 entries checked at 21:47". It gives a time, because "just now" would go stale.
- Below it, only when they apply:
  - "2 entries could not be read."
  - "5 images are not on this device, so their size was not checked."
  - "This site is too large to check in full, so there may be more to fix."
- With no issues the page says "Nothing to fix", with the same checked line and notes.

### Checking again

An icon button in the header, and pull to refresh on iOS. On the iPhone and Duo the header's
Fetch shows only on the Overview segment, so the two never appear together. The page also checks again when a fetch of
its site ends. If a check fails, the error shows above the last result.

### Each device

| Target | Layout |
|---|---|
| Mac, iPad | A card per group, in the site list's 900 pt column with its shared margins |
| iPhone, every Duo posture | One full-width list, with rows the colour of the page. Health stays in the Overview switcher |

## The false alarm

`![](</images/Reference Screenshots/img6740.webp>)` is valid Markdown. The check stops at the space and looks for
`/images/Reference`. It must read a destination in angle brackets up to the closing bracket.

## Approaches

1. **Grouped by problem. Chosen.** Three entries with one cause read as one problem.
2. **Grouped by entry.** Rejected: one cause is repeated across many entries, as it is on the product owner's site.
3. **Today's flat list, restyled.** Rejected: it does not show which issues matter most.

## Calls made while writing this up

The wording, the clock time, and checking again after a fetch.
