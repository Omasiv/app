# 0232: A collection's tags are renamed and merged from one sheet, each post in its own draft

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose a sheet on the collection, a tap to rename that becomes a merge, and a draft for each post)
- Supersedes: nothing; adds to 0183 and 0216
- Related: 0044, 0183, 0212, 0216

## Context

The app could add a tag to the selected posts, but not show a collection's tags or change one everywhere. Pressroom has a
"Taxonomies" page that puts a rename in one shared draft, and refuses when any of the posts has a draft of its own.

## Decision

1. **"Tags…" is on the collection**: a button in the table's bar on the Mac and the iPad, and in the list's menu on the
   phone and the Duo. It is named after the field, and shows only when the collection has one: a list of text, or a text
   field named as a tag, category, topic, series, keyword, genre or label. With several, the sheet has a picker.
2. **One sheet, the same on every device**, lists each tag with its number of posts. A tap renames it. "Select" picks
   several to merge, starting from the name most posts have. Before it runs, the sheet says how many posts change.
3. **A name that exists makes it a merge**, and the sheet says so. "Go" and "go" are two tags.
4. **Each post changes in its own draft**, as in ADR 0183. A draft the post has keeps its other edits. Nothing is undone
   when a later post fails.
5. **Counts are with drafts applied**, so a change shows at once. A post that a draft deletes is not counted.
6. **A post with both tags keeps one**, where the new name was, else in the first old one's place. The other tags stay as
   they are written.
7. **A post that cannot be changed safely is left as it is and listed with the reason**: JSON front matter, MDX, or a list
   over several lines with a comment in it, which a rewrite could lose. A "#" in a tag such as "C#" is not a comment.
8. **A draft is read again only when it has moved.** Each post is still changed from the newest state, so a save made
   meanwhile is not lost. One ref is looked up by its name, not by listing them all.

## Consequences

- Renaming a tag on 300 posts takes 4 seconds in a test; before point 8 it took more than 100.
- The lookup of one ref makes every page of a site with many drafts faster to open.
- The published site has the old tag until the drafts are published, together from Changes to Publish.
- Only a collection's last 5,000 posts are counted and changed; the sheet says so.
- A tag's own page or description on the site is not renamed, and old tag addresses get no redirect.
- Tags of the Library's notes are not part of this.

## Alternatives considered

- **A page in the site's sidebar**, as Pressroom has: more room, but no place for it in the phone's tab bar.
- **One draft for all the posts**: all or nothing, but one open draft stops it, and drafts are one per post (ADR 0044).

## Verification

`TestTermsAreListedAndMerged` and `TestABadTermChangeIsRefused` in `core/bridge`, `TestATermChangeKeepsTheOtherItems` in
`core/content`, `TestDraftsAfterSeesWhatChanged` in `core/site`, `TestRefFindsOnlyThatRef` in `core/repo`, `TermsSheetTests`.
Not yet checked on a device.
