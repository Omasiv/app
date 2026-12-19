# Services: design

- Date: 2026-12-19
- ADRs: 0128 (service accounts), 0129 (browser sign-in)
- Scope: slice 3 of the settings parity with Pressroom, on Mac, iPad, iPhone and Duo

## Why

Pressroom keeps the accounts a person's sites use in Settings: Bluesky and Standard.site, Fediverse, object storage, Micropub and
dev.to. Omasiv has only deploy hosts. The core can already sign in to four of the five, and no screen calls it.

## Goals

- A page for each service, all with the same layout: the accounts, which sites use them, and one way to add.
- Accounts appear on every device that syncs.
- Sign-in through the browser on every target, with no listener in the app.

## Not in this slice

- Posting, and each site's settings for posting and storage. Until they exist, an account can be added but not used. The pages do
  not promise more: "Used by" shows what a site's own settings name.
- Likes and replies (held, ADR 0038), and Micropub's browser sign-in (IndieAuth, ADR 0052).
- Revoking access on the service. Signing out deletes the sign-in here; the person can revoke the app on the service itself.

## Approaches

**How the browser returns to the app**
1. **Apple's sign-in sheet with the app's own address** (chosen by the user). One way for every target, with no listener and no
   new entitlement. Bluesky needs a public file on omasiv.com.
2. **A listener on 127.0.0.1, as Pressroom has.** Nothing to publish, but it keeps Bluesky's development client, needs the
   network server entitlement in the sandboxed Mac build, and can stop when iOS suspends the app.

**Records**
1. **One record type for all five services** (chosen). The list, the merge and the removal are written once.
2. **One type per service.** Clearer fields, but five copies of the same merge rules, and a change to the synced list each time.

## Where the pages are

| Group | Rows |
|---|---|
| Accounts | Git accounts |
| Services | Bluesky & Standard.site, Fediverse, Object storage, Micropub, dev.to, Deploy hosts |
| App | Appearance, Sync & offline, About |

Deploy hosts moves from Accounts, as in Pressroom. On the phone's list each service shows how many accounts it has.

## The page

```
Fediverse
  @alice@mastodon.social      [Sign in again] [Sign out]
  Used by Field Notes
  [Add account]
Mastodon and compatible servers, for posting entries.
```

- **Mac and iPad:** the actions are buttons on the row. **iPhone and every Duo posture:** a row opens the account's page with the
  same actions. Nothing is behind a long press.
- With no accounts: one line and the Add button.
- Buttons use the app's pills (ADR 0115). Sign out and Remove have the destructive role.

| Service | Account's name | To add | Actions |
|---|---|---|---|
| Bluesky & Standard.site | `@handle` | handle, then the browser | Sign in again, Sign out |
| Fediverse | `@acct` | server, then the browser | Sign in again, Sign out |
| Object storage | the label | provider, label, endpoint, region, access key, secret | Edit, Test, Remove |
| Micropub | the endpoint's host | endpoint, access token | Replace token, Remove |
| dev.to | the username, or the name given | API key, optional name | Replace key, Remove |

**"Used by"** comes from the settings file each site keeps in its repository, read from the clone without using the network. A
site that is not on this device cannot be counted, so a removal says: "Sites that aren't on this device are not listed." Object
storage does not show it until a site can choose its storage.

## Adding

**Bluesky and Fediverse**
1. The person types a handle or a server and chooses Sign in. A wrong handle or a server that does not answer is said before a
   page opens.
2. Apple's sheet opens the service's page. The person approves there.
3. The sheet closes and the account is listed.

- Cancelling goes back to the form, with the text still in it and no error.
- Declining says "The sign-in was declined."
- Signing in again opens with the account filled in. If another account comes back, nothing is saved: "That is a different account."
- The sheet shares the browser's cookies. When another account on the same server is already added, it uses a private session, so
  the browser does not return the first account again.
- A Fediverse server that refuses the app's address shows a code instead. The form then opens the page in the browser and asks
  for the code.

**Micropub and dev.to** are checked with the service before anything is saved. Refused: "dev.to refused the key." The same account
added again replaces the saved one.

**Object storage** has a list of providers that fills in the endpoint and region: Cloudflare R2, Amazon S3, Backblaze B2, Wasabi,
other. The endpoint must be https. Keys cannot be checked without a bucket, so saving does not check them. **Test** takes a bucket
name and lists its first page: "The keys can read photos." or the reason they cannot. It writes nothing. In Edit, empty keys keep
the saved ones.

## Removing

It asks first and names the sites, as signing out of a git account does: "Field Notes uses this account. It can't post with it
until you choose another." Pressroom refuses instead. The account leaves every device that syncs. Each device deletes its own
sign-in when the removal arrives.

## The data

**Service account** (synced, never a secret): id, service, the account's identity on the service, label, address and region
(storage), updated time, removed flag.

| Service | Identity | Id |
|---|---|---|
| Bluesky | DID | derived from service and identity |
| Fediverse | `acct` | derived |
| Micropub | endpoint | derived |
| dev.to | username | derived |
| Object storage | none | random |

A derived id makes the same account one record on every device. A handle can change, so Bluesky uses the DID.

**Secret** (keychain): one item per account, `service:<id>`. A Bluesky session is under `session:<id>`, so that turning iCloud
sync on can leave it where it is.

| | Synced through iCloud Keychain |
|---|---|
| Fediverse, storage, Micropub, dev.to | yes, when iCloud sync is on |
| Bluesky | never |

Bluesky replaces a session's refresh token each time it is used, so two devices with one session would sign each other out. The
account is listed on the other devices as "Not signed in on this device", with Sign in and the handle filled in.

The synced list stays at `v2`. An older build drops the new records when it saves, and a device with this change puts them back, as
with deploy tokens (ADR 0126).

## Bluesky sign-ins last two weeks at most

The atproto specification limits apps that cannot keep a secret to two weeks for a whole session, renewals included. A longer one
needs a server of ours to hold a key, which Omasiv does not have. So:

- the row shows when this device signed in, and after 14 days it says "Sign in again";
- a refusal from the server says the same, whenever it comes.

## The file on omasiv.com

`site/public/oauth/client-metadata.json`, copied into the built site unchanged and served by Cloudflare:

```json
{
  "client_id": "https://omasiv.com/oauth/client-metadata.json",
  "client_name": "Omasiv",
  "client_uri": "https://omasiv.com",
  "application_type": "native",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": ["com.omasiv:/oauth/callback"],
  "scope": "atproto blob:*/* repo:app.bsky.feed.like?action=create&action=update&action=delete repo:app.bsky.feed.post?action=create&action=update repo:site.standard.document?action=create&action=update&action=delete repo:site.standard.publication?action=create&action=update&action=delete",
  "token_endpoint_auth_method": "none",
  "dpop_bound_access_tokens": true
}
```

- It must answer 200 with `application/json`, with no redirect and no bot check.
- The scope lists likes, which the app does not ask for yet. A request may ask for less than the file lists, so adding likes later
  needs no new file, only a new sign-in.
- The address must never change: it is the app's identity with every Bluesky server.
- A core test compares the file with the address, the return address and the scopes the core uses.

## Core changes

- Bluesky's sign-in uses the hosted client when the return address is the app's, and keeps the development client for a loopback
  address, for tests.
- A call that lists a bucket's first page with given keys, to test a storage.
- A call that returns the accounts a site's settings name: Bluesky, Standard.site, Fediverse, Micropub, dev.to.
- No key, token or code appears in a message.

## Order

1. Records, secrets and the shared page, with dev.to and Micropub.
2. Object storage.
3. The sign-in sheet, with Fediverse.
4. Bluesky. It can be built and tested against the fake server, but it is not shown until the file is live and has been checked.

Publishing the site is the user's step. The file can go live without the rest of `dev`.

## Testing

- **Core:** the hosted client and the file agree; a full sign-in with the app's address against the fake server; the bucket test
  accepted, refused, missing and offline; the accounts a site names, with broken settings files; no secret in any message.
- **Sync:** merges in any order, an older build's list, the same account added on two devices, removal and adding again.
- **App:** each service added, replaced and removed; the keychain failing at each step; a Bluesky session never shared, also when
  iCloud sync is turned on later; cancel, decline, a wrong state, another account; 14 days.
- **The user's checks:** how it looks on each target, real accounts on each service, and iCloud between devices.
