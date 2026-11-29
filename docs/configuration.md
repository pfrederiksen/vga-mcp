# Configuration

## Paths

| Path | Default | Mode |
| --- | --- | --- |
| Data dir | `~/.local/share/vga-mcp` | `700` |
| Cookie jar | `$data/cookies.json` | `600` |
| Secrets file | `~/.config/vga-mcp/secrets` | dir `700`, file `600` |
| Snapshots | `$data/snapshot*.json` | `600` |

Override with `--data-dir`, `--secrets`, `--cookie-jar`, or `VGA_MCP_*` env vars. Flags win over env vars.

## Reference

| Flag | Env var | Default | Purpose |
| --- | --- | --- | --- |
| `--http` | — | (stdio) | Serve Streamable HTTP on this address, for example `127.0.0.1:8080` |
| `--http-path` | — | `/mcp` | HTTP endpoint path |
| `--http-token` | `VGA_MCP_HTTP_TOKEN` | — | Bearer token. Required for non-loopback binds |
| `--data-dir` | `VGA_MCP_DATA_DIR` | `~/.local/share/vga-mcp` | Snapshots and cookie jar |
| `--secrets` | `VGA_MCP_SECRETS` | `~/.config/vga-mcp/secrets` | Secrets file |
| `--cookie-jar` | `VGA_MCP_COOKIE_JAR` | `$data/cookies.json` | Member session cookies |
| `--enable-lookup-member` | `VGA_MCP_ENABLE_LOOKUP_MEMBER` | `false` | Register `lookup_member` |
| — | `VGA_EMAIL`, `VGA_PASSWORD` | — | Member credentials. Setting both enables member mode |
| — | `VGA_SECRETS_KEY` | — | AES-256-GCM key for an encrypted secrets file |
| — | `GOLF_COURSE_API_KEY` | — | Enables `get_course_info` |
| — | `GOMEMLIMIT` | (Go default) | Go runtime soft memory limit. Recommended on small containers |
| `--version` | — | — | Print version and exit |

## Credentials

1. Environment: `VGA_EMAIL`, `VGA_PASSWORD`
2. Else secrets file (`KEY=value` lines, `#` comments)
3. Optional `VGA_SECRETS_KEY` encrypts/decrypts the secrets file with AES-256-GCM

Credentials are sent **only** to `https://vgagolf.org/app/login` over HTTPS. After a failed login, no new login is attempted for 5 minutes. See [member-mode.md](member-mode.md#how-a-request-works).

## HTTP transport

```bash
vga-mcp --http 127.0.0.1:8080
```

- Endpoint path: `/mcp` (override with `--http-path`)
- Non-loopback bind requires `--http-token` / `VGA_MCP_HTTP_TOKEN`
- Member mode on a non-loopback bind without a bearer token refuses to start

## Caching / politeness

All caches are in memory and cleared on restart.

- Public event pages: about 15–30 minutes. Leaders, chapters and static results: about 24 hours.
- Member pages: dashboard 20 min, Find Events 10 min, View Results 6 h, leaderboards 20 min, past tournaments 1 h, resolved event links 7 days. See [member-mode.md](member-mode.md#caching-and-politeness).
- Single-flight per URL
- At least 1.5 s between upstream requests to vgagolf.org, and 400 ms between Golf Genius link lookups
- Retry-After + exponential backoff on 429/5xx
- User-Agent: `vga-mcp/<version> (+https://github.com/pfrederiksen/vga-mcp)`

## Memory

Most tools use little memory. The largest peak comes from the national rankings page needs about 55 MB of transient allocation while it is parsed. Under a container memory limit, set `GOMEMLIMIT` to about 75% of the limit (for example `96MiB` for `128m`). Response bodies are capped at 10 MiB.
