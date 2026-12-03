# First run is a stored flag, not "no sites"

## Intent

Removing the last site must never strand the user. Today the app treats "no sites" as first run,
so removing the last site, or relaunching with no sites, drops the user into the add-site flow.
That flow has no Cancel, no sidebar and no way to reach Settings > Accounts, so an account with no
sites can't be removed.

## Goals

- Removing the last site lands on Home.
- A relaunch with no sites lands on Home, unless the device has never had a site.
- Home with no sites can reach Accounts, so the user can remove an account.

## Non-goals

- Changing the rule that an account in use can't be removed (ADR 0009, ADR 0053).
- Removing an account together with its sites.

## Approach (chosen)

Keep the in-use rule. Make first run a stored flag, and stop deriving it from the site list.

## Design

- **Flag:** `omasiv.onboarded` in localStorage, the same per-device pattern as `omasiv.sidebar`.
  It is set once the device has at least one site.
- **Startup:** first run means no flag, no sites and no accounts. Only then does the app open the
  add-site flow. Otherwise it opens Home.
- **Removing the last site:** always lands on Home, never on add-site.
- **Home with no sites:** reaches Accounts through the sidebar's Accounts group.

## My calls (not yet confirmed)

- The accounts check in the first-run condition covers a device that already has an account from
  before this change, which would otherwise be sent to add-site.
- The flag is set from the site list rather than from the add-site flow's completion, so a site
  added by any path sets it.

## Left to the builder

- Verify the sidebar's Accounts group renders when there are zero sites.
- Where the flag is read and written: the Shell's startup effect and the site-removal handler.
  Setting it belongs in one place.
