# Reader cleanup MCP tools: design

Status: approved 2026-11-29. Covers M7 §3 ("MCP tools and LLM skills") for its first slice only: Reader housekeeping.

## Intent

The user follows many feeds and has no good way to tell which are dead, moved, duplicated or abandoned. They want to ask their own assistant (Claude Desktop, Claude Code, any MCP client) to look through the Reader's subscriptions and come back with a cleanup plan. The assistant never changes anything: the user reviews the plan in the app and applies it there.

## Goals

- A small MCP server, `omasiv-mcp`, that a user's own assistant can launch over stdio.
- Four checks, reported as evidence the assistant can reason about: **failing**, **moved**, **duplicate**, **stale**.
- A plan the assistant writes through a tool and the app picks up: each entry names a feed, a proposed action, and the evidence for it.
- A review screen in the app: per-entry checkboxes, evidence visible, apply the checked entries using the Reader's existing removal.

## Non-goals

- The assistant applying anything. No tool changes subscriptions, read state, git, accounts or settings.
- Fetching feeds from the MCP process. It reads what the app already recorded.
- Semantic or LLM-based judgement inside core (the maps design rules this out too). Judgement stays with the user's assistant; core only supplies facts.
- An in-app chat or AI panel (a possible later client of the same tools).
- Tag cleanup, broken-reference checks, configuration compatibility checks and site preparation. They remain candidates in `docs/m7.md` §3.
- New retention semantics. Removal means what Reader removal means today.

## Anti-goals

- A feed marked for removal on age alone. Stale feeds are shown as evidence and are never pre-checked.
- A second process writing to the Library git repository, using credentials, or running repository recovery while the app is open.

## Constraints

- `core/` stays cgo-free and OS-free; the one OS-aware piece (finding the data directory) lives in the binary.
- Subscriptions live in an OPML file in the Library repository (`SubscriptionsPath`), read worktree-less from the object DB. Fetch state and items live in the device store (`core/reader`, JSON files written by temp file and rename, so reads see whole files).
- `api.New` needs a secrets store and runs repository recovery when a repo is opened, so the MCP process must not go through `api.Service`.
- A new dependency needs pinning and an AGPL-compatible licence; ask before adding anything large (see "For you to decide").

## Approaches considered

1. **Plan file in the app's local data folder (chosen).** The MCP binary reads subscriptions and feed state read-only and writes one JSON plan into an inbox folder. The app lists ready plans and applies checked entries. The binary never touches git or credentials, so it cannot collide with the running app.
2. Plan file committed to the Library repository. Portable and syncing, but a second process would write to a repo the app also writes to, needing credentials and git locking. Rejected.
3. Plan returned as text only, pasted into the app. Least work, but clumsy and nothing checks it against current state. Rejected.

## Design

### Facts the app must start recording

Today `SourceState` keeps only the last fetch's error and status. Two checks need more, so the normal refresh path records:

- `FailingSince` and a consecutive failure count, set on the first failure after a success and cleared on success.
- `MovedTo`: the address a fetch reached after a permanent redirect (301 or 308), so "moved" is an observed fact, not a guess. A 410 Gone is recorded as an ordinary failure with its status.

These are small additions to `core/reader` (`SourceState`, `refreshOne`, the fetcher's redirect handling). They help the app's own source health display too. There is no migration: absent fields read as unknown.

### Checks (`core/housekeeping`, pure Go)

Input: sources, their states, and per-source newest post date. Output: findings, each with the source ID, a kind, and machine-readable evidence.

| Check | Rule | Evidence |
|---|---|---|
| failing | `LastError` set and `FailingSince` at least 14 days ago (default, a parameter) | since when, attempts, last status and error text |
| moved | `MovedTo` set | old and new address |
| duplicate | two or more sources whose addresses are equal after normalising scheme, `www.`, trailing slash and tracking query parameters, or that share a `SiteURL` and title | the group, with each member's unread count and newest post |
| stale | newest post older than 12 months (default, a parameter), source not failing | newest post date |

Paused sources are reported with a `paused` flag, not skipped. Every report carries a data freshness note (oldest `LastFetch` among the sources), so the assistant and user can see when the app last refreshed.

### MCP tools (all read-only except plan creation)

- `reader_health_report`: returns the findings above for all sources, with optional parameters for the two thresholds.
- `list_reader_feeds`: the subscriptions with folder, last fetch, error and newest post, so the assistant can answer questions beyond the four checks.
- `create_cleanup_plan`: takes entries `{sourceID, action, reason}`. Actions are `remove` and `replace_address` (for a moved feed; carries the new address). The tool validates each source ID against the current subscriptions, attaches the matching evidence, marks entries backed only by a stale finding as `review` (unchecked by default), and writes `<dataDir>/cleanup-plans/<id>.json`. It returns the plan's ID and a summary. It does nothing else.

Transport is stdio. Permissions are read-only by construction: the binary opens the clone and the reader store for reading and has one write target, the inbox folder.

### App side

- Manage feeds shows a "Cleanup plan ready" notice when the inbox holds a plan.
- A review dialog built from `ui/components` lists entries grouped by kind, each with its evidence and a checkbox. Failing, moved and duplicate entries start checked; stale entries start unchecked. For a duplicate group the assistant's suggested keeper is shown and can be changed.
- Apply runs the checked entries through the existing unsubscribe, one commit per apply as editing subscriptions does today. Each entry is re-validated at apply time: if the source is gone or its state changed (for example it recovered), it is skipped with a note.
- A plan is consumed on apply or discard.
- The app reaches the inbox through new `core/api` methods (list plans, read one, apply checked entries, discard), so the usual API rules apply: regenerate bindings and update `ui/bridge` and the Wails bridge in the same change. The app runs the same plan validation as the MCP tool, so a hand-edited or stale file cannot remove anything the current subscriptions don't support.

### Parts of the how: my calls (not yet agreed)

- `replace_address` means subscribe to the new address with the old title, folder and options, then remove the old source. Source IDs are hashes of the address, so read marks do not carry over; the dialog says so beside each such entry.
- Packaging: the binary lives in a new `tools/omasiv-mcp/` module path, built with the Go MCP SDK; the app does not bundle or launch it. Users register it in their assistant's MCP settings. A short setup note goes in `docs/`.
- Data directory: a `--data-dir` flag, defaulting to the app's per-OS data directory.
- Plan format is JSON with a version field, validated on read by the app.

### Left to the builder

Redirect capture details in the fetcher; exact URL normalisation rules; the plan file schema's field names; the review dialog layout within the existing component rules; error wording; tests (core table tests for each check, the MCP tools against an in-process fixture, app flows against the fake bridge).

## Decisions (2026-11-29)

1. Use the official Go MCP SDK (`github.com/modelcontextprotocol/go-sdk`), pinned. Check its licence is AGPL-compatible when adding it.
2. `replace_address` for moved feeds is accepted, including the loss of read marks for that feed.
3. New names use the working name **omasiv** (Finnish *oma* + *sivu*, "my page"), so the binary is `omasiv-mcp`. Existing `pressroom` identifiers, including the Go module path, stay as they are until the app-wide rename; the new code must keep the product name in one place (a constant, the binary name) so that rename is a find-and-replace.
