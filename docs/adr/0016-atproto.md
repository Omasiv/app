# 0016: Atproto: Standard.site documents and Bluesky posts

- Status: accepted (2026-11-17)
- Completes the third identity group reserved in ADR 0015.

## Context

Any site can be published to the atproto network: its entries become `site.standard.document` records under one `site.standard.publication`, so readers can find and follow them across atproto apps, and an entry can be posted to Bluesky. Project DG already has a working atproto client, but it keeps its own state files. Here the app owns the Markdown, so the link between an entry and its record can live in the entry itself.

## Decision

**The client is ported from Project DG** into `core/atproto` (MIT, notice in `doc.go`): handle and DID resolution, OAuth with PAR, PKCE and DPoP, the XRPC client, and refresh. Additions:
- `putRecord`, `getRecord`, `deleteRecord`, `uploadBlob`;
- TID record keys;
- a pluggable DNS lookup;
- an RFC 9207 `iss` check on the authorization response.

Tests run against `core/internal/fakepds`, an in-process PDS and authorization server. `PRESSROOM_REAL_ATPROTO=1` runs an opt-in check against a real account.

**The OAuth client is the development localhost client** (`http://localhost?redirect_uri=…&scope=…`), with the callback on `127.0.0.1` and a random port. It needs no hosting. Its sessions are shorter-lived than a hosted client's. Once the app has its final name and a domain, a hosted `client-metadata.json` replaces it. Nothing else changes.

**Atproto identities.**
- An atproto identity is the account's DID, handle and PDS, kept in `atproto.json`.
- The session (tokens, DPoP key and nonce) is one keychain value under `atproto:<id>`.
- The session is refreshed a minute before it expires, or after a refused token, one refresh per identity at a time.
- Signing in again as a known DID replaces that DID's session.
- Removing an identity is refused while a site publishes as its DID.

**Site settings are a committed file, `.pressroom/atproto.yml`,** separate from the content config so they work with any config source. It holds:
- the DID;
- the publication record's URI;
- the site's https address;
- the frontmatter key the app owns (`atproto` by default);
- the repo path of the well-known file;
- per collection: `publish: all | explicit` and a URL pattern (`{slug}`, `{year}`, `{month}`, `{day}`).

`schema.Load` validates it against the collections. An invalid file never blocks the site: atproto is off, Settings shows why, and turning atproto off still works. The frontmatter key can't be changed once atproto is on. Turning atproto on works in this order:
1. Check the input.
2. Write the publication record.
3. Commit the settings and the well-known file. The well-known file holds the publication URI and is served by the site as `/.well-known/site.standard.publication`.

If the commit fails, the record is deleted. Turning atproto off removes both files and the publication record. Document records stay.

**Entries name their records.** Under the site's key, an entry may hold:
- `uri`: its document record;
- `publish`: an explicit opt-in or opt-out;
- `bluesky: {uri, cid}`: its post.

The form never shows or sends this key. On Publish:
- The app chooses the record key (a TID) and writes the URI into the squash commit itself. The draft branch is never rewritten, so a failed publish leaves the draft exactly as the editor saw it.
- The record is written after the push.

So the file and the record always name each other, and a crash can leave only a URI with no record behind. That state is **pending**, which `GetEntryAtproto` finds by asking the PDS. `RetryAtproto` writes the record again. A failed record write never fails the publish. Publishing while signed out on this device is the same state.

Direct saves rewrite an existing record. They never create one.

Which entries publish:
- In an `all` collection, every entry publishes unless it opts out.
- In an `explicit` collection, an entry publishes only once it opts in. The editor offers this as "Also publish to atproto" on Publish.

The record carries:
- title;
- path (from the URL pattern);
- `publishedAt` (from the entry's date);
- `updatedAt`;
- description;
- tags;
- a plain-text copy of the body, for search;
- `bskyPostRef` once posted.

**Bluesky posts happen only on the user's action**, "Post to Bluesky…". This is allowed only for a published entry that has a document record and no draft. The post:
- is counted in graphemes (300) and bytes (3000);
- carries link facets with byte offsets;
- is pre-filled with the entry's whole text when it fits in one post, else with its title and description; the user edits it freely;
- carries an external card linking the entry, with a thumbnail uploaded from the repo when the entry names one, only if the user leaves "Attach a link card" on.

The post's record key is the document's, so retrying after a failed commit replaces the post instead of posting twice. The post's reference is committed under the entry's key and added to the document record. An entry is posted once.

**The site's templates link pages to records.** The app commits the well-known file. Settings shows the `<link rel="site.standard.document">` tag to add to page heads, and checks that the live site serves the well-known file.

## Consequences

- The repo is the source of truth for which entries are on atproto. A second device sees the same state without any local files.
- A record write happens after a push, so there is a window where the site is published but the record is not. The editor shows this as pending and offers Retry.
- Deleting an entry or unpublishing it does not delete its record yet.
- Editing the site's address or URL patterns does not rewrite existing documents until they are next published.
- The localhost client is a development measure. Hosting the client metadata is a separate step once the name and domain are settled.
