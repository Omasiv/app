# Forms as dialogs and bottom sheets: design

- Date: 2026-12-20
- ADR: 0130
- Scope: every form that adds or edits something in the app settings, "Connect" in a site's settings, and "Add site"

## Why

Adding or editing opens a new page, which takes the user off the list they were on. These are short tasks. The form should open
over the page and close back to it.

## Design (approved by the user, 2026-12-20)

- **Mac and iPad**: a centred dialog. On the Mac it is sized to its form. **iPhone and Duo**: a bottom sheet. Short forms open
  at half height and can be dragged up; long ones open at full height.
- Cancel is at the top left, and the main action (Add, Save, Replace) at the top right.
- An error keeps the sheet open, with what was typed, and shows beside the fields.
- The sheet cannot be swiped away once something was typed, or while it saves. Cancel always works, except while saving.
- The phone's page for one account stays, for viewing. Its actions open sheets, and the git identity is plain text with Edit.
- Onboarding stays full screen. Removals keep their confirmation.

## Approaches

1. **One shared sheet chrome that every form uses** (chosen). The rules above are in one place.
2. **A `.sheet` around each form, as "Add site" and "Connect" had.** Less to change, but each gets its own buttons and rules.
3. **The phone's account page as a sheet too.** Rejected by the user: Edit would be a sheet on a sheet.

## The builder's calls

- The browser sign-in to GitHub or GitLab has no form to save, so its bar has Cancel only, and "Open GitHub" stays in the page.
- A site that is being cloned cannot be stopped, and may take minutes. The button then reads Close, and the clone goes on.
- Testing a storage saves nothing, so its button reads Close.
