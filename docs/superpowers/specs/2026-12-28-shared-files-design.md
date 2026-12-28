# Files shared to a site: design

- Date: 2026-12-28
- ADR: 0262
- Scope: photos and files from the share sheet to a site's media, and "Save to Omasiv" in the list of actions
- Status: approved by the user (2026-12-28)

## Why

A photo or a file gets to a site only from inside the app. The React Native app took them from the share sheet.

## Decided by the user (2026-12-28)

- Choosing the site in the sheet is the OK to publish. The app does not ask again.

## Approaches

| Approach | Trade-off |
|---|---|
| **A. One sheet for everything, and a second extension for the Actions row with the same code (chosen)** | Omasiv is once in the row of apps; one form has two jobs |
| B. An extension of its own for files, as in the React Native app | Simple forms; Omasiv can be in the share sheet twice |
| C. The app asks again when it opens | Safe against a wrong tap; a step more every time |

## What the user sees

- **The sheet**: what is shared, the sites, and that the files go on the published site the next time Omasiv opens. One site alone is
  chosen already. What can't be added is named with the reason, and the rest goes. At most 20 files at a time.
- **Something with a link and files**: the choices of the Library, and "Files to a site".
- **Activity**: what waits, under Shared Files, above the days. One that failed says why, with Try Again and Remove.
- **The Actions row**: "Save to Omasiv", on iPhone and iPad, with the same sheet.

## Not in this slice

- A choice of folder, or of a media target other than the site's first.
- Alt text, and editing a picture before it is sent. Both are on the Media page afterwards.
- Movies, and files over 20 MB.
- Files for the Library.
