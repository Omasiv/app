# Form sheets: implementation plan

**Goal:** every add and edit form opens as a dialog or a bottom sheet.
**Spec:** `docs/superpowers/specs/2026-12-20-form-sheets-design.md`. **ADR:** 0130.
**Constraints:** macOS 14 and iOS 17; pills from `ButtonChrome`; no simulators; left uncommitted for review.
All paths are under `apple/Packages/OmasivUI/Sources/OmasivUI`.

## Review focus

- A swipe after typing, or during a save, does not close the sheet (Task 1 tests).
- An account removed on another device while its form is open shows that, with a way out (Task 2).
- A note about the wrong account does not stay after a new sign-in starts (Task 2).

## Tasks

- [x] **1. The shared sheet.** `Shared/FormSheet.swift`: `FormSheetState(hasInput:isSaving:)` with `canCancel` and
  `canSwipeAway`; `View.formSheet(title:state:height:closeTitle:action:)`. Tests in `FormSheetTests`.
- [x] **2. Settings forms.** `Sites/SettingsForm.swift`: `SettingsForm` (`Identifiable`), `SettingsFormView`,
  `View.settingsFormSheet(model:form:)`. The form cases leave `SettingsRoute`; the three account pages present with it.
- [x] **3. The forms.** Deploy token, storage, storage test, pasted secret, service sign-in and identity use `formSheet`, and
  `FormMainAction` goes. The device sign-in, the git token and Add site take `isSheet` and keep their onboarding screens.
- [x] **4. Checks.** `swift test` in `OmasivUI`, format lint, Mac and iOS Simulator builds.
