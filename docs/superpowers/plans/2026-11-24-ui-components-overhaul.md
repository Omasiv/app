# UI components overhaul

Branch `m6/ui-components`. Goal: every screen in `ui/app` uses the Tamagui components in `ui/components`; no hand-rolled buttons, dialogs, notices, chips, form controls or settings rows. Milestone M6.

## Where it stands (2026-11-24 audit)

- About 36 app files import `@pressroom/components`.
- 586 raw `<button>`s in 112 files, plus `ctl-btn` in 15.
- Home-made dialogs (`alertdialog`, `pr-dialog`) in 26 files.
- Note styles (`as-note`, `pr-error`, `rd-note`, `ctl-notice`, `pr-status`) in 57 files.
- Chips (`pr-badge`, `ss-chip`, `as-chip`, `pr-row-chip`) in 20 files.
- Settings primitives in `settings/ss.tsx` (Sec, Card, Row, Seg, Note, Chip), used by 17 files.
- Hand-made menus and popovers in 7 files; raw `<kbd>` in 11.

## Rules

- A missing primitive is added to `ui/components`, with a test in `ui/components/test/` and an entry in `/gallery.html`. Never in `ui/app`.
- Screens keep their behaviour and their tests' roles and names. Tests that render a migrated screen use `renderScreen` (theme + toasts).
- Each phase ends green: `pnpm typecheck && pnpm test:ui && pnpm format:check`. Delete the CSS a phase replaces.
- One commit per phase or per feature folder.

## Phases

1. **Form primitives** in `ui/components/src/form/`: `Checkbox`, `Switch`, `TextField` (label, help, error), `Select`, `Segmented` (radio group), `Field` (label + control + help, the settings row), and `Tooltip` (replaces `HoverTip`).
2. **Settings onto the library** (done). `settings/ss.tsx` is gone: `Section`, `Card` (`danger`), `Field`, `Segmented` (`compact`), `Notice` (title optional, `success` kind), `Badge`; the header save hook moved to `settings/headerSave.tsx`. Left for the form-field pass: the `ss-rw dc-address` input rows in DeployHost and DeployCheck (and `.ss-inp` inputs), which keep their CSS until then.
3. **Dialogs** (done for modals). Confirmations, pickers, post and media dialogs use `Dialog`; an alert with nothing to type starts on its first action. Not modals, so later: side panels (Collections editor, Media details, Add site sheet) need a `Sheet`; Deploy checks, Reading settings and Quick save go with the popovers in phase 6; the image editor needs a full-screen `Dialog`. Held's Discard all stays an inline confirmation inside its dialog.
4. **Notices and chips** (done). Error, warning and info notes are `Notice` (with `actions` where they had buttons); chips are `Badge` (new `maxWidth` cuts long tags). `pr-status` stays: it is muted loading/empty text, not a notice; notes whose `id` a field's `aria-describedby` points at stay until those fields move to `TextField`.
5. **Buttons**, by feature folder: onboarding, content, drafts, files, media, library, reader, crosspost, outbox, held, deploys, health, home, shell.
6. **Menus, popovers and tabs** (done). `Menu` (actions list on `Popover`), `Tabs`/`TabPanel` (pill and inset surfaces, scrolling with edge arrows) and `Kbd` (`cap` for keycaps) are in the library; `shell/Menu`, `shell/TabStrip` and `useTabIndicator` are gone. Deploy checks and Reading settings sit on `Popover`; Quick save is a `Dialog`. Media's file-kind filter is a `Segmented` (it filters, it doesn't switch panels). The sidebar's spaces are two rows: a segmented places track, then sites that scroll with Add pinned; the collapsed rail keeps one site switcher. Still custom, for later pieces: the side panels and image editor (`Sheet`, full-screen `Dialog`) and the Reader's floating button (`Fab`).
7. **Clean-up** (done). CSS with no user is deleted (dead selectors dropped from lists that still style live ones); the last raw buttons and the `pr-seg` toggle groups are `Button` and `Segmented` (`iconOnly` options); AGENTS.md describes the library as what screens build from. `ctl-btn` is gone (the OPML picker and the crop button are `Button`s). `Sheet` (a right-edge panel, modal or not), `Dialog size="full"` and `Fab` are in the library: the Collections editor is a non-modal `Sheet`, the image editor a full-screen `Dialog`, and the Reader's article actions are `Fab`s. Still custom: Media details (a panel inside the page's layout, not an overlay) and the Add site card (a centred card on a blur, close to a `Dialog`).
