# 0064: Search

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0063 (site overview), ADR 0055 (the publish branch and drafts). In pressroom: `core/api/search.go`,
  `search_index.go`.

## Context

An editor finds an entry by its title, its body or a tag. Pressroom searches every local site, keeps a per-site index,
and checks that no site changed during the search, retrying if one did.

Omasiv's core works on one site per call, and a `content.Snapshot` is one consistent view of the publish branch and its
drafts. A search over one snapshot cannot see two states of the site, so the cross-site retry and the per-site index
are not needed here.

## Decision

1. **One snapshot per search.** `search.Run` takes a `content.Snapshot` and searches the entries of every collection with
   each entry's draft applied. Drafts are searched, and a hit says it is a draft (`Draft`).
2. **Ranking, as pressroom.** An entry scores 5 when its title equals the query, 4 when the title starts with it, 3 when
   the title contains it, and 1 when only the body does. A tag scores 2. Hits sort by score, then by path, then by kind.
   Matching ignores case.
3. **Titles follow the content layer's rule.** The title is the entry's `title`, `name` or `heading` field, else its slug
   (`content.TitleOf`, now exported). A listing titles an entry by its slug when its file is not on the device, so the
   search reads the title from the opened entry.
4. **Tags.** Every list field of strings is searched. A tag is a hit once per entry per field.
5. **Limits.** The query is at most 200 characters (`MaxQueryRunes`); kinds are `entry` and `tag`; the result holds 30 hits
   by default and at most 100. A query that breaks these is `ErrQuery`, which the bridge maps to `invalid`.
6. **Coverage.** The page says whether every entry was searched. An entry that cannot be opened is counted in `Skipped`,
   and the reason is `entries could not be read`. A collection over `content.MaxEntries` is `entry limit reached`. A miss is
   not reported as "no match" when coverage is incomplete.
7. **Network.** Opening an entry fetches its file if it is not on the device, as the editor does. So the first search of a
   blob-free clone reads every entry from the host. An offline entry is skipped and counted, not a failure of the whole
   search. This is the one place search touches the network, and it differs from the overview (ADR 0063), which never does.
8. **Not in this slice.** Searching sites by name (a "site" hit) waits for the site name, which Omasiv does not yet store in
   its site config. Pressroom's site hits are not reproduced.

## Consequences

- Search is a pure function of one snapshot. There is no index to keep in step, so it cannot return stale hits.
- A large site costs one read per entry per search. A cache is the next step if it is slow, as with the overview.

## Verification

- `go test ./search`: entries rank by title match, then body; tags are found once per field; a kinds filter keeps only the
  named kind; a draft's text is found and marked as a draft; a limit caps the hits; an empty query returns an empty, complete
  page; an over-long query and an unknown kind are refused; a cancelled search stops.
- `go test ./bridge -run Search`: the bridge returns a non-null list; an unknown kind and bad kinds JSON are `invalid`.
