# Member mode security model

Member mode is **off by default**. Public tools work with zero credentials.

## Principles

1. **Single-user:** one VGA account per process. Do not host shared logins.
2. **Read-only:** only `GET` to member pages. The **only** `POST` is the login form to `https://vgagolf.org/app/login`.
3. **Credential destination lock:** credentials are validated in code to require HTTPS host `vgagolf.org`.
4. **No logout side effects:** the client does not call `/app/logout`.
5. **Session refresh:** if a request ends at `/app/login`, the client re-parses CSRF `_token`, posts credentials, and retries.
6. **Cookie jar:** persisted at mode `600` under the data directory.
7. **Redaction:** logs may say `session expired` / `login failed` but must not print passwords, cookies, CSRF tokens, full emails, or member ids.
8. **Opt-in lookup:** `lookup_member` is disabled unless `--enable-lookup-member` / `VGA_MCP_ENABLE_LOOKUP_MEMBER` is set; page size is capped.

## Forbidden paths

No code paths for: register, pay, withdraw, edit profile, score entry, `/app/benefits`, `/app/manage-subscription`, `/app/user-profile`, bulk `/app/view-user/{id}`, the dashboard acknowledgment `POST`, or any Golf Genius page.

The one Golf Genius request is the event-link lookup in `find_events`: a single cookie-less `GET` to `https://www.golfgenius.com/sso_gg` that does not follow the redirect and keeps only a `/websites/<id>` or `/pages/<id>` path. The token-bearing link is never returned, cached on disk or logged. See [tools.md](tools.md#event-links).

## Memory

The national rankings table and the results listing are several MB. Parsed rows are cached instead of raw HTML, and the listings use a streaming tokenizer. On small hosts, set `GOMEMLIMIT` (for example `96MiB` under a 128 MB container limit).

## CI

CI never receives member credentials. Tests use synthetic fixtures and `httptest` only.
