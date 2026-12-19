# Git accounts: design

- Date: 2026-12-19
- ADR: 0125
- Scope: slice 1 of the settings parity with Pressroom, on Mac, iPad, iPhone and Duo

## Why

Pressroom lets a person sign in to several accounts on one git host, see what each is used for, and set the name on its
commits. Omasiv keeps one sign-in per host: a second GitHub account replaces the first. Its Accounts page can add a
sign-in but cannot renew, replace or remove one.

The work after this slice: app pages (Appearance, About, Deploy hosts), services, the Library and Reader repositories, and
the pages that need a missing feature first.

## Goals

- Several accounts per host. Each site uses one of them.
- The Git page does what Pressroom's does: who is signed in, the state of each sign-in, the sites that use it, sign in
  again, replace a token, sign out, and the commit identity.
- Existing sign-ins keep working after the update, on every device, without signing in again.

## Not in this slice

- Any other settings page, and the search field on the settings list. Search comes with the pages that need it.
- Using the identity on commits. No screen in Omasiv makes a commit yet. The identity is saved and synced now, and the
  editing work reads it.
- Checking a pasted token against its host. Pressroom does not check it when it is added either.
- Deploy tokens. They keep their own keychain items.

## Approaches

1. **An id derived from the host and the username** (chosen). Two devices that hold the same sign-in give it the same id
   with nothing to coordinate, as site ids do (ADR 0109). Signing out and back in gives the same id, so the sites
   reconnect. Cost: a person who renames their account on the host signs in as a new account and picks it for their sites.
2. **A random id, as Pressroom has.** It survives a rename. But two devices that update at the same time would each
   make their own id for the same sign-in, and the person would see the account twice.
3. **The host's own user id.** It survives a rename too. But the saved sign-ins do not have it and a pasted token has none,
   so the update would need the network and a working token on every device.

## The data

**Account** (synced, never a secret): id, host, provider, username, label, author name, author email, updated time, removed
flag. The label starts as `username@host`.

**Token** (keychain): one item per account, under `git:<account id>`.

**Site**: gains an optional account id.

### Which account a site uses

1. The account the site names, when it is for the site's host.
2. With none named, the only account on that host.
3. With none named and several accounts on the host, no account. The site's settings ask for one.

An account is never used for another host. A site whose account is signed out does not move to another account by itself.

When a second account is added on a host, the sites there that name no account are given the first one, so adding an
account never changes what a site uses.

## Moving the sign-ins that are there now

On the first launch after the update, on each device:

1. The account records get their derived id and label. Nothing else in them changes.
2. Each account's token is copied from the old keychain item to the new one, only when the new one does not exist and the
   old item's username is that account's.
3. The copy is read back. A token that cannot be copied stays where it is, its account shows "Needs sign-in", and the app
   tries again on the next launch. The sites still load.
4. The old item is kept, because a device that has not been updated still uses it. Signing out of the account removes both.

The synced list moves to a new record, because a build without this change would drop the second account of a host when it
saved the list. The old record is merged in, never written again, and left in place.

**Known limit.** A host such as GitHub replaces the refresh token each time it is used. While one device is updated and
another is not, both hold copies of the same sign-in, and one can be signed out. The account then shows "Sign-in expired",
and signing in again fixes it. Updating all devices together avoids it.

## The Git page

The row and the page are called **Git accounts**. Two sections, as in Pressroom.

```
Git host accounts
  (AL)  alice            Signed in          [Sign in again] [Sign out]
        github.com · Field Notes, Darkroom
  (AW)  alice-work       Sign-in expired    [Sign in again] [Sign out]
        github.com · No sites
  (AL)  alice            Token              [Replace token] [Remove]
        git.example.com · Docs
GitHub and GitLab sign-ins, used to clone, push and read deploy status.
  [Add GitHub account] [Add GitLab account] [Add host with a token]

Git identities
  (AL)  alice@github.com       Default      All sites except Docs   [Edit]
        commits as Alice <alice@example.com>
The name and email on commits the app makes.
```

| State | When |
|---|---|
| Signed in | The host accepted the sign-in, or could not be reached |
| Token | A pasted token |
| Sign-in expired | The host refused the sign-in |
| Needs sign-in | The account came from another device and this one has no token for it |

The page asks each GitHub and GitLab account's host once when it opens. The answer gives the state and the picture. Being
offline never shows as expired. Without a picture the row shows initials.

### Per target

- **Mac:** a grouped form (ADR 0115). The actions are buttons on the row.
- **iPad:** a list with the same buttons on the row. They wrap under the name when the column is narrow or the text is large.
- **iPhone and Duo:** one list, with the add actions in a + menu in the header. A row shows who, the state and the sites. A
  tap opens the account's page, which holds its actions and its identity. Nothing is behind a long press.

The layouts come from the registry (ADR 0105). On the Duo the page is the detail beside the settings list, as ADR 0113 has it.

### Actions

- **Sign in again** runs the sign-in for that host and renews the account in place. If the person signs in as someone else,
  that account is added, and the page says the first one still needs signing in.
- **Replace token** asks for the token only.
- **Sign out** (Remove, for a token) asks first and names the sites that use the account. When the sign-in is shared
  through iCloud it also says that the other devices are signed out, even if sync has been turned off since. The sites stay listed with their local copies, and signing in to the same account
  reconnects them.
- **Edit identity:** label, author name, author email. The label is required. The email must contain an @ and no spaces.

The **default** identity is the account most sites use; on a tie, the first. It is also the name at the top of the
settings sidebar.

## Outside the settings page

- **Adding a site:** with several accounts, the person chooses whose repositories to list. The site keeps that account.
- **A site's settings:** an Account row, shown when its host has several accounts or the site's account is signed out.

## Core

Two calls, one for GitHub and one for GitLab, that take a token and return the username and the picture's address. A
refused token is the `auth` code. They extend the request the sign-in already makes. Nothing is stored in the core.

## Differences from Pressroom

| Pressroom | Omasiv | Why |
|---|---|---|
| Refuses to sign out of an account a site uses | Asks first, naming the sites | With one account, a person could only sign out by removing every site. Signing back in reconnects them |
| Long-press menu on the phone | A page per account | Nothing hidden |
| Username optional with a token | Required, as it is now | The id is made from it |

## Tests

- The id is the same for the same host and username in any letter case, and differs across hosts.
- Merging keeps two accounts on one host; the merge rules of ADR 0099 still hold.
- The move: records, tokens, a failed copy, a second launch, and a list from a device that has not been updated.
- The account a site uses, for each rule above, including an account on another host.
- Changing a site's deploy settings, or its id being migrated, keeps its account.
- Signing out removes both keychain items and leaves the sites and their local copies.
- The states, "used by" wording, default identity and email rule.
- The core calls: accepted, refused, and unreachable, against a local test server.

The keychain itself is tested only in a signed app, as ADR 0110 notes. The look on each device is the product owner's check.
