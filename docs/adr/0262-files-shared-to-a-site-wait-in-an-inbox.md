# 0262: Files shared to a site wait in an inbox, and go on the published site when the app opens

- Status: accepted
- Date: 2026-12-28
- Deciders: the user (chose that picking the site is the OK to publish)
- Supersedes: ADR 0139 in one point: that pictures and files are not taken (its decision 5)
- Related: 0003, 0055, 0139, 0140, 0224, 0253; [design](../superpowers/specs/2026-12-28-shared-files-design.md)

## Context

The share extension takes links and text for the Library. Photos and files could be added to a site only on its Media page, which
publishes them at once after asking (ADR 0224). The extension has no core, no sign-ins and little memory (ADR 0139). The core takes
pictures, PDF, TXT, CSV and ZIP files of up to 20 MB (ADR 0055).

## Decision

1. **The extension copies the files into the App Group**, one folder for each share, with the site that the user chose. The folder is
   moved into place last, so the app never reads half a share.
2. **The app writes the names and ids of its cloned sites** to the same App Group, for the extension's list. Nothing else of a site is there.
3. **The app adds the files to the site's first media target** when it starts and when it comes to the front, in the way the Media page
   does. It does not ask again: the sheet says that they go on the published site.
4. **A file is deleted from the inbox only after it is on the site.** One that fails stays with the reason and is tried again the next
   time the app opens. Activity lists what waits, with Try Again and Remove.
5. **The extension leaves out what the core does not take**, and names it.
6. **A second extension puts "Save to Omasiv" in the list of actions**, on iPhone and iPad only. It has the same code and the same rule.

## Consequences

- Each file is a commit on the publish branch, as on the Media page, so ten photos can start ten builds.
- A quit between adding a file and deleting it from the inbox adds it twice, the second with "-2" in its name. It never loses one.
- A shared text file that comes without a file's address is taken as text for the Library.
- The App Group holds the shared files and the sites' names until the app opens.
- The action needs an app id and a profile of its own.
- Revisit trigger: several files in one commit, if the core gets it.

## Alternatives considered

- **Uploading in the extension**: it would need the core, the clone and the sign-ins (ADR 0139).
- **Asking again in the app**: safer against a wrong tap, and a step more for each share.
- **An extension of its own for files**: Omasiv could be in the share sheet twice.

## Verification

`FileInboxTests` (OmasivInbox) and `FileSharesTests` (OmasivUI). What each app shares, the Actions row and its icon, and an upload to a
real site are checked by the user on the devices, in a signed build.
