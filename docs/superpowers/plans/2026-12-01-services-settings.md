# Settings > Services: one tab per service, one list and one add dialog Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the one Settings > Services page with six sidebar tabs (Object storage, Bluesky and Standard.site, Fediverse, Micropub, dev.to, Deploy hosts), each with the same header, list and Add dialog.

**Architecture:** A shared `ServicePage` supplies the header, help line, list card, empty state and header Add button. A shared `AddDialog` frame wraps each service's fields and primary action. `AccountSection` (Bluesky, Fediverse, Micropub, dev.to) and the object storage and deploy host components plug into those two pieces. The bridge and core are unchanged.

**Tech Stack:** React and TypeScript in `ui/app`, `ui/components` (Dialog, Sheet, Button, TextField, StatusBadge, Notice, Divider), vitest with the fake bridge in `ui/app/test/support/`.

**Spec:** `docs/superpowers/specs/2026-12-01-services-settings-design.md`

## Global Constraints

- Button labels: "Add account" (Bluesky, Fediverse sign-in, Micropub, dev.to, deploy host Connect), "Add storage" (object storage). Header button text is "+ Add" plus the label, e.g. "Add storage".
- No "you can add more" or helper copy that explains the list. The header button and the list carry that meaning.
- The Git tab (`git`, Git host accounts and identities) is not changed.
- No change to `core/`, `core/api`, bindings, or `ui/bridge`.
- Screens build from `ui/components`. A new piece goes into `ui/components` with a test and a gallery entry, or into `ui/app/src/settings/` when it is specific to Settings and composed only from library pieces.
- Flat page: regions separated by `Divider` or a 1px hairline. Only the dialog has elevation.
- Screen CSS must not restyle a library piece from outside.
- Tests in `ui/app/test/settings/`, mirroring `src/settings/`.

## Review Focus

1. Adding the same account twice (same handle, same endpoint, same API key). The second add must not create a duplicate row, or must say it already exists. Owned by Task 4.
2. A very long account name or endpoint in a row (a 200-character endpoint). The row must truncate, not push the Remove action off the card. Owned by Task 3.
3. Closing the dialog while a sign-in is waiting for the browser. The wait must end and no row must appear later. Owned by Task 4 (the existing `cancelled` set covers it; the test pins it in the dialog).
4. An empty list where the account list fails to load. The page must show the error, not the "No accounts yet" line. Owned by Task 3.
5. Opening a service tab from another screen (Standard.site, a cross-post destination, the outbox) lands on the tab for that service, not the old Services page. Owned by Task 6.

## File Structure

- Modify `ui/app/src/settings/settingsTabs.ts`: replace `"services"` with six tab ids; export `ServiceTab`.
- Modify `ui/app/src/shell/routes.ts` (`TABS`, line ~75) and `ui/app/src/shell/nav.ts` (the settings tab union, line ~47): same six ids.
- Create `ui/app/src/settings/ServicePage.tsx`: header, help, list card, empty state, header Add button.
- Create `ui/app/src/settings/AddDialog.tsx`: the dialog frame (title, description, fields slot, footer with Cancel and the primary action), built on `Dialog` from `@omasiv/components`.
- Modify `ui/app/src/settings/AccountSection.tsx`: the form moves out of the list and into `AddDialog`; the list is always shown.
- Modify `ui/app/src/settings/StorageIdentities.tsx`: use `ServicePage` and `AddDialog`; the inline add form goes.
- Modify `ui/app/src/settings/DeployHost.tsx` (`DeployHostAccounts`, around line 68): use `ServicePage` and `AddDialog` for the Cloudflare token.
- Modify `ui/app/src/settings/AccountSettings.tsx`: `PAGES` gets one entry per service tab, `Part` gets the matching parts; the `services` key goes.
- Modify call sites that open Services: `StandardSitePanel.tsx:71,114`, `CrossPostPanel.tsx:315,335`, `OpenWeb.tsx:130`, `Settings.tsx:152`, `outbox/OutboxDialog.tsx:45`, `content/EntryScreen.tsx:115`, `settings/DeployHost.tsx:380` (help text).
- Tests: `ui/app/test/settings/AccountSection.test.tsx`, `StorageIdentities.test.tsx`, `DeployHost.test.tsx`, `Fediverse.test.tsx`, `Micropub.test.tsx`, `Devto.test.tsx`, `Settings.test.tsx`; `ui/app/test/shell/routes.test.ts`, `ui/app/test/shell/Sidebar.test.tsx`; new `ui/app/test/settings/ServicePage.test.tsx`, `AddDialog.test.tsx`.

---

### Task 1: Six service tabs in the sidebar and routes

**Files:**
- Modify: `ui/app/src/settings/settingsTabs.ts`
- Modify: `ui/app/src/shell/routes.ts:75`
- Modify: `ui/app/src/shell/nav.ts:47`
- Test: `ui/app/test/shell/routes.test.ts`, `ui/app/test/shell/Sidebar.test.tsx`

**Interfaces:**
- Produces: `export type ServiceTab = "storage" | "atproto" | "fediverse" | "micropub" | "devto" | "deploy-hosts";` in `settingsTabs.ts`. `SettingsTab` includes `ServiceTab` and no longer includes `"services"`. Each `ServiceTab` has an entry in `SETTINGS_TABS` with `group: "accounts"` and a label: "Object storage", "Bluesky and Standard.site", "Fediverse", "Micropub", "dev.to", "Deploy hosts".

- [ ] **Step 1: Write the failing tests.** In `routes.test.ts`, assert that each of the six ids is a valid settings tab in the address round-trip (`/sites/<id>/settings/<tab>`) and that `services` is not. In `Sidebar.test.tsx`, assert that the accounts group lists the six labels in that order, with no "Services" entry.
- [ ] **Step 2: Run them and see them fail.** `pnpm exec vitest run ui/app/test/shell/routes.test.ts ui/app/test/shell/Sidebar.test.tsx`. Expected: FAIL, the six labels are missing.
- [ ] **Step 3: Replace the `services` entry.** In `settingsTabs.ts`, remove `"services"` from the type and from `SETTINGS_TABS`, and add the six entries after `git`, using the icons and colours already on the `services` entry (`storage`, `#0f766e`). Update the `TABS` array in `routes.ts` and the union in `nav.ts` with the same six ids.
- [ ] **Step 4: Run the tests and see them pass.** Same command. Expected: PASS.
- [ ] **Step 5: Commit.** `git commit -m "Split the Services settings tab into six service tabs (M7)"`

---

### Task 2: The shared service page (header, list, empty state)

**Files:**
- Create: `ui/app/src/settings/ServicePage.tsx`
- Test: `ui/app/test/settings/ServicePage.test.tsx`

**Interfaces:**
- Produces:
  ```ts
  export interface ServicePageProps {
    title: string;
    help: string;          // one line, under the title
    addLabel: string;      // "Add account", "Add storage"
    onAdd(): void;         // opens the AddDialog of the service
    emptyText: string;     // "No accounts yet." or "No storage yet. Sites can still keep images in their repository."
    count: number;
    loaded: boolean;
    error?: string;
    children: ReactNode;   // the rows, rendered only when count > 0
  }
  export function ServicePage(p: ServicePageProps): JSX.Element;
  ```
- The list card is one `Divider`-separated block. The header Add button is the only add control on the page.

- [ ] **Step 1: Write the failing test.** Render `ServicePage` with `count: 0, loaded: true` and assert: a heading with the title, the help text, a button named `addLabel`, the `emptyText`, and no form fields. Render with `count: 2` and assert the children are shown and the empty text is not. Render with `loaded: false` and assert a spinner (`SkelRows` from `../loading`) is shown and no empty text. Render with `error` and assert the `Notice` with the error, and no empty text. Clicking the Add button calls `onAdd` once.
- [ ] **Step 2: Run and see it fail.** `pnpm exec vitest run ui/app/test/settings/ServicePage.test.tsx`. Expected: FAIL, module not found.
- [ ] **Step 3: Implement `ServicePage`.** Header row: title on the left, `Button` with `addLabel` on the right. Help under the title. Then: if `error`, a `Notice kind="error"`; else if not loaded, `SkelRows`; else if `count === 0`, the empty text; else the children. Use `Section` or `Divider` from `@omasiv/components` for the separators. No CSS restyling of library pieces.
- [ ] **Step 4: Run and see it pass.** Same command. Expected: PASS.
- [ ] **Step 5: Commit.** `git commit -m "Add the shared service page with its list and Add button (M7)"`

---

### Task 3: The shared add dialog frame

**Files:**
- Create: `ui/app/src/settings/AddDialog.tsx`
- Test: `ui/app/test/settings/AddDialog.test.tsx`

**Interfaces:**
- Produces:
  ```ts
  export interface AddDialogProps {
    open: boolean;
    title: string;              // "Add a Bluesky account", "Add storage"
    description: string;        // one line on what the service needs
    primaryLabel: string;       // "Add account", "Sign in", "Connect"
    primaryDisabled?: boolean;
    busy?: boolean;
    error?: string;
    onSubmit(): void;           // the form's submit; Enter in a field calls it
    onClose(): void;            // Cancel, Esc, and the close after success
    children: ReactNode;        // the service's fields, or the waiting state
  }
  export function AddDialog(p: AddDialogProps): JSX.Element;
  ```
- Built on `Dialog` from `@omasiv/components`. It renders a `<form>` so Enter submits. The footer has Cancel (secondary) and the primary button (variant primary, disabled when `primaryDisabled || busy`).

- [ ] **Step 1: Write the failing tests.** Assert: the title and description show when open; nothing shows when closed; Cancel calls `onClose`; submitting the form (Enter in a field) calls `onSubmit`; the primary button is disabled while `busy`; `error` shows as a `Notice`.
- [ ] **Step 2: Run and see it fail.** `pnpm exec vitest run ui/app/test/settings/AddDialog.test.tsx`. Expected: FAIL, module not found.
- [ ] **Step 3: Implement `AddDialog`.** Wrap children in a `<form onSubmit>` inside `Dialog`. Pass `actions` for the footer. Use `initialFocus` default. Keep the `Dialog` width default.
- [ ] **Step 4: Run and see it pass.** Same command. Expected: PASS.
- [ ] **Step 5: Commit.** `git commit -m "Add the shared add dialog frame for services (M7)"`

---

### Task 4: Account services use the list and the dialog (Bluesky, Fediverse, Micropub, dev.to)

**Files:**
- Modify: `ui/app/src/settings/AccountSection.tsx`
- Modify: `ui/app/src/settings/AtprotoIdentities.tsx`, `FediverseIdentities.tsx`, `MicropubIdentities.tsx`, `DevtoIdentities.tsx`
- Test: `ui/app/test/settings/AccountSection.test.tsx`, `Fediverse.test.tsx`, `Micropub.test.tsx`, `Devto.test.tsx`

**Interfaces:**
- `AccountSectionProps<T>` keeps `list`, `start`, `submitCode`, `wait`, `cancel`, `remove`, `openUrl`, `row`, `fieldLabel`, `placeholder`, `help`, `autoComplete`, `onOpenSite`. `addLabel` becomes the dialog title, e.g. "Add a Bluesky account". Add `description: string` (the one-line need). Remove the inline `formShown` logic.
- Consumes: `ServicePage`, `AddDialog`.

Work in two commits. Only the first changes behaviour-neutral structure.

- [ ] **Step 1: Pin current behaviour.** Existing `AccountSection.test.tsx` tests (sign-in waiting, Cancel while waiting, code step, failed sign-in, removal confirm, blocked removal, reauth) must stay green. Run `pnpm exec vitest run ui/app/test/settings/AccountSection.test.tsx ui/app/test/settings/Fediverse.test.tsx`. Expected: PASS before any change.
- [ ] **Step 2: Extract the form.** Move the form fields and the Sign-in / code / waiting states into an `AddAccountForm` inside `AccountSection.tsx`, rendered where it is now. No behaviour change. Run the same tests. Expected: PASS.
- [ ] **Step 3: Write the failing tests for the new layout.** Replace the two layout tests at `AccountSection.test.tsx:35` ("an empty section has the add form open") and `:47` ("adding is a separate row that opens the form below") with: an empty section shows `ServicePage` empty text and the header Add button, and no form fields; clicking Add opens the dialog with the title and description; with one account, the list shows the row and the Add button is still in the header, with no footer row. Add: closing the dialog while a sign-in is waiting ends the wait and no row appears afterwards (Review Focus 3); adding the same handle that is already listed does not add a second row (Review Focus 1).
- [ ] **Step 4: Run and see the new tests fail.** Expected: FAIL on the new assertions, PASS on the rest.
- [ ] **Step 5: Switch to the page and dialog.** `AccountSection` renders `ServicePage` with the rows as children, and `AddAccountForm` inside `AddDialog`. Remove the `formShown` logic. Dialog `open` is `open || waiting !== null`. Closing (Cancel or Esc) during a wait calls the existing cancel path. Pass `description` from each service's `*Identities.tsx`.
- [ ] **Step 6: Run and see them pass.** `pnpm exec vitest run ui/app/test/settings/`. Expected: PASS.
- [ ] **Step 7: Commit.** Two commits: `Pull the account sign-in form out of AccountSection (M7)`, then `Show account services as a list with an Add dialog (M7)`.

---

### Task 5: Object storage uses the list and the dialog

**Files:**
- Modify: `ui/app/src/settings/StorageIdentities.tsx`
- Test: `ui/app/test/settings/StorageIdentities.test.tsx`

**Interfaces:**
- Consumes: `ServicePage` (`addLabel: "Add storage"`, `emptyText: "No storage yet. Sites can still keep images in their repository."`), `AddDialog` (title "Add storage", primary "Add storage").
- Keeps `checkStorage`, `updateStorage`, `removeStorage`, `listStorage`, the connection test and the edit form. Editing opens the same `AddDialog` frame with title "Edit storage" and primary "Save".

- [ ] **Step 1: Write the failing tests.** Empty state shows the storage empty text and the header "Add storage" button, with no inline fields. Clicking it opens the dialog with the five fields (label, endpoint, region, access key, secret). Editing an existing storage opens the dialog titled "Edit storage". Keep the existing connection-test test, adjusted to run inside the dialog.
- [ ] **Step 2: Run and see them fail.** `pnpm exec vitest run ui/app/test/settings/StorageIdentities.test.tsx`. Expected: FAIL on the layout assertions.
- [ ] **Step 3: Implement.** Replace the inline `adding` and `editing` forms with `ServicePage` and `AddDialog`. Keep the form state and the save calls. Keep the row view (`AccountRowView`).
- [ ] **Step 4: Run and see them pass.** Same command. Expected: PASS.
- [ ] **Step 5: Commit.** `git commit -m "Show object storage as a list with an Add storage dialog (M7)"`

---

### Task 6: Deploy hosts use the list and the dialog

**Files:**
- Modify: `ui/app/src/settings/DeployHost.tsx` (`DeployHostAccounts` and the per-host add toggle at lines ~181-253; help text at ~380)
- Test: `ui/app/test/settings/DeployHost.test.tsx`

**Interfaces:**
- Consumes: `ServicePage` (`addLabel: "Add account"`, empty text "No hosting accounts yet."), `AddDialog` (title "Add a Cloudflare account", primary "Connect").
- Keeps `bridge.saveDeployHostToken`, `bridge.removeDeployConnection`, `bridge.getDeployHost`, `bridge.listDeployHostProjects`, `unlinkDeployHost`. The "Account ID" field stays optional and inside the dialog.
- The help text at `DeployHost.tsx:380` becomes "Connect a hosting provider first, in Settings > Deploy hosts."

- [ ] **Step 1: Write the failing tests.** Empty host shows the empty text and the header button; the button opens the dialog with the token, name and account ID fields; Connect saves the token and the new connection appears as a row; the connection error shows inside the dialog. The existing DeployHost tests for linking a site to a project stay as they are.
- [ ] **Step 2: Run and see them fail.** `pnpm exec vitest run ui/app/test/settings/DeployHost.test.tsx`. Expected: FAIL on the layout assertions.
- [ ] **Step 3: Implement.** Replace the per-host `adding` toggle and the inline `Field` group with `ServicePage` and `AddDialog`. Keep the token save call. Update the help text.
- [ ] **Step 4: Run and see them pass.** Same command. Expected: PASS.
- [ ] **Step 5: Commit.** `git commit -m "Show deploy hosts as a list with an Add dialog (M7)"`

---

### Task 7: Settings page entries and callers open the right tab

**Files:**
- Modify: `ui/app/src/settings/AccountSettings.tsx` (`PAGES`, `Part`, the `body` switch around line 168)
- Modify: `ui/app/src/settings/Settings.tsx:152`, `OpenWeb.tsx:130` (and its `onOpenServices` props at 185, 237, 289, 341, 396), `StandardSitePanel.tsx:20,28,71,114`, `CrossPostPanel.tsx:125,146,315,335`, `outbox/OutboxDialog.tsx:10,16,20,45,116`, `content/EntryScreen.tsx:115`
- Test: `ui/app/test/settings/Settings.test.tsx`, `ui/app/test/settings/OpenWeb.test.tsx`, `ui/app/test/settings/CrossPostSettings.test.tsx`

**Interfaces:**
- `onOpenServices` becomes `onOpenServices(tab: ServiceTab): void`. Callers pass the tab for the service they need:
  - `StandardSitePanel` and the Bluesky destination (`CrossPostPanel`, `OpenWeb`): `"atproto"`.
  - Fediverse destination: `"fediverse"`.
  - Micropub destination: `"micropub"`.
  - dev.to destination: `"devto"`.
  - `OutboxDialog` rows: the tab of the job's destination (the job carries its destination kind; map it with one function `serviceTabFor(destination)` in `settingsTabs.ts`).
- `AccountSettings.tsx` `PAGES` gets one key per `ServiceTab`, each with one entry (`part` is the service's part, `title` the service name, `help` the existing help text).

- [ ] **Step 1: Write the failing tests.** `Settings.test.tsx`: the sidebar entry for "Bluesky and Standard.site" opens that page with its title; the old "Services" tab is gone. `CrossPostSettings.test.tsx`: the "Sign in" button on a Bluesky destination calls `onOpenServices("atproto")`. `OpenWeb.test.tsx`: the Standard.site button calls `onOpenServices("atproto")`. Add a unit test for `serviceTabFor` in `ui/app/test/settings/settingsTabs.test.ts` mapping each destination kind. This covers Review Focus 5.
- [ ] **Step 2: Run and see them fail.** Expected: FAIL.
- [ ] **Step 3: Implement.** Add `serviceTabFor`. Change the `onOpenServices` prop type and each call site. Update `PAGES` and `Part`, and remove the `services` key.
- [ ] **Step 4: Run and see them pass.** `pnpm exec vitest run ui/app/test/settings/`. Expected: PASS.
- [ ] **Step 5: Commit.** `git commit -m "Send each Services link to its own service tab (M7)"`

---

### Task 8: Full check, gallery, and manual pass

**Files:**
- Modify: `desktop/frontend/src/gallery/Gallery.tsx` only if `ServicePage` or `AddDialog` moved into `ui/components`. If they stayed in `ui/app/src/settings/` (as planned), no gallery change.

- [ ] **Step 1: Run the UI suite.** `pnpm test:ui`. Expected: all pass. Fix any test that still refers to the `services` tab or the inline form.
- [ ] **Step 2: Typecheck and format.** `pnpm typecheck` and `pnpm format:check`. Expected: no errors.
- [ ] **Step 3: Run the app.** `pnpm dev`. Check: six entries in Settings under the accounts group; each page has the same header, list and empty state; Add opens the dialog with the service's fields; Bluesky and Fediverse show the waiting state inside the dialog; a long endpoint in a row truncates (Review Focus 2); a failing server list shows the error, not the empty text (Review Focus 4); Standard.site's Sign in lands on Bluesky and Standard.site.
- [ ] **Step 4: Report.** Say which checks ran and their results. Report anything not checked in the running app.
- [ ] **Step 5: Commit only if fixes were needed.** Otherwise nothing to commit.

---

## Spec coverage

- Goals 1 (sidebar entries): Task 1.
- Goal 2 (same page layout): Task 2, used by Tasks 4 to 6.
- Goal 3 (same dialog frame): Task 3, used by Tasks 4 to 6.
- Goal 4 (empty state is a line plus the button): Task 2.
- Goal 5 (sign-in steps inside the dialog): Task 4.
- Goal 6 (remove keeps the confirm strip): Task 4 keeps `AccountSection`'s remove flow; existing tests pin it.
- Non-goals (no bridge change, Git untouched): Global Constraints, and no task touches `core` or the Git tab.
- Decided: object storage says "Add storage" (Task 5); Git excluded (Global Constraints).
- Deploy hosts on the shared list: Task 6.
