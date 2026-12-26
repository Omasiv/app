# 0231: Health checks links to other sites when asked, and fixes links in a draft

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose checking only when asked, a "Fix…" button on the row, and a next step for the other problems)
- Supersedes: nothing; adds to 0124 and 0223
- Related: 0080, 0223, 0224, 0226, 0229

## Context

Health listed broken links inside the site, and a row could only open its post. The core could check links to other sites,
but no screen used it. Pressroom checks them, and fixes a link from its row.

## Decision

1. **Other sites are asked only when the person taps "Check Links"**, in Health's "Links to other sites". The app asks 16
   addresses at a time, shows how many are done, and can stop between parts. The check goes on when the page closes.
2. **The results and the ignored links stay on this device**, in `shell/link-checks/<site>.json`, and go with the site. A
   link asked in the past week is not asked again, and a result is dropped after 30 days. They do not sync: another device
   checks for itself.
3. **Links that are gone, have moved or do not answer are listed.** A site that will not say (a sign-in, too many requests)
   is only counted. Without a connection nothing is asked, so no link looks dead because of this device.
4. **"Fix…" on a row opens one sheet, the same on every device.** The rest of the row still opens the post. The first
   choice follows the problem: the closest post or heading, or the address the page moved to. Then another post, the
   Internet Archive's copy for a link that is gone, or any address.
5. **The Internet Archive is asked only when its copy is chosen**, as that sends it the page's address.
6. **The core makes the fix**, in the post's draft, and changes only the address. When the draft moved the link, it takes
   the only link of that address; with none or several it refuses. The row then says "Fixed in a draft" until that is
   published, since Health reads the published site.
7. **The core works out the closest match**, by the words the names share, allowing one wrong letter in a word. With
   nothing close, none is offered.
8. **Other problems get their next step.** An old draft has "Discard…", which asks first. A large image opens as in Media,
   where it can be converted. A missing description or a broken rule opens the post in its fields. A missing image opens
   the post.

## Consequences

- The counts beside Health elsewhere leave out links to other sites, as those are known only on the device that checked.
- Links in fields are not checked: only links in a post's text are.
- A stop waits for the part being asked, some seconds at most for slow sites.
- An unreachable link's result had no address, and one written as `//host/…` was filed under another; both would have been
  lost. They are fixed.

## Alternatives considered

- **Checking in the background**: finds dead links sooner, but contacts many sites without being asked.
- **Tapping the row to fix**: one tap fewer, but the post could no longer be opened from Health.
- **Keeping the results in the repository**: shared by devices, but a commit for each check.

## Verification

`core/links` tests (local servers only), `TestSiteLinksAreListedCheckedAndFixed` in `core/bridge`, `SiteLinkCheckTests`,
`HealthReportTests`. Not yet checked on a device or against real sites.
