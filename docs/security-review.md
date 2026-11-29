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

## Member-mode review: portal parsers, event finders and link resolver

**Date:** 2026-11-29. **Scope:** the member-mode code that parses the real portal pages, `find_events`, `find_results`, the Golf Genius event-link resolver, `auth_status` login-on-demand, and the leaderboard/results caches.

| ID | Severity | Area | Finding | Fix | Tests |
| --- | --- | --- | --- | --- | --- |
| M1 | Medium | Credentials | `auth_status` and the auto-refresh in `Get` could post credentials again on every call when the password is wrong, risking account lockout | Failed logins start a cooldown (`DefaultLoginCooldown`, 5 min) during which no credential `POST` is sent; callers get a generic `login recently failed` error | `TestFailedLoginCooldownAndNoSecretsInErrors` |
| M2 | Medium | SSO links / SSRF | The resolver's target host and scheme were exported fields, so a misconfiguration could point it at any host | Host and scheme are private and fixed to `https://www.golfgenius.com`; the only override is `UseLoopbackForTest`, which accepts loopback hosts only. Requests must be exactly `/sso_gg` with no userinfo | `TestResolverDefaultsAndTestOverrideAreLocked` |
| M3 | Medium | Open redirect | A redirect that changed scheme was accepted as long as the host matched | The `Location` target must keep the same scheme and host and match `/websites/<id>` or `/pages/<id>`; the returned URL is rebuilt from that path only (no query, fragment or userinfo) | `TestResolveRejectsSchemeDowngradeRedirect`, `TestResolveRejectsUnexpectedTargets` |
| M4 | Low | Tool output | Upcoming-event links were passed through if they merely started with the portal prefix, including query strings | `portalLink` returns only `https://vgagolf.org/app/...` paths with query and fragment stripped; everything else (including SSO links) is dropped | `TestPortalLinkAllowlist` |
| M5 | Low | Parser limits | The streaming listing parser bounded rows but not the size of a single captured field | Each captured field is capped at 512 bytes; rows capped at 20,000; bodies are already capped at 10 MiB | `TestListingCapsFieldLength`, `TestListingCapsRowCount` |
| M6 | Info | Leak regression | No end-to-end check that member tool output stays free of secrets | One test calls every member tool and asserts no credential, CSRF token, SSO token, `sso_gg` URL, profile id, join date or street address appears | `TestMemberToolHandlers` |
| M7 | Info | Input validation | New tool arguments needed negative tests | `state` (two-letter or `all`), `date_from`/`date_to` (`YYYY-MM-DD`), `query` (≤200 chars), `limit` (1–50), `resolve_links` (true/false), `page`/`page_size`, and `tournament_id` (1–25 digits) are validated | `TestFindToolsValidateInput` |
| M8 | Info | Scope | Golf Genius references must stay confined | Only `internal/portal/eventlinks.go` may reference the Golf Genius host or SSO path | `TestGolfGeniusReferencesConfinedToResolver` |

**Confirmed unchanged (no finding):**

- **Read-only:** the only `POST` is still the login form (`TestReadOnlyHTTPMethodsAndBannedPaths`). The resolver uses `GET` only. The dashboard's acknowledgment `POST` (`update_srack`) is never called.
- **Session cookies:** cookies live in the jar (file mode `0600`, directory `0700`, re-verified after write). The resolver has no cookie jar, so portal cookies are never sent to Golf Genius, and no tool returns cookies.
- **SSO tokens:** token-bearing Register links stay in an unexported struct field, so they are never serialized. They are held in the in-memory listing cache for at most 10 minutes and are never written to disk or logged. Only the public event-site URL is cached (in memory, 7 days).
- **Cache:** `internal/cache` is in-memory only. Nothing member-specific is persisted except the cookie jar.
- **Errors:** portal and resolver errors are generic (`event link lookup failed`, `portal status 500`, `login failed`). Transport errors are never wrapped, because Go's URL errors would include the token.
- **Memory:** parsed leaderboard rows and listings are cached instead of raw HTML. Parsing the about 2.7 MB national rankings page peaks at about 55 MB allocated. Deployments on 128 MB containers should set `GOMEMLIMIT` (for example `96MiB`).

## Residual risks

- **Trusted local operator:** stdio MCP clients can invoke any registered tool; member mode still exposes that user’s portal data to the assistant.
- **Upstream integrity:** vgagolf.org / golfcourseapi.com content is trusted for parsing; TLS authenticity depends on the system CA store.
- **Bearer token quality:** operators must choose a high-entropy `VGA_MCP_HTTP_TOKEN` for non-loopback binds.
- **Secrets file encryption:** `VGA_SECRETS_KEY` uses PBKDF2 with a fixed salt (per-install passphrase strength matters).
- **Shared hosts:** running with other users’ credentials on a public bind remains unsupported and unsafe.
- **Golf Genius lookup:** `find_events` makes one request per resolved event to Golf Genius's sign-on endpoint with a token minted for the operator's account. It never follows the redirect, but Golf Genius may still log that hit. Use `resolve_links=false` to avoid it.
- **Portal markup drift:** parsers follow today's portal markup. A redesign makes fields come back empty rather than failing.

## Verification

- Fixture and unit tests cover redaction, redirects, validation, read-only method scan, jar/secrets perms, bearer auth, body limits, nationals position, malformed HTML, and fuzz targets.
- Local gate: `gofmt`, `go vet`, `go test -race`, `golangci-lint`, `go build`, `govulncheck`.
