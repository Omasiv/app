# 0057: Post text is per collection, with the body and any field

- Status: accepted (2026-11-21); built.
- Builds on ADR 0054 (fediverse), ADR 0055 (Bluesky, Open web tab) and ADR 0056 (auto cross-post).

## Context

`.pressroom/bluesky.yml` and `fediverse.yml` already held one `template` per collection, but the Open web panel showed one text and wrote it into every collection, so a notes collection and a long-form blog had to post the same way. A template could only use `{title} {url} {summary} {tags}`, so an entry could not post its own text. And a body that fit in one post skipped the template altogether and was posted whole, a rule the person could not see.

## Decision

**One post text per collection.** Each collection row in Settings > Open web has its own mode, text and (fediverse) visibility or (Bluesky) link card. The files did not change shape.

**More values.** A template may use `{title} {url} {summary} {body} {tags} {date}` and the name of any field of that collection (`{author}`, `{read_time}`). `{body}` is the entry's text as plain text (markup removed, the same text the Standard.site document is searched by); `{date}` is `YYYY-MM-DD`; a list field is joined with commas. A name that is neither is refused when the settings load or save (`schema.CheckTemplateTokens`, one function for both services) and in the preview. A value is never read again as a token.

**`{body}` is cut first.** `fediverse.BuildText` shortens in this order: body (at a word, ending in an ellipsis), summary, tags from the end, title. The link is never cut. So `{body}\n\n{url}` posts as much of the body as fits the limit with the link in full.

**A fediverse text no longer needs `{url}`.** The rule came from the first fediverse slice with no recorded reason; posting, the idempotency key, the saved link and the limit count never depended on it, and Bluesky never had it. A note posted as `{body}` is complete without a link.

**The "short body posts whole" rule is gone.** The collection's text decides; a notes collection that wants the body sets `{body}`. A collection left on the default `{title} {url}` now posts the title and link even when the body is short (`BlueskyPreview.Whole` removed).

**The settings preview comes from the core.** `PreviewPostTemplate(siteID, {kind, collection, template, siteUrl, urlPattern})` builds the post for the collection's latest published entry (or an example when there is none) with `BuildText` and counts it as the service does; it makes no network call and saves nothing. The form calls it as the text changes, so the preview is the post, not a second copy of the rules in the interface. The old interface-side `fillTemplate`/`countPost` are deleted.

**One card per collection** (the design in the Open web canvas, without its accent edge on Auto cards). The header holds the name, a plain summary ("Not cross-posted", "Asks in the Publish dialog", "Posts on every publish") and an Off / Ask / Auto radio group (arrow keys move; Auto has a bolt and a line saying it posts without asking). An Off collection is only its header. Below it: writing on the left (text, value chips, link card or visibility) and on the right a preview that looks like the post (account, text with its links picked out, a link card for Bluesky) with a limit bar and "Fits / N left / N over the limit".

**Values are offered, not remembered.** Under each text, one chip per value (the six fixed ones and the collection's fields) inserts `{name}` at the cursor.

## Consequences

- API: `PreviewPostTemplate`, `PostTemplateInput`, `PostTemplatePreview`; `BlueskyPreview.Whole` removed; bindings, bridge, adapter and fake bridge updated.
- A template naming a field the collection later loses makes the settings invalid (the panel's "Fix needed" path) until it is edited.
- Not done: a value for the first image, per-collection site address, and choosing the preview entry.
