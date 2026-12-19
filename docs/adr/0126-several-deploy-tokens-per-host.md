# 0126: Several deploy tokens per host, checked before they are saved, and a site picks its project from a list

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal (chose several tokens per host)
- Supersedes: none. Amends ADR 0103 (shell side: one token per host under `deploy:<host>`, and a typed project).
- Related: ADR 0011, 0014, 0043, 0110, 0113, 0125. Design: `docs/superpowers/specs/2026-12-19-app-settings-pages-design.md`

## Context

Each deploy host has one token, typed into a site's settings and saved without a check. Work and personal accounts cannot be
used together. The project is typed too. For Cloudflare the form asks for a project name, but the core needs
`pages/<account>/<project>` or `worker/<account>/<tag>`, so a Cloudflare site never shows a status.

The core can already check a token and list its projects. No bridge function does.

## Decision

1. **A deploy token is a synced record** with an id, host, name, the host accounts it reads and an optional typed account ID.
   The secret is in the keychain under `deploy:<token id>`. No record holds a secret.
2. **A token is checked with its host before it is saved.** One that reads the same accounts as a saved token replaces it.
3. **A site may name its token.** The rules are those of git accounts (ADR 0125, decisions 4 and 5), with the deploy host in
   place of the git host. A token is never sent to another host.
4. **A site's project is picked from the host's list**, and its name is saved for display. The core's project ID is stored as it
   is.
5. **A new token has a random id. A token saved before this change has an id derived from its host**, so each device makes the
   same record for it. Its secret is copied, and the old item stays until the token is removed.
6. **A token can be removed while sites use it**, after a confirmation that names them.
7. **The synced list stays at `v2`.** A merge keeps a site's token when only one side names one for the same deploy host, so a
   list saved by an older build does not lose it.
8. **The core gains two calls**, one that checks a token and returns its accounts and one that lists its projects. Both take an
   optional account ID, for Cloudflare tokens that cannot list accounts.

## Consequences

- Cloudflare Pages and Workers show a deploy status.
- The same token added on two devices that do not sync gives two records when they later do. Removing one is safe.
- Until every device is updated, one on an older build shows no status for a token added here.
- A Cloudflare site saved with a plain name asks for its project again, unless exactly one project has that name.
- Vercel team projects are still not listed. The core reads the personal scope only.
- Revisit if people have more projects than a host returns in its first answer.

## Alternatives considered

- **One token per host:** less work, but no work and personal accounts together, and a second move of every token later.
- **An id derived from the accounts a token reads:** saved tokens do not have them, and a new permission would change the id.
- **A `v3` list, as ADR 0125 did with `v2`:** that was needed because an older build merged accounts by host and dropped the
  second. Here the updated devices put back what an older build drops.
- **Refuse to remove a token in use, as Pressroom does:** signing out of a git account already asks instead.
- **Keep the typed project beside the list:** the IDs are not something a person knows, and typing them is the bug.

## Verification

Checked on 2026-12-19:

- `pnpm core:test` passes in 44 packages, and the other core checks and the lint are clean.
- The Swift tests pass: OmasivSync 63, OmasivKit 44, OmasivUI 201. They cover moving a saved token, a failed copy, a removal
  made on another device, adding, replacing and removing, and the merge with a list from an older build.
- The Mac and iOS Simulator apps build.
- One independent review. Its three important findings and two smaller ones were fixed, each with a test: a change made during
  a sync was lost, reading a token's accounts could undo a removal, a replacement for a moved token was not compared with the
  old account, a token removed during its replacement came back, and an old Cloudflare project stopped other settings from
  saving.

Not checked: real Netlify, Vercel and Cloudflare accounts, the real keychain, iCloud between devices, and how the pages look.
