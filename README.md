# openclaw-tui

A btop-style terminal dashboard for [openclaw](https://github.com/openclaw/openclaw) — monitors your gateway, channels, sessions, tasks, and Claude extra-usage at a glance. Designed to run as a zellij pane.

```
╭─ Gateway ──────────────────────────────────────────────────╮
│ ● local:18789  ok  write_capable                           │
╰────────────────────────────────────────────────────────────╯
╭─ Channels ─────────────────────────────────────────────────╮
│ ✓ telegram  ✓ slack  ✗ discord                             │
╰────────────────────────────────────────────────────────────╯
╭─ Sessions (4) ─────────────────────────────────────────────╮
│ AGENT  KEY              MODEL            TOK    CTX%        │
│ main   line:direct:u92… claude-sonnet…   10k    1%          │
│ ...                                                         │
╰────────────────────────────────────────────────────────────╯
╭─ Tasks (7) ────────────────────────────────────────────────╮
│ ▶ running   acp   refactor-auth           2m                │
│ … +3 more                                                   │
╰────────────────────────────────────────────────────────────╯
╭─ Claude Usage ─────────────────────────────────────────────╮
│ Extra  $1.23 / $10.00  12%  ████░░░░░░░░░░░░               │
╰────────────────────────────────────────────────────────────╯
  q quit   r refresh   updated 14:32:01
```

## Panels

| Panel | Source command |
|---|---|
| Gateway | `openclaw health --json` |
| Channels | `openclaw channels status --json` |
| Sessions | `openclaw sessions --all-agents --json` |
| Tasks | `openclaw tasks list --json` |
| Claude Usage | `GET https://api.anthropic.com/api/oauth/usage` |

## Claude Usage panel — why and how

openclaw's Sessions panel tracks what your gateway agents are doing right now. The **Claude Usage** panel shows something different: the _extra usage_ balance on your Anthropic account — the pay-per-use credits consumed beyond your base Claude plan (Max or Pro).

### Why extra usage only

The Anthropic OAuth usage endpoint (`/api/oauth/usage`) exposes only the `extra_usage` object. This is the metered top-up that activates when you exceed your plan's included tokens. It has a monthly limit, a consumed-credits counter, and a utilization percentage — exactly what you want to watch when running many agents through openclaw and Claude Code simultaneously.

### How we access it — session token, no API key required

Rather than asking you to supply an API key, the TUI reuses the OAuth access token that `claude login` (Claude Code) already stores on your machine:

- **macOS**: read from the system Keychain (`security find-generic-password -s "Claude Code-credentials"`)
- **Linux**: read from `~/.claude/.credentials.json` (or `$CLAUDE_CONFIG_DIR/.credentials.json`)

That token is passed as a Bearer token to the usage endpoint with the `anthropic-beta: oauth-2025-04-20` header. The endpoint is the same one the Claude Code CLI uses internally to display usage warnings — this TUI just surfaces it in the dashboard so you can see it alongside your openclaw activity.

**No credentials are transmitted anywhere other than `api.anthropic.com`.** The token is read locally, used for a single HTTPS GET, and never stored by this program.

### If the panel shows an error

- `try 'claude login'` — the credentials file doesn't exist yet. Run `claude login` in any terminal.
- `token rejected` — the token may have expired. Run `claude login` to refresh it.
- `extra usage not enabled` — your Anthropic account doesn't have extra usage activated. Enable it at [claude.ai/settings](https://claude.ai/settings) if you want the meter.

## Build

Requires Go 1.22+.

```sh
go build -o openclaw-tui .
```

## Run

The binary needs `openclaw` on `$PATH`. It fetches once at startup; press `r` to refresh — no background polling, so it stays off the CPU while you're doing other work.

```sh
./openclaw-tui
```

Keys:

| Key | Action |
|---|---|
| `r` | Refresh all panels |
| `q` / `ctrl+c` / `esc` | Quit |

## Zellij

```sh
zellij action new-pane --direction right -- openclaw-tui
```

Or in a layout file:

```kdl
pane size=30 {
    command "openclaw-tui"
}
```

Suggested minimum size: 60 cols × 24 rows.

## Schema notes

Schemas confirmed against real CLI output:

- **`health --json`**: `ok`, `defaultAgentId`, `eventLoop`, `plugins`, `channelOrder`
- **`sessions --all-agents --json`**: `count`, `sessions[]` with `key`, `agentId`, `model`, `totalTokens`, `contextTokens`, `updatedAt`, `ageMs`

Schemas inferred (may need adjustment):

- **`channels status --json`**: assumed `channelOrder[]`, `channels{}`, `channelAccounts{}`. If glyphs look wrong, check `Types.go → channelsStatus` against `openclaw channels status --json | jq .`
- **`tasks list --json`**: assumed `tasks[]` with `id`, `name`, `runtime`, `status`, `startedAt`, `updatedAt`. Same — check `Types.go → tasksResponse`.

The JSON decoder ignores unknown fields, so adding new fields to the structs is always safe.

## Files

| File | Purpose |
|---|---|
| `Main.go` | Bubble Tea model, Update loop, key bindings |
| `Types.go` | JSON decode targets for each data source |
| `Exec.go` | `openclaw` subprocess calls with 3 s timeout |
| `Usage.go` | Claude OAuth usage API fetch |
| `Panels.go` | One render function per panel box |
| `Styles.go` | Lipgloss color palette, status glyphs |
| `Format.go` | Token/percent/age formatters, rune-safe truncate |
