# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

If you discover a security vulnerability, please report it via a **GitHub private security advisory** on this repository.

**Do not report security vulnerabilities through public GitHub issues.**

We will acknowledge your report and work on a fix. After a release, a security advisory may be published.

## Important warnings

- **vga-mcp is unofficial** and not affiliated with the Veteran Golfers Association.
- Member mode is **read-only** and uses **your own** VGA credentials.
- **Do not run a shared public instance** that holds other people's logins.
- Credentials are sent only to `https://vgagolf.org` over HTTPS.
- Never commit `.env` files, secrets, cookie jars, or live member HTML dumps.
- Logs must not contain passwords, cookies, CSRF tokens, full emails, or member ids.

## Best practices

- Keep the binary and Go toolchain updated.
- Prefer environment variables or a local secrets file (`~/.config/vga-mcp/secrets`, mode `600`) over hardcoding.
- Optionally encrypt the secrets file with `VGA_SECRETS_KEY` (AES-256-GCM).
- Bind Streamable HTTP to loopback by default; require a bearer token for non-loopback binds.

## Security review

See [docs/security-review.md](docs/security-review.md) for the Phase 1 hardening report (threat model, findings, residual risks).
