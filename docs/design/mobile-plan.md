# Mobile plan (Expo + gomobile)

Status: proposal, 2026-11-21. Nothing built. Decisions marked **Need** are the user's; everything else is a recommendation. Once agreed, record the architecture in an ADR (next number) and move milestones into `docs/plan.md`.

## 1. What mobile is for
Desktop is where a site is set up and tuned. The phone is for **capture and light editing**: jot or finish a post, fix a typo, add a photo, publish, save a link from the share sheet, read feeds. It is not for editing collections, SEO or feed settings, or the image editor.

**v0 mobile scope**
- Sign in (GitHub device flow, GitLab device flow, token entry), add a site (clone), switch sites.
- Entry list, schema-driven form, Markdown editor, drafts, local save, background sync, Publish, conflicts.
- Media: pick from the photo library or camera, insert into an entry (repo or S3 target).
- Library: quick save from the OS share sheet; browse saved items.
- Reader: reading slice (feeds, article, Like/Comment).
- Read-only: Deploys (status and logs), history.

**Not in v0:** Collections/Feed/SEO/Media settings editors, image editor, link checking and health, live preview with the site's generator (needs a subprocess), PDF copies, atproto sign-in (see risks), existing-checkout mode, keyboard shortcuts, command palette.

## 2. What we already have (checked in the code)
- `core/` is cgo-free; no `os/exec` outside the test git server. CI builds `tools/gomobile-smoke` (binds `api.New`) so this stays true.
- OS pieces are already interfaces or options: `core/secrets` (keychain), `Options.PreviewRunner`, `Options.RenderPDF`, `HTTPClient`, `CloneProgress`. Desktop implements them in `desktop/platform/`.
- Worktree-less git (ADR 0003) is the same path mobile needs: shallow, partial clone, no checkout, saves local, one fetch + one push to sync (ADR 0032).
- `ui/*` is shell-agnostic: `@pressroom/bridge` is the only way screens reach the core; the fake bridge runs the whole UI in tests. Tamagui (ADR 0023) and a memory router (ADR 0038) are used.
- Not done and not designed: phone layouts (plan item 23), a native bridge, any Expo code.

## 3. Architecture
```
 React screens (ui/*)   in an Expo DOM component (webview)   [phase 1]
        │  Bridge = async function props (Expo DOM actions)
 Expo app (RN): navigation shell, share extension, photo picker, secure storage
        │  local Expo module (Swift / Kotlin)
 gomobile framework: core/mobile  (one entry point)
        │
 core/api (unchanged JSON API)
```

**Bridge to Go.** gomobile only exports simple types, and `api.Service` has hundreds of methods. So a new package `core/mobile` exposes one dispatcher: `Call(method, argsJSON string) (resultJSON string, err error)` plus `Cancel(id)` and an event callback interface (clone progress, sync done, deploy refreshed). The dispatcher is generated from `api.Service` by reflection at start-up (method table), so a new API method needs no mobile work. Errors keep the tagged form the UI already reads (`conflictOf`, offline). `ui/bridge` gets a second implementation (`mobile.ts`) over the Expo module, next to `wails.ts`.

**UI host.** Phase 1: the whole existing React app runs inside one Expo DOM component (`'use dom'`), with bridge methods passed in as props. This reuses every screen, the CodeMirror editor and the tests, and proves the stack fastest. Phase 2: replace the pieces where a webview feels wrong with native screens (the entry list, the navigation bar and tab bar, sheets), keeping the editor and forms in the DOM component. Phone layouts come first in either phase: sidebar becomes a drawer or bottom tabs, panels stack, targets are 44 pt.

**Platform pieces to implement natively**
| Piece | iOS | Android |
|---|---|---|
| `core/secrets` | Keychain | Keystore-backed encrypted prefs |
| Sign-in | device flow shows a code and opens the browser; later a GitHub App web flow with a universal link | same |
| Share sheet to Library | Share extension (needs an App Group to hand the link to the app) | Share intent |
| Photos and camera | PHPicker / camera | Photo picker / camera |
| Background sync | foreground + `BGAppRefreshTask` (best effort) | WorkManager |
| Files | app sandbox clones | app-private storage |
| Capabilities | UI hides desktop-only features | same |

**New core API:** `GetCapabilities` (preview, pdf, localOAuth, existing checkout...) so screens hide what the platform cannot do, instead of every screen asking "am I mobile?".

## 4. Milestones
- **MB0, spike (about 2 weekends, do first).** gomobile framework and AAR called from an Expo dev build on a real iPhone and Android phone: clone a real GitHub repo, `SaveDraft`, `Sync`, `Publish`. Measure app size, clone time and memory on a ~100 MB site, and JS⇄Go overhead on a 2,000-entry list. Pass/fail decides: if it fails, mobile switches to isomorphic-git and two sync implementations (`docs/design/technical-feasibility.md` section 5).
- **MB1, bridge.** `core/mobile` dispatcher + events, `GetCapabilities`, `ui/bridge/mobile.ts`, a contract test that runs the bridge conformance tests against it, CI builds the iOS and Android artifacts.
- **MB2, shell.** Expo app, DOM host of the existing UI, secrets, sign-in, add site (clone with progress), phone layouts for Home, entry list and settings.
- **MB3, writing.** Entry form and editor on a phone (soft keyboard, selection, toolbar), drafts, sync, publish, conflict dialog, offline.
- **MB4, media and capture.** Photo and camera insert, share extension to Library, quick capture.
- **MB5, reading.** Library and Reader on a phone; read-only Deploys.
- **MB6, ship.** Background sync, notifications for "published / deploy failed" (optional), TestFlight and Play internal testing, store listings, privacy labels.

## 5. Risks
1. **Binary size and memory.** go-git plus the core may be 25 to 40 MB per architecture; a big clone on a low-memory phone may fail. Mitigations: partial clones (ADR 0003), warn above ~200 MB, strip symbols; measured in MB0.
2. **gomobile friction.** Callbacks across the boundary, goroutines in the background, iOS suspending the app mid-push. Saves are local-first, so a killed push just retries; keep the dispatcher stateless apart from the Service.
3. **DOM component limits.** Each DOM component is its own webview; function props are async; no shared state with native. Fine for one big component, awkward for many small ones (another reason phase 1 is one).
4. **atproto sign-in.** The desktop uses a localhost OAuth client (ADR 0016); a phone needs a hosted client metadata document on a real domain and a universal-link redirect. Postponed until there is a domain; atproto publishing still works for sites signed in on desktop only if tokens sync, which they do not (keychain is per device).
5. **go-git v6 is a beta**, pinned; the mobile path leans on it harder than desktop.
6. **Editing Markdown on a phone** is its own design problem (CodeMirror 6 on touch is workable but needs a toolbar and care with selection). Prototype it in MB0.
7. **Image encoding** (WebP/AVIF in ADR 0039) is pure Go but slow on a phone; may need to be off by default there.
8. **Store review:** a Git client with sign-in needs a privacy policy and a test account.

## 6. Need from the user
1. **iOS first, Android first, or both at once?** Recommendation: iOS first (the spike covers both, shipping starts with one). - build both ship iOS
2. **Apple Developer and Google Play accounts:** needed for device builds, TestFlight and the share extension; is there one? - Apple Developer account
3. **Minimum OS:** iOS 17+, Android 10+ unless you say otherwise. - sounds good
4. **Rename:** `pressroom` is a codename and the app id and store listing need the final name; when will it be decided? - pending
5. **A domain** for atproto client metadata and universal links (can wait until MB4+). - pending

## 7. First steps
1. Agree scope (section 1) and the answers in section 6.
2. Run MB0 on `main`: `core/mobile` stub, a throwaway Expo app in `mobile/` (the README says not to add code until asked: this is the ask).
3. Write the ADR from the result.
