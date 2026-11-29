# 0070: Reader cleanup through an MCP server

- Status: accepted (2026-11-29)
- Builds on the Reader's removal behavior, the worktree-less read rule (ADR 0003) and local-first saves (ADR 0032). Covers the first slice of M7 section 3 ("MCP tools and LLM skills").

## Context

A person who follows many feeds cannot easily tell which are dead, moved, duplicated or abandoned. They want their own assistant (Claude Desktop, Claude Code, any MCP client) to look through the subscriptions and propose a cleanup, while the app stays the only place that changes anything.

## Decision

- The assistant only plans. `omasiv-mcp` is a stdio MCP server with three tools: `reader_health_report`, `list_reader_feeds` and `create_cleanup_plan`. None of them changes subscriptions, read state, git, accounts or settings. The person reviews the plan in Manage feeds and applies it there, through the Reader's existing removal.
- The plan is a versioned JSON file in a local inbox folder, `<dataDir>/cleanup-plans/<id>.json`. The binary has that one write target. The app lists, reads, applies and discards plans through `core/api` (`ListCleanupPlans`, `GetCleanupPlan`, `ApplyCleanupPlan`, `DiscardCleanupPlan`), so a plan is consumed on apply or discard.
- Rejected: committing the plan to the Library repository. It would make a second process write to a repo the app also writes to, needing credentials and git locking. Rejected: returning the plan as text for the person to paste. It is clumsy and nothing checks it against current state.
- A second process is read-only. It must not go through `api.Service` (which needs a secrets store and runs repository recovery) and must not use `gitsync.Open`, which runs recovery that writes. `core/gitsync/gitsync_readonly.go` adds `ReadFileAtMain`, which reads the subscriptions file from the publish branch without fetching, finishing a transition or writing refs or objects. It reads the held local tip when there is one, else the fetched tip. Feed state comes from the device store, whose files are written by temp file and rename, so reads see whole files.
- The app records fetch history so "failing" and "moved" are observed facts. `core/reader` `SourceState` gains `FailingSince` and `Failures` (set on the first failure after a success, cleared on success) and `MovedTo` (the address a 301 or 308 reached). A 410 is an ordinary failure with its status. Absent fields read as unknown; there is no migration.
- Checks live in `core/housekeeping` as pure Go that supplies facts and leaves judgement to the assistant. Defaults: failing means failing for at least 14 days; stale means no post for 365 days and not failing. Both are parameters of `reader_health_report`. Paused feeds are reported with a flag, not skipped. Every report carries the oldest `LastFetch`, so the assistant and person can see how fresh the data is.
- A feed is never removed on age alone. A stale finding is evidence only: an entry backed only by stale findings is marked `review` and starts unchecked. Whether an entry starts checked is computed from its findings, not taken from the assistant: failing, moved and duplicate entries start checked.
- Duplicates need a keeper. A remove entry for a duplicate must name `keep`, a source in the same duplicate group that the same plan does not remove, so a group is never emptied. Apply skips an entry whose keeper was removed earlier in the same apply.
- `replace_address` is for a moved feed and needs a moved finding and a `newAddress`. At apply time it is only valid while `newAddress` still equals the stored `MovedTo`. It subscribes to the new address with the old title, folder and options, then removes the old source. Source IDs are hashes of the address, so read marks do not carry over; the dialog says so beside each such entry.
- Plans are validated when created and again when read and applied. Each entry is revalidated against the current subscriptions and report; a gone source, a recovered feed or a missing keeper is skipped with a note, so a hand-edited or stale file cannot remove anything the current state does not support.
- The MCP server uses the official Go SDK, `github.com/modelcontextprotocol/go-sdk` pinned at v1.8.0 in `tools/omasiv-mcp/go.mod`.
- Naming: the new binary uses the working name `omasiv` (Finnish *oma* + *sivu*, "my page"), kept in one constant. The app-wide rename from `pressroom` to `omasiv` followed on 2026-11-29, so the Go module path and the app's data folder name now match it.
- The data directory is a `--data-dir` flag, defaulting to the desktop app's `os.UserConfigDir()/omasiv`.

## Consequences

- The app does not bundle or launch the binary. A person builds it and registers it in their assistant's MCP settings (see `docs/omasiv-mcp.md`).
- Reports are only as fresh as the app's last refresh. The MCP process never fetches.
- The binary and the app must agree on the plan file format (version 1) and the data directory layout; a layout change in either needs the other updated.
- Other housekeeping operations (tag cleanup, broken-reference checks, configuration compatibility, site preparation) remain candidates in `docs/m7.md` section 3.
