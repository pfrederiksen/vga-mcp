![vga-mcp](docs/images/header.png)

# vga-mcp

[![CI](https://github.com/pfrederiksen/vga-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/pfrederiksen/vga-mcp/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)](https://go.dev/)

Unofficial, self-hostable **MCP** server for reading public VGA Golf schedules and (optionally) your own member dashboard.

> **Disclaimer:** vga-mcp is **not affiliated with, endorsed by, or related to** the Veteran Golfers Association. It is an independent, read-only community project. Do **not** run a shared public instance that holds other people's logins.

## Features

- Public tools for state/national events, leaders, chapters, and nationals results
- Optional member mode (your credentials only): profile, stats, rankings, charts, history, leaderboards, upcoming events with direct event-site links, and past results
- Read-only: no register / pay / withdraw / edit
- Polite HTTP client: cache TTLs, single-flight, spacing, Retry-After / backoff
- Transports: **stdio** (default) and **Streamable HTTP** (`--http`, `/mcp`, loopback by default)

## Public tools

| Tool | Description |
| --- | --- |
| `list_state_events` | State events (`XX` or `all`), sorted by date, with optional filters |
| `list_national_events` | National championships |
| `search_events` | Search cached public events |
| `get_event` | One event by id or stable key |
| `list_new_events` | Diff vs local snapshot |
| `list_leaders` | Public leaders listing |
| `list_chapters` | Published chapters |
| `list_nationals_results` | Public nationals result summaries |
| `get_course_info` | Optional; only if `GOLF_COURSE_API_KEY` is set |

## Member tools

Registered only when `VGA_EMAIL` / `VGA_PASSWORD` (or a secrets file) are configured.

| Tool | Description |
| --- | --- |
| `auth_status` | Member mode / session validity (no secrets) |
| `my_profile_summary` | Handicap, flight, region (no member id) |
| `my_stats` | Best round, averages, event counts |
| `my_rankings` | AFC / state / region / national |
| `my_handicap_history` | Chart series |
| `my_recent_scores` | Last five gross scores |
| `my_tournament_history` | Paged HTML table |
| `my_upcoming_events` | Events you are registered for (dashboard) |
| `find_events` | Upcoming events by state/date, sorted, with each event's public Golf Genius page (`event_url`) |
| `find_results` | Past events by state/date, newest first, with `result_id` and the portal results link |
| `tournament_results` | Past tournament scorecards (addresses omitted) |
| `leaderboards` | `rankings` \| `afc` \| `liberty`, optional `year` |
| `lookup_member` | Opt-in only (`--enable-lookup-member`) |

## Install

### go install

```bash
go install github.com/pfrederiksen/vga-mcp/cmd/vga-mcp@latest
```

### From source

```bash
git clone https://github.com/pfrederiksen/vga-mcp.git
cd vga-mcp
go build -o bin/vga-mcp ./cmd/vga-mcp
```

### Docker

```bash
docker build -t vga-mcp .
docker run --rm -p 127.0.0.1:8080:8080 vga-mcp --http 0.0.0.0:8080 --http-token "$VGA_MCP_HTTP_TOKEN"
```

## MCP client config

### Claude Desktop / Cursor — public only

```json
{
  "mcpServers": {
    "vga-mcp": {
      "command": "vga-mcp",
      "args": []
    }
  }
}
```

### Member mode (credentials from host env — never hardcode)

```json
{
  "mcpServers": {
    "vga-mcp": {
      "command": "vga-mcp",
      "args": [],
      "env": {
        "VGA_EMAIL": "${VGA_EMAIL}",
        "VGA_PASSWORD": "${VGA_PASSWORD}"
      }
    }
  }
}
```

Set `VGA_EMAIL` and `VGA_PASSWORD` in your shell/profile (or use `~/.config/vga-mcp/secrets`). The MCP config must not contain literal passwords.

## Configuration

| Name | Description |
| --- | --- |
| `VGA_EMAIL` / `VGA_PASSWORD` | Member credentials |
| `VGA_SECRETS_KEY` | Optional AES-256-GCM key for secrets file |
| `VGA_MCP_DATA_DIR` | Snapshot/cookie dir (default `~/.local/share/vga-mcp`) |
| `VGA_MCP_SECRETS` | Secrets file path |
| `VGA_MCP_COOKIE_JAR` | Cookie jar path |
| `VGA_MCP_HTTP_TOKEN` | Bearer token for non-loopback HTTP |
| `VGA_MCP_ENABLE_LOOKUP_MEMBER` | Enable `lookup_member` |
| `GOLF_COURSE_API_KEY` | Enables `get_course_info` |
| `--http` | Streamable HTTP listen address |
| `--version` | Print version |

See [docs/configuration.md](docs/configuration.md), [docs/member-mode.md](docs/member-mode.md), [docs/tools.md](docs/tools.md), [docs/architecture.md](docs/architecture.md), [docs/development.md](docs/development.md), and [docs/security-review.md](docs/security-review.md).

## License

MIT — see [LICENSE](LICENSE).
