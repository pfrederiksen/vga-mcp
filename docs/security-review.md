# Security review (Phase 1 hardening)

**Scope:** vga-mcp MCP server — public WordPress scrapers, optional member portal (read-only), Streamable HTTP transport, CI/release packaging.  
**Date:** 2026-11-29  
**Out of scope:** Golf Genius beyond the event-link redirect lookup (S17), registration/payment/profile mutation, shared multi-tenant hosting.

## Threat model

| Actor | Goal | Notes |
| --- | --- | --- |
| Local MCP client | Call tools with user-supplied args | Primary trust boundary for input validation / SSRF |
| Network attacker (non-loopback HTTP) | Call MCP without auth; steal member session | Mitigated by loopback default + bearer token |
| Compromised log sink | Harvest credentials from logs/errors | Credentials redacted; SafeError wrappers |
| Malicious upstream HTML | Crash/DoS parsers; XSS into tool output | goquery-only; text sanitized; row/body caps |
| Accidental secret commit | Leak VGA password / API key / cookies | gitleaks in CI; .gitignore; secrets perms |

Assumptions: single-user process; credentials are the operator’s own; CI never receives member credentials.

## Findings and fixes

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| S1 | High | Credential structs printable via `%v` / slog | `String` / `GoString` / `LogValue` redaction on `Credentials` |
| S2 | High | Login/http errors could surface URLs/forms with secrets | `SafeError` / `RedactError`; tool handlers use `toolErr` |
| S3 | High | Login redirect could follow off-host with cookies/body | `CheckRedirect` strips Cookie/Authorization/body; refuses off-host credential POST |
| S4 | High | Credentials not path-restricted to `/app/login` | `ValidateCredentialDestination` requires https + `vgagolf.org` + `/app/login` |
| S5 | High | Member `Get` accepted absolute foreign URLs (SSRF) | Resolve relative paths under fixed base only; ban mutation paths |
| S6 | Medium | Non-loopback HTTP used string equality for bearer | Constant-time `subtle.ConstantTimeCompare` |
| S7 | Medium | `http.Server` lacked timeouts / MaxHeaderBytes | ReadHeader/Read/Write/Idle timeouts + MaxHeaderBytes |
| S8 | Medium | Member mode on non-loopback without token | Refused at `New` and `ServeHTTP` |
| S9 | Medium | HTTP client lacked TLS/header timeouts and body caps | Explicit transport timeouts; 10 MiB `LimitReader`; redirect cap |
| S10 | Medium | Tool args weakly validated | `internal/validate` for state/date/year/page/query/ids/kinds |
| S11 | Medium | Secrets file readable by group/world | Refuse load if mode has group/world bits |
| S12 | Medium | Cookie jar/dir perms not re-checked after write | Write 0600 / dir 0700; `chmod` + verify |
| S13 | Low | Nationals first-place icon left empty position | Derive from alt/title/class or row order |
| S14 | Low | CI used floating action tags / gitleaks-action | Pin SHAs; download+checksum gitleaks; govulncheck job |
| S15 | Low | Course API key could appear in fmt of client | Redacted `String`/`GoString` on course client |
| S16 | Info | Parsers unbounded on hostile HTML | Row caps; malformed + fuzz tests |
| S17 | Medium | Portal Register links carry a Golf Genius SSO token | Token links stay in an unexported field (never serialized); resolver does one cookie-less `GET` to `https://www.golfgenius.com/sso_gg` only, never follows redirects, accepts only same-host `/websites/<id>` or `/pages/<id>` targets, and returns generic errors that never include the URL |
| S18 | Low | Multi-MB member pages could pressure a 128 MB container | Cache parsed rows, not HTML; streaming tokenizer for listings; `GOMEMLIMIT` guidance |

## Residual risks

- **Trusted local operator:** stdio MCP clients can invoke any registered tool; member mode still exposes that user’s portal data to the assistant.
- **Upstream integrity:** vgagolf.org / golfcourseapi.com content is trusted for parsing; TLS authenticity depends on the system CA store.
- **Bearer token quality:** operators must choose a high-entropy `VGA_MCP_HTTP_TOKEN` for non-loopback binds.
- **Secrets file encryption:** `VGA_SECRETS_KEY` uses PBKDF2 with a fixed salt (per-install passphrase strength matters).
- **Shared hosts:** running with other users’ credentials on a public bind remains unsupported and unsafe.

## Verification

- Fixture and unit tests cover redaction, redirects, validation, read-only method scan, jar/secrets perms, bearer auth, body limits, nationals position, malformed HTML, and fuzz targets.
- Local gate: `gofmt`, `go vet`, `go test -race`, `golangci-lint`, `go build`, `govulncheck`.
