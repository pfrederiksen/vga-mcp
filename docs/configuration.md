# Configuration

## Paths

| Path | Default | Mode |
| --- | --- | --- |
| Data dir | `~/.local/share/vga-mcp` | `750` |
| Cookie jar | `$data/cookies.json` | `600` |
| Secrets file | `~/.config/vga-mcp/secrets` | dir `700`, file `600` |
| Snapshots | `$data/snapshot*.json` | `600` |

Override with `--data-dir`, `--secrets`, `--cookie-jar`, or `VGA_MCP_*` env vars.

## Credentials

1. Environment: `VGA_EMAIL`, `VGA_PASSWORD`
2. Else secrets file (`KEY=value` lines, `#` comments)
3. Optional `VGA_SECRETS_KEY` encrypts/decrypts the secrets file with AES-256-GCM

Credentials are sent **only** to `https://vgagolf.org` over HTTPS.

## HTTP transport

```bash
vga-mcp --http 127.0.0.1:8080
```

- Endpoint path: `/mcp` (override with `--http-path`)
- Non-loopback bind requires `--http-token` / `VGA_MCP_HTTP_TOKEN`
- Member mode on a non-loopback bind without a bearer token refuses to start

## Caching / politeness

- Event/dashboard TTL ~15–30 minutes
- Leaders/chapters/static results ~24 hours
- Single-flight per URL
- Minimum ~1.5s between upstream requests
- Retry-After + exponential backoff on 429/5xx
- User-Agent: `vga-mcp/<version> (+https://github.com/pfrederiksen/vga-mcp)`
