# Architecture

```
MCP client (stdio or Streamable HTTP)
        │
        ▼
  internal/mcp        tool registration, argument validation (internal/validate), JSON results
        │
   ┌────┴──────────────┐
   ▼                   ▼
internal/scraper    internal/portal ─────────────► LinkResolver ──► www.golfgenius.com/sso_gg
(public pages)      (member parsers)                (one GET, no redirect follow, no cookies)
   │                   │
   │                   ▼
   │               internal/auth  (credentials, cookie jar, login POST, path allowlist)
   │                   │
   └────────┬──────────┘
            ▼
  internal/httputil + internal/cache  (10 MiB body cap, spacing, backoff, TTL, single-flight)
            ▼
   vgagolf.org  (public WordPress site + Laravel member portal under /app)
```

## Packages

| Package | Responsibility |
| --- | --- |
| `cmd/vga-mcp` | Flags and env, data-dir setup, building the server |
| `internal/mcp` | MCP server and tools, stdio and Streamable HTTP transports, bearer-token check |
| `internal/validate` | Shared argument validation (state, dates, pages, ids, string lengths) |
| `internal/scraper` | Public WordPress pages: state and national events, leaders, chapters, nationals results, snapshots |
| `internal/portal` | Member-portal parsers and the `Client` that fetches and caches them; `LinkResolver` for Golf Genius event links |
| `internal/auth` | Credentials (env or secrets file), persistent cookie jar, login flow, cooldown, member path allowlist |
| `internal/httputil` | Polite HTTP client: User-Agent, timeouts, spacing, `Retry-After`, backoff, body cap |
| `internal/cache` | In-memory TTL cache with single-flight |
| `internal/course` | Optional golfcourseapi.com lookup |

## Member portal and session flow

1. A member tool calls `portal.Client`. The client checks the in-memory cache first, keyed by page, which holds parsed rows.
2. On a miss, `auth.Session.Get(path)` does the following:
   1. Resolves `path` against `https://vgagolf.org`. It rejects absolute foreign URLs, Golf Genius URLs and forbidden paths (register, pay, withdraw, edit, benefits, subscription, profile, bulk view-user, logout).
   2. Sends a `GET` with the cookie jar.
   3. If the response ended on `/app/login`, the session expired. It logs in, then retries the `GET` once.
3. **Login** (`Session.Login`):
   1. If a login failed in the last 5 minutes, it returns `ErrLoginCoolingDown` without contacting the portal.
   2. Otherwise it reads the login form's CSRF `_token`, validates the destination (HTTPS, `vgagolf.org`, `/app/login`), and POSTs the form. Every redirect is checked to stay on `vgagolf.org` over HTTPS.
   3. On success, it saves the cookie jar (file `600`, directory `700`).
4. The body (at most 10 MiB) is parsed. Then the parsed result is cached and filtered, sorted and paged for the tool.

The only non-GET request anywhere in the code is that login POST, which is enforced by tests.

## Parsers

| Page | Parser | Notes |
| --- | --- | --- |
| `/app/dashboard` | goquery | Profile card, stat blocks, ranking rows, ApexCharts JSON series (`Recent Scores`, `H.I`), upcoming panel, history table (headers in `th` or `td`, rows with or without `tbody`) |
| `/app/find-events`, `/app/view-results` | **streaming** `x/net/html` tokenizer | Pages up to about 7 MB with about 10,000 events. One pass collects state section, date parts, title and link per event, without building a DOM |
| `/app/member-leaderboards[-YYYY]` | goquery | About 2.7 MB with more than 6,000 rows. Tolerates rows without `<tr>` open tags. Parsed once per TTL, and only rows are cached |
| `/app/afc-leaderboards[-YYYY]`, `/app/liberty-cup-standings[-YYYY]` | goquery | Branch cards → region boxes → member rows |
| `/app/past-tournaments/{id}` | goquery | Header fields plus one table per round tab. The address is dropped |
| `/app/memberlist-ajax` | JSON | DataTables shape. Ids are dropped |

### Streaming listing parser

`ParseEventListing` runs a small state machine (`listingParser`) over tokens:

- A `div.show-by-state[data-show]` sets the current state.
- Each `.t-event` starts an event.
- `span.month`, `span.day` and `small.year` become an ISO date.
- `span.t-event-title` becomes the title, split into `state_code`, name and city.
- `a.t-event-modal-trigger` supplies the link. A `/app/past-tournaments/<id>` link becomes `result_id`. A Golf Genius sign-on link is kept in an **unexported** field (`ssoURL`) that is never serialized.

Limits: at most 20,000 events per page and 512 bytes per captured field. Memory stays near the size of the parsed rows rather than a full DOM.

## Event links

`LinkResolver` is the only code that talks to Golf Genius. Its host and scheme are fixed to `https://www.golfgenius.com`. Tests can point it at loopback only.

For each event it does the following:

1. Validates the sign-on URL: exact host, `/sso_gg` path, no userinfo.
2. Sends one cookie-less `GET` that does not follow redirects.
3. Accepts a `Location` on the same scheme and host whose path is `/websites/<digits>` or `/pages/<digits>`.
4. Returns a URL rebuilt from that path only.

Results are cached for 7 days, and lookups are spaced 400 ms apart. Errors are generic, so tokens never appear in messages. See [member-mode.md](member-mode.md#event-links-golf-genius).

## Caching

`internal/cache` is an in-memory TTL map with single-flight, so concurrent identical requests share one upstream fetch. Large pages cache **parsed rows**, never raw HTML. Nothing in the cache is written to disk. TTLs are listed in [configuration.md](configuration.md#caching--politeness).

## Event identity (public)

State events use a SHA-1 hash of `state|raw` as `id`, and `state|normalized_title` as `stable_key` (the same idea as the standalone vga-events CLI). Cross-state duplicates are collapsed with `also_in`. Events are sorted by ISO date, with undated events last.

## Transports

- **stdio:** the default for Claude Desktop and Cursor MCP configs.
- **HTTP:** `--http addr` serves Streamable HTTP at `/mcp`. It binds to loopback by default. A non-loopback bind requires a bearer token, and member mode refuses to start on one without a token.

## Out of scope

- Golf Genius pages, beyond the single redirect lookup that turns a Register link into a public event-site URL.
- Registration, payment and withdrawal.
- The Stripe billing portal and benefits codes.
- Profile edits and score entry.
- Bulk member-directory crawls.
