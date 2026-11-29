# Development

## Requirements

- Go 1.27+
- `golangci-lint` for local linting

## Commands

```bash
make test
make lint
make build
go test -tags=integration ./internal/scraper/   # optional live public pages
```

## Layout

```
cmd/vga-mcp/          # main
internal/scraper/     # public WordPress parsers
internal/portal/      # member page parsers (read-only)
internal/auth/        # credentials, cookie jar, login
internal/cache/       # TTL + single-flight
internal/mcp/         # tool registration / handlers
internal/course/      # optional Golf Course API
testdata/fixtures/    # scrubbed / synthetic HTML
```

## Fixtures

Public fixtures may be trimmed from live public pages. Leaders fixtures must replace real names/emails with synthetic `example.com` values. Member fixtures are entirely synthetic.

## Release

GoReleaser config is present for linux/darwin/windows amd64/arm64. Do not publish releases from CI until maintainers are ready.
