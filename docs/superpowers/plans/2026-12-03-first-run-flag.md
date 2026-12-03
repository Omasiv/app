# First-run flag Implementation Plan

> **For agentic workers:** Executed natively in this session (small change, three source files). Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** First run is a stored flag (`omasiv.onboarded`), so removing the last site and relaunching with no sites land on Home, and Home with no sites reaches Accounts.

**Architecture:** A small module holds the flag. The Shell sets it once the device has a site and reads it at startup. The last-site removal in the site route stops redirecting to add-site.

**Tech Stack:** React, react-router memory router, Vitest with Testing Library, localStorage.

**Spec:** `docs/superpowers/specs/2026-12-03-first-run-flag-design.md`

## Global Constraints

- The in-use account rule stays (ADR 0009, ADR 0053): no change to `core/api`.
- Flag key is exactly `omasiv.onboarded`, stored in localStorage, read and written through try/catch like `omasiv.sidebar`.

## Review Focus

- A device with an account but no sites and no flag (one that predates this change) must not see the add-site page. Covered by Task 2.
- The flag must not leak between tests. Covered by Task 1.

---

### Task 1: Flag module and test isolation

**Files:**
- Create: `ui/app/src/shell/onboarded.ts`
- Modify: `vitest.setup.ts` (clear the key in `afterEach`)

**Interfaces:**
- Produces: `readOnboarded(): boolean`, `markOnboarded(): void` (exported from `ui/app/src/shell/onboarded.ts`).

- [ ] **Step 1: Create the module.** `readOnboarded` returns `localStorage.getItem("omasiv.onboarded") === "yes"`, returning `false` on error. `markOnboarded` sets it to `"yes"`, ignoring errors.
- [ ] **Step 2: In `vitest.setup.ts`, inside the existing `afterEach` try block, also `localStorage.removeItem("omasiv.onboarded")`.**
- [ ] **Step 3: Run** `pnpm exec tsc -p tsconfig.ui.json --noEmit` and expect no errors.

### Task 2: Startup and flag setting in the Shell

**Files:**
- Modify: `ui/app/src/shell/Shell.tsx` (startup effect, around the `Promise.all([bridge.listSites(), bridge.listAccounts()])` block)
- Test: `ui/app/test/shell/FirstRun.test.tsx`

**Interfaces:**
- Consumes: `readOnboarded`, `markOnboarded` from Task 1.

- [ ] **Step 1: Write the failing tests** in `ui/app/test/shell/FirstRun.test.tsx`, using `App` and `createFakeBridge`:
  - no sites, no accounts, no flag → the intro heading `omasiv` is shown (existing behaviour).
  - no sites, one account, no flag → Home is shown, not the intro.
  - no sites, flag set → Home is shown, not the intro.
- [ ] **Step 2: Run** `pnpm exec vitest run ui/app/test/shell/FirstRun.test.tsx` and expect the second and third tests to fail.
- [ ] **Step 3: Implement.** In the startup `.then`, replace the `s.length === 0` branch with: first run (`s.length === 0 && a.length === 0 && !readOnboarded()`) goes to onboarding add-site; otherwise go to Home. Add `useEffect(() => { if (sites.length > 0) markOnboarded(); }, [sites]);`.
- [ ] **Step 4: Run** the same test file and expect all three to pass.

### Task 3: Removing the last site lands on Home

**Files:**
- Modify: `ui/app/src/routes/SiteRoutes.tsx` (the `onSiteRemoved` handler, around line 506)
- Test: `ui/app/test/shell/FirstRun.test.tsx` (one more case)

- [ ] **Step 1: Write the failing test:** seed one site and one account with the flag set, open the site's Settings, click "Remove this site", confirm "Remove site", and expect Home (not the intro or add-site) to be shown.
- [ ] **Step 2: Run** the file and expect the new test to fail.
- [ ] **Step 3: Implement.** In `onSiteRemoved`, when `rest.length === 0`: `c.setSiteId("")` and dispatch `{ type: "replace", screen: { kind: "home" } }`. Otherwise `c.setSiteId(rest[0].id)`.
- [ ] **Step 4: Run** the file and expect all cases to pass.

### Task 4: Verify

- [ ] **Step 1: Run** `pnpm typecheck` and expect exit 0.
- [ ] **Step 2: Run** `pnpm test:ui` and expect the only failure to be the pre-existing `StorageIdentities` case, if it still fails.
