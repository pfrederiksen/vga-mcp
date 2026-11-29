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
internal/portal/      # member page parsers, listing tokenizer, event-link resolver (read-only)
internal/auth/        # credentials, cookie jar, login, cooldown, path allowlist
internal/validate/    # tool argument validation
internal/httputil/    # polite HTTP client
internal/cache/       # TTL + single-flight
internal/mcp/         # tool registration / handlers
internal/course/      # optional Golf Course API
testdata/fixtures/    # scrubbed / synthetic HTML
```

## Fixtures

Public fixtures may be trimmed from live public pages. Leaders fixtures must replace real names/emails with synthetic `example.com` values. Member fixtures (`testdata/fixtures/member_*.html`, `memberlist_ajax.json`) are **entirely synthetic**. They copy the portal's structure (class names, table shapes, chart scripts) but no real names, scores, ids, emails, addresses or tokens. Never commit saved portal pages. If markup changes, rebuild the synthetic fixture by hand to match the new structure.

## Documentation

When a tool, field or default changes, update these in the same change:

- `README.md` tool tables
- `docs/tools.md`
- `docs/member-mode.md` (examples use synthetic data only)
- `docs/configuration.md`
- `CHANGELOG.md` under *Unreleased*

## Release

GoReleaser config is present for linux/darwin/windows amd64/arm64. Do not publish releases from CI until maintainers are ready.
