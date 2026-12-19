# Deploy hosts, Appearance and About: design

- Date: 2026-12-19
- ADRs: 0126 (deploy tokens), 0127 (appearance)
- Scope: slice 2 of the settings parity with Pressroom, on Mac, iPad, iPhone and Duo

## Why

A site's deploy status needs a token and a project ID, both typed into the site's settings. There is one token per host, so
work and personal accounts cannot be used together. A wrong token is saved without a word. Cloudflare cannot work at all: the
form asks for a project name, and the core needs `pages/<account>/<project>`. Pressroom has a page for the tokens and a list
to pick the project from.

Omasiv also has no way to choose light or dark or a palette, and nowhere to read the version.

## Goals

- Several deploy tokens per host, each checked before it is saved, with the sites that use it.
- A site picks its project from a list. Cloudflare Pages and Workers work.
- Tokens that are already saved keep working, with nothing to enter again.
- Theme and palette, kept on this device. Version and links.

## Not in this slice

- Update channel and update checks. They come with slice 5, as in the agreed order.
- Build logs and a list of builds. The core can read them; no screen does.
- Vercel team projects. The core reads a token's personal scope only (see `core/deploy/vercel.go`).
- The search field on the settings list.
- A licence row in About. The licence of this code is not decided (the user, 2026-12-19). Pressroom shows AGPL-3.0-or-later.

## Approaches

**Deploy tokens**
1. **Several per host, as synced records with the tokens in the keychain** (chosen by the user). The same shape as git
   accounts, so the rules and most of the code patterns exist.
2. **One per host, as now.** Less work, but work and personal accounts stay impossible, and adding them later moves every
   token a second time.

**Palettes**
1. **One observed choice that `Palette` reads** (chosen). A screen that uses `Palette.accent` redraws when the choice
   changes, and none of the 130 or so places that use `Palette` change.
2. **The palette in the SwiftUI environment.** The usual way, but every one of those places would have to read it.
3. **Rebuild the whole window on a change.** Simple, but it closes the settings page the person is on.

## Deploy hosts

### The data

**Deploy token** (synced, never the secret): id, host, name, the host accounts it reads (id and name), the account ID the
person typed (Cloudflare only), updated time, removed flag.

**Secret** (keychain): one item per token, under `deploy:<token id>`.

**Site**: gains an optional deploy token id and the project's name. The name is for display: Vercel's and Netlify's project IDs
do not say what they are.

### Which token a site uses

1. The token the site names, when it is for the site's deploy host.
2. With none named, the only token on that host.
3. With none named and several, none. The site's settings ask.

As with git accounts (ADR 0125), the token in use is written down on the sites that name none before a second token is added,
before one is removed, and before two lists merge. A token is never sent to another host.

### Adding a token

The form asks for the token and an optional name. For Cloudflare it first lists the permissions to tick, with a link to the
token page, and it has an optional account ID for tokens that cannot list accounts.

| Cloudflare permission (all Read) | For |
|---|---|
| Account · Cloudflare Pages | Pages |
| Account · Workers Scripts | Workers |
| Account · Workers Builds Configuration | Workers |

The host checks the token before anything is saved, and says which accounts it reads: the Netlify or Vercel user, or the
Cloudflare accounts.

- Refused: "Cloudflare refused the token. Check it and its permissions." Nothing is saved.
- No network: the message says so, and nothing is saved.
- It reads the same accounts as a saved token: it replaces that one, and the sites stay as they are.
- Otherwise it is added. With no name given, it takes the accounts' names.

### The page

A section per host: Netlify, Vercel, Cloudflare. The name changes from "Cloudflare Pages", because Workers are there too.

- A row shows the token's name and "Used by Field Notes, Darkroom" or "Not used by any site yet".
- **Mac and iPad:** Replace token and Remove are buttons on the row, and "Add a token" is under it.
- **iPhone and every Duo posture:** a row opens the token's page with its host, accounts, sites and the two actions. Nothing is
  behind a long press.
- A host with no tokens says so in one line, with "Connect Netlify".

**Replace token** checks the new one. If it reads none of the same accounts it is refused: "This token is for another account.
Add it as a new token instead."

**Remove** asks first and names the sites: "Field Notes uses this token. It stops showing its deploy status until you choose
another." When the token is shared through iCloud it also says that the other devices lose it. Pressroom refuses to remove a
token that a site uses. Asking first matches how Omasiv signs out of a git account.

### A site's settings

- **Host:** None, or a host. A host with no token shows "Connect Netlify", which opens the add form.
- **Token:** shown when the host has several, or when the site's own was removed.
- **Project:** a list read from the host, as "name", with the account when there are several and "(Worker)" for Workers.
- The saved project shows at once, before the list has loaded and when there is no network. A failed list shows the reason and
  "Try again", and the saved project stays.
- A saved Cloudflare project that is a plain name is matched to the list by name and selected when exactly one fits. Otherwise
  the site asks for it. It is saved when the person presses Save.

The token field leaves this form. Lists hold the projects the host returns in its first answer (100 for Vercel).

### Tokens saved before this change

On launch and after a sync, each old `deploy:<host>` item that has no record gets one. Its id is derived from the host, so two
devices make the same record. The secret is copied to the new key and read back. The old item stays until the token is
removed, because a device on an older build still reads it. A removed record is not made again.

The accounts of such a token are not known until a host is asked. They are filled in when its projects are first listed.

### Devices on an older build

The synced list stays at `v2`. An older build drops the new fields when it saves the list. A device with this change still has
them and puts them back on its next sync: tokens merge by id, and a site whose winning record names no token takes the one the
other record names, when both have the same deploy host.

## Appearance

- **Theme:** System, Light, Dark. It applies to the whole app, with menus, sheets and the keyboard.
- **Palette:** Default, Paper, Slate, Contrast, with Pressroom's values (`ui/theme/src/tokens.ts`).
- Each palette shows a small preview, half light and half dark. Mac, iPad and the Duo's full open show a two by two grid. The
  iPhone, the Duo's cover and book show a list.
- The choice applies at once and is read before the first screen is drawn, so the app does not flash another palette.
- It is saved in the device settings file and never synced: "These settings apply to this device only."
- A palette this build does not know shows as Default and is kept in the file.
- Red and the swipe actions' red and grey stay the same in every palette. The accent swipe action takes the palette's accent.

## About

| Row | Value |
|---|---|
| Version | from the app, with the build: `1.0 (1)` |
| Source | opens `https://github.com/omasiv/app` |
| Release notes | opens `https://github.com/omasiv/app/releases` |

Under them: "Bugs and ideas are welcome as issues."

## Where the pages are

| Group | Rows |
|---|---|
| Accounts | Git accounts, Deploy hosts |
| App | Appearance, Sync & offline, About |

The sidebar on the Mac and iPad and the list on the iPhone and Duo use the same groups and order. On the phone's list, Deploy
hosts shows how many tokens there are, Appearance the palette, and About the version.

## Core changes

- Check a token and return the accounts it reads. List a token's projects. Both take the host, the token and the optional
  account ID, and keep nothing (ADR 0011, 0043).
- A Cloudflare token with only the Pages permission works when the account ID is given.
- No token appears in a message.

## Testing

- **Core:** both calls on all three hosts against a test server: accepted, refused, no network, no accounts, Cloudflare with an
  account ID, Pages and Workers, and no token in any message.
- **Sync:** merges with the new records in any order, an older build's list, two tokens arriving on one host, and removal.
- **App:** moving old tokens once, a failed copy, adding, replacing, removing, the keychain failing at each step, a token never
  used for another host, plain Cloudflare names, and that changing iCloud sync keeps the theme and the reverse.
- **Palettes:** every palette in light and dark keeps 4.5:1 for text, muted text, accent and red on the page and on cards.
- **The user's checks:** how it looks on each target, real hosts, and iCloud between devices.
