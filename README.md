![vga-mcp: veteran golf events, leaders and results for AI assistants](docs/images/header.png)

# vga-mcp

[![CI](https://github.com/pfrederiksen/vga-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/pfrederiksen/vga-mcp/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)](https://go.dev/)

Unofficial, self-hostable **MCP** server for reading public VGA Golf schedules and (optionally) your own member dashboard.

> **Disclaimer:** vga-mcp is **not affiliated with, endorsed by, or related to** the Veteran Golfers Association. It is an independent, read-only community project. Do **not** run a shared public instance that holds other people's logins.

## Features

- **Public tools** (no login needed) for state and national events sorted by date, leaders, chapters and nationals results
- **Optional member mode** (your own login only):
  - your dashboard: profile, stats, rankings, handicap chart, recent scores, tournament history
  - every upcoming event, with a **direct link to each event's public page**
  - past results and scorecards
  - official leaderboards
- **Strictly read-only:** the only `POST` is the login form. It never registers, pays, withdraws or edits
- **Polite and bounded:** in-memory caching, single-flight, request spacing, `Retry-After`/backoff, 10 MiB body cap, row caps
- **Transports:** **stdio** (default) and **Streamable HTTP** (`--http`, `/mcp`, loopback by default, bearer token off-loopback)

## Public tools

| Tool | Description |
| --- | --- |
| `list_state_events` | State events (`XX` or `all`), **sorted by date**, filter by `date_from`/`date_to`, `city` and `course` |
| `list_national_events` | National championships, filter by `series` |
| `search_events` | Search cached public events |
| `get_event` | One event by `id` or `stable_key` |
| `list_new_events` | New events compared with a local snapshot |
| `list_leaders` | Public leaders listing |
| `list_chapters` | Published chapters |
| `list_nationals_results` | Public nationals result summaries |
| `get_course_info` | Course tees and ratings; registered only if `GOLF_COURSE_API_KEY` is set |

## Member mode

Set `VGA_EMAIL` and `VGA_PASSWORD` in the server's environment, or use a secrets file, and the member tools appear. The server logs in to `https://vgagolf.org/app/login` when needed and keeps the session in a mode-`600` cookie jar. It then reads the portal pages with `GET` only. After a failed login it waits 5 minutes before trying again, to protect your account.

| Tool | What you get |
| --- | --- |
| `auth_status` | Whether member mode is on and the session is valid (no secrets) |
| `my_profile_summary` | Name, tour, region, handicap, flight, base (member id omitted) |
| `my_stats` | Best round, average score, season and total events |
| `my_rankings` | AFC, state, region and national rank and points, optional `year` |
| `my_handicap_history` | Handicap index chart points |
| `my_recent_scores` | Last five rounds with course, rating, slope and differential |
| `my_tournament_history` | Your tournament history table, filterable and paged |
| `my_upcoming_events` | Events you are registered for |
| `find_events` | **Every upcoming event** by state and date range, earliest first, each with `event_url`, its public Golf Genius event page |
| `find_results` | Past events by state and date range, newest first, with `result_id` and the portal results link |
| `tournament_results` | Scorecards for a past event (addresses omitted) |
| `leaderboards` | National `rankings`, `afc` or `liberty`, optional `year`, filters for state, region, branch and flight |
| `lookup_member` | Short name search; off unless `--enable-lookup-member` is set |

Example: *"What VGA events are in Utah in March, with links?"* calls `find_events` with:

```json
{ "state": "UT", "date_from": "2027-03-01", "date_to": "2027-03-31" }
```

It returns each event's date, title, city and `event_url`, which links straight to the event page with details, tee sheets and registration. vga-mcp itself never registers you.

See **[docs/member-mode.md](docs/member-mode.md)** for setup, every tool with example output, how event links work and their limits, and troubleshooting.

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

For member mode in Docker, pass credentials with `--env-file` (mode `600`, never committed). On a 128 MB container, also set `GOMEMLIMIT=96MiB`. See [docs/member-mode.md](docs/member-mode.md#docker--small-hosts).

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
| `VGA_EMAIL` / `VGA_PASSWORD` | Member credentials (enable member mode) |
| `VGA_SECRETS_KEY` | Optional AES-256-GCM key for the secrets file |
| `VGA_MCP_DATA_DIR` / `--data-dir` | Snapshot and cookie dir (default `~/.local/share/vga-mcp`) |
| `VGA_MCP_SECRETS` / `--secrets` | Secrets file path |
| `VGA_MCP_COOKIE_JAR` / `--cookie-jar` | Cookie jar path |
| `VGA_MCP_HTTP_TOKEN` / `--http-token` | Bearer token, required for non-loopback HTTP |
| `VGA_MCP_ENABLE_LOOKUP_MEMBER` / `--enable-lookup-member` | Enable `lookup_member` |
| `GOLF_COURSE_API_KEY` | Enables `get_course_info` |
| `GOMEMLIMIT` | Go soft memory limit; recommended on small containers |
| `--http` / `--http-path` | Streamable HTTP listen address and path (default `/mcp`) |
| `--version` | Print version |

## Documentation

| Doc | Contents |
| --- | --- |
| [docs/member-mode.md](docs/member-mode.md) | Member setup, every member tool with examples, event links, caching, limits, troubleshooting |
| [docs/tools.md](docs/tools.md) | Tool reference: inputs, output fields, sorting and filtering |
| [docs/configuration.md](docs/configuration.md) | Flags, env vars, paths, caching, memory |
| [docs/architecture.md](docs/architecture.md) | Packages, session flow, parsers, event-link resolver |
| [docs/security-review.md](docs/security-review.md) | Threat model, findings and fixes |
| [docs/development.md](docs/development.md) | Building, testing, fixtures |
| [CHANGELOG.md](CHANGELOG.md) | Release notes |

## License

MIT — see [LICENSE](LICENSE).
