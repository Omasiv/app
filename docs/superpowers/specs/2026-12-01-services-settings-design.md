# Settings > Services: one tab per service, one list and one add dialog

Date: 2026-12-01. Status: approved 2026-12-01. Milestone: M7.

## Intent

Settings > Services is one long page of six services, and they don't look alike. Where a service has no accounts yet, its sign-in form sits inline. Once it has one, the form moves into a footer row, and nothing says you can add more. The aim is that every service looks and behaves the same way: a list of what's been added, one Add button that says you can add more, and one add dialog with the same frame for every service.

## Current state (from the code)

- Settings > Services is one tab (`ui/app/src/settings/settingsTabs.ts`). Its six sections are listed in `PAGES.services` in `AccountSettings.tsx`.
- Bluesky and Standard.site, Fediverse, Micropub and dev.to use the shared `AccountSection` (`AccountSection.tsx`), which is documented as "the same pattern for every service". Its add form is shown inline when the list is empty (`formShown = rows.length === 0 || open || waiting`) and sits in a footer row otherwise. This is the non-uniformity the user saw.
- Object storage reuses only the row view (`AccountRowView`) and has its own list and inline add form in `StorageIdentities.tsx`.
- Deploy hosts is a separate component (`DeployHost.tsx`, `DeployHostAccounts`) with its own connect fields and per-host "Add" toggles.
- `ui/components` already has `Dialog` and `Sheet` (`overlay/`), `Field`, `TextField`, `StatusBadge` and `Notice`.

## Goals

1. Each service has its own sidebar entry under the Services group, so it has its own page.
2. Each page has the same layout: title, one line of help, then a list card with a header Add button.
3. The Add button always opens the same dialog frame: title, one line on what the service needs, the service's fields, and Cancel and the primary action in the footer.
4. The empty state is a short line plus the same Add button, not an inline form.
5. Sign-in services (Bluesky, Fediverse) show their steps inside the dialog: enter the handle or server, Sign in, wait for the browser, then close.
6. Removing an account keeps the existing confirm strip.

## Non-goals

- No change to the bridge, to core, or to any API. `pnpm bindings` is not needed.
- No new auth or sign-in flows. Each service keeps its current fields and calls.
- The Git tab (Git host accounts) is not in scope. It keeps its own flow.

## Anti-goals

- No "you can add more" text as the fix. The header button and the list carry that meaning.
- No second list pattern. Deploy hosts and object storage move onto the shared list and dialog; they don't keep their own.

## Constraints

- Screens build from `ui/components`. Any missing piece is added there with a test and a gallery entry, not hand-rolled in a screen.
- Flat page: regions are separated by `Divider` or a 1px hairline. Only the dialog has elevation.
- Screen CSS must not restyle a library piece from outside.
- Tests go in `ui/app/test/settings/`, mirroring `src/settings/`.

## Approaches

1. **Dialog (chosen).** "+ Add" opens a dialog with the same frame for every service. The list doesn't move while the person types.
2. **Inline panel.** "+ Add" expands a panel under the list. Rejected: each service's fields would sit in a different place depending on how long its list is, which is the problem being fixed.

## The design

### Sidebar

Services becomes six entries in the accounts group: Object storage, Bluesky and Standard.site, Fediverse, Micropub, dev.to, Deploy hosts. Each keeps its icon and colour from `SETTINGS_TABS`.

### Page layout (every service)

```
Object storage                                         [+ Add storage]
S3-compatible buckets for large media. Secrets stay in the keychain.
────────────────────────────────────────────────────────────────────
  R2 account         r2.cloudflarestorage.com          Connected    Remove
  Backblaze B2       s3.us-west-004.backblazeb2.com    Connected    Remove
```

With no accounts:

```
Bluesky and Standard.site                              [+ Add account]
Accounts that publish Standard.site documents and post to Bluesky.
────────────────────────────────────────────────────────────────────
No accounts yet. Add one to publish to Bluesky from a site.
```

### Add dialog (every service)

Title "Add a Bluesky account" (or "Add storage", "Add a Micropub account", and so on). A line under the title says what's needed. Fields in the service's order. Footer: Cancel, then the primary action (Add, or Sign in for sign-in services).

Sign-in services: the primary action becomes Sign in, then the dialog shows the waiting state (Open the sign-in page, Cancel, a note on what to approve in the browser). Success closes the dialog and adds the row, with a toast.

Fields per service, from the current code:

| Service | Fields | Primary |
|---|---|---|
| Object storage | label, endpoint, region, access key, secret | Add storage |
| Bluesky and Standard.site | handle | Sign in |
| Fediverse | server (then a code when the server asks for one) | Sign in |
| Micropub | endpoint, access token | Add account |
| dev.to | API key, name (optional) | Add account |
| Deploy hosts (Cloudflare) | API token, name (optional), account ID (optional) | Connect |

Width: a fixed dialog width on desktop, and the existing Sheet below 900px.

### Rows

Each row uses the existing `AccountRow` shape: name, the monospace line, the sites it's used by, a status pill (`StatusBadge`), and the existing actions (Remove with its inline confirm, and Sign in again where it applies). The "can't remove while in use" strip and the confirm strip stay as they are. No new row menu is added.

### Deploy hosts

Each host is a list of connections, with the same header button. Its add dialog is the same frame, with the Cloudflare fields above. The per-site project picker stays in each site's Settings > Deploy.

## Calls I made (for review)

- Sidebar entries per service, not a picker inside one page. Your "split" request reads that way.
- The dialog is the existing `Dialog` (`Sheet` below 900px). No new overlay.
- Empty state is a sentence plus the header button, not an illustration.
- Success closes the dialog and shows a toast, reusing the existing toast pattern.
- The existing copy for each service stays; only its position changes, except where the header line is new.

## Left to the builder

- Exact dialog width and spacing (match the existing `Dialog` in `ui/components`).
- Which existing `StatusBadge` tones map to Connected, Needs sign-in and Signed out.
- Test layout: one test per service for the dialog frame and the empty state, plus the sign-in waiting state for Bluesky and Fediverse.

## Decided by the person (2026-12-01)

- The Git tab keeps its own flow; it is not part of this change.
- Object storage's button and dialog say "Add storage", not "Add a bucket".
