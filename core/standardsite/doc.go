// Package standardsite is the product layer for publishing a site to atproto (pressroom ADR 0016):
// the site's settings file, the publication and document records, the well-known file's body, and
// Bluesky posts for entries. It sits above core/atproto, which makes the calls, and knows nothing of
// git or content files: the caller supplies an entry's values. The git and frontmatter side (writing
// the record URI into the entry, pending records, retry) is the next layer.
package standardsite
