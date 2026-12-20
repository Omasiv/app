# 0130: Forms that add or edit open over the page, as a dialog or a bottom sheet

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Supersedes: the part of [0112](0112-app-settings-and-sync-offline.md) that pushes sign-in screens onto the settings page
- Related: 0105, 0113, 0115, 0125, 0126, 0128; design `docs/superpowers/specs/2026-12-20-form-sheets-design.md`

## Context

ADR 0112 replaced the sign-in sheets with pushed pages. Since then the settings gained forms for git accounts, deploy tokens
and services, and each one takes the user off the list they were on. "Add site" and "Connect" were sheets already, each with
its own buttons.

## Decision

1. **A form that adds or edits opens over its page**: a centred dialog on the Mac and the iPad, a bottom sheet on the iPhone
   and the Duo. A page is for viewing. The settings stay a page (ADR 0112).
2. **Every form uses `formSheet`** (`Shared/FormSheet.swift`): Cancel at the top left, the main action at the top right. New
   forms use it too, and are added as a `SettingsForm`, not a `SettingsRoute`.
3. **Typed text is not lost by accident.** A sheet with input, or one that is saving, cannot be swiped away. Cancel works
   except while saving. An error keeps the sheet open.
4. **The phone's page for one account stays** and opens the sheets. The git identity on it is read-only, with Edit.
5. **Onboarding stays full screen**, and a removal keeps its confirmation.

## Consequences

- The list stays in view, and all forms behave alike.
- The sign-in and token screens have two presentations: full screen in onboarding, and a sheet elsewhere.
- Revisit if a form grows steps of its own, or needs a second sheet on top.

## Alternatives considered

- **Pushed pages, as now**: the user loses their place for a short task.
- **The phone's account page as a sheet**: Edit would open a sheet on a sheet.

## Verification

- `FormSheetTests`: when a sheet may be closed.
- Builds for macOS and the iOS Simulator.
- Not verified: how the sheets look on each device, above all the Duo fully open, where the system may centre them.
