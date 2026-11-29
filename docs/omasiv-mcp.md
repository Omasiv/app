# omasiv-mcp: Reader cleanup tools for your assistant

`omasiv-mcp` is a small Model Context Protocol server (stdio) that lets your own assistant look through the Reader's subscriptions and write a cleanup plan. The assistant never changes anything: you review the plan in the app (Manage feeds) and apply it there. The decision is in [ADR 0070](adr/0070-reader-cleanup-mcp.md).

`omasiv` is the working name (Finnish *oma* + *sivu*, "my page"); the app's own identifiers keep the old codename until the app-wide rename.

## Build

From the repository root:

```sh
go build -o omasiv-mcp ./tools/omasiv-mcp
```

The app does not bundle or launch it. Flag: `--data-dir`, the app's data directory. It defaults to the desktop app's own, `os.UserConfigDir()/pressroom` (for example `~/Library/Application Support/pressroom` on macOS).

## Tools

All three read what the app already recorded. They never fetch feeds, and the process never writes git, uses credentials or calls the app. Its one write target is `<data-dir>/cleanup-plans/`.

- `reader_health_report`: findings for every subscription: failing, moved, duplicate and stale, each with evidence. Inputs (both optional): `failingDays` (default 14), `staleDays` (default 365). The report includes the oldest fetch time.
- `list_reader_feeds`: the subscriptions with id, title, url, kind, folder, paused, last fetch, last error, newest post and unread count. No inputs.
- `create_cleanup_plan`: writes a plan file for you to review in the app. Input `entries`, each with:
  - `sourceID` and `reason` (required) and `action`: `remove` or `replace_address`.
  - `newAddress`: for `replace_address`, which needs a moved finding. Read marks do not carry over to the new address.
  - `keep`: for removing a duplicate, the source ID to keep (in the same group, not removed by the same plan).

  Entries are checked against the current feeds; any invalid entry rejects the whole plan and nothing is written. Entries backed only by a stale finding are marked for review and start unchecked in the app. The result is the plan ID and a summary.

A feed is never removed on age alone: a quiet feed may be fine.

## Register it

Use the absolute path of the built binary. Omit `--data-dir` to use the default.

Claude Desktop, in `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "omasiv": {
      "command": "/path/to/omasiv-mcp",
      "args": ["--data-dir", "/path/to/app/data"]
    }
  }
}
```

Claude Code:

```sh
claude mcp add omasiv -- /path/to/omasiv-mcp --data-dir /path/to/app/data
```

## Example

> You: Find feeds that are dead or moved and make me a cleanup plan.
>
> Assistant: (calls `reader_health_report`) Three feeds have failed for over two weeks, one has moved to a new address, and two are duplicates of each other. I have written a plan: remove the three dead feeds, replace the moved one, and remove the duplicate with the fewer unread posts, keeping the other.
>
> You then open Manage feeds, review the "Cleanup plan ready" notice, untick anything you disagree with and apply.

The app must have refreshed recently: reports reflect its last fetches, and the report states the oldest fetch time so you can tell. Apply revalidates every entry, and skips any that no longer hold (for example a feed that recovered).
