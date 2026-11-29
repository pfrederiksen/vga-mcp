# Member mode

Member mode adds read-only tools that use **your own** VGA member login: your dashboard (profile, stats, rankings, handicap chart, recent scores, tournament history), the portal's event and results listings, past tournament scorecards, and the official leaderboards.

It is **off by default**. The public tools work with no credentials.

> All examples on this page use **synthetic data**. Names, scores, ids and links are made up.

- [Setup](#setup)
- [How a request works](#how-a-request-works)
- [Tools](#tools)
- [Event links (Golf Genius)](#event-links-golf-genius)
- [Caching and politeness](#caching-and-politeness)
- [Limits](#limits)
- [Security model](#security-model)
- [Troubleshooting](#troubleshooting)

## Setup

### 1. Provide credentials

The server reads credentials in this order:

1. Environment variables `VGA_EMAIL` and `VGA_PASSWORD`.
2. Otherwise, the secrets file (default `~/.config/vga-mcp/secrets`, override with `--secrets` or `VGA_MCP_SECRETS`). It uses `KEY=value` lines and allows `#` comments. Keep it at mode `600`.
3. Optional: set `VGA_SECRETS_KEY` to read an AES-256-GCM-encrypted secrets file.

```bash
mkdir -p ~/.config/vga-mcp && chmod 700 ~/.config/vga-mcp
umask 077
cat > ~/.config/vga-mcp/secrets <<'CREDS'
VGA_EMAIL=you@example.com
VGA_PASSWORD=change-me
CREDS
```

Never put a literal password in an MCP client config or a committed file. See [README → MCP client config](../README.md#mcp-client-config).

### 2. Start the server

- **stdio** (Claude Desktop, Cursor): no extra flags are needed.
- **Streamable HTTP:** `vga-mcp --http 127.0.0.1:8080`. Member mode on a **non-loopback** bind refuses to start without a bearer token (`--http-token` or `VGA_MCP_HTTP_TOKEN`).

### 3. Check the session

Call `auth_status`. If no session exists yet, it logs in once, then reports:

```json
{ "member_mode_enabled": true, "session_valid": true }
```

Member tools, including `auth_status`, are registered only when credentials are configured. Without credentials they do not appear in the tool list.

### Docker / small hosts

```yaml
services:
  vga-mcp:
    image: vga-mcp:local
    command: ["--http", "0.0.0.0:8080"]
    env_file: .env              # VGA_MCP_HTTP_TOKEN, VGA_EMAIL, VGA_PASSWORD (mode 600, never committed)
    environment:
      VGA_MCP_DATA_DIR: /data
      GOMEMLIMIT: 96MiB         # recommended under a 128 MB limit
    read_only: true
    mem_limit: 128m
    tmpfs:
      - /data:uid=10001,gid=10001,mode=0700
    ports:
      - "127.0.0.1:8080:8080"
```

With `/data` on tmpfs, the cookie jar is lost on restart. That is harmless: the next member call logs in again.

## How a request works

```
tool call ──► validate args ──► in-memory cache hit? ──yes──► filter / sort / page ──► JSON
                                      │no
                                      ▼
                         GET https://vgagolf.org/app/...  (cookie jar)
                                      │
                       redirected to /app/login? ──yes──► GET /app/login (read CSRF _token)
                                      │                     POST /app/login (the only POST)
                                      │                     retry the GET once
                                      ▼
                         parse HTML (goquery or streaming tokenizer)
                                      ▼
                         cache the parsed rows, not the HTML
```

- **Login:** the client reads the CSRF `_token` from the login form, then POSTs `email`, `password`, `_token` and `remember` to `https://vgagolf.org/app/login`. The URL, scheme, host and every redirect are checked in code before credentials are sent.
- **Cooldown:** if a login fails, no new credential POST is sent for 5 minutes. Calls during that window fail with `login recently failed; retrying later`. This protects the account from lockout when the password is wrong.
- **Cookies:** stored in the cookie jar (default `$VGA_MCP_DATA_DIR/cookies.json`, file mode `600`, directory `700`). Only `vgagolf.org` cookies are stored.

## Tools

All arguments are strings (MCP clients often send numbers as strings). Common validation:

| Argument | Rule |
| --- | --- |
| `state` | Two-letter code (`UT`) or `all`, case-insensitive |
| `date_from`, `date_to` | `YYYY-MM-DD`, inclusive. Undated rows are not dropped by date filters |
| `query` | Up to 200 characters. Case-insensitive substring match |
| `page` | Integer ≥ 1 (default 1) |
| `page_size` | Integer from 1 to 100, unless a tool says otherwise |
| `year` | Four digits |

Invalid input returns a tool error such as `state must be a two-letter code or 'all'` or `date must be YYYY-MM-DD`, and makes no upstream request.

### `auth_status`

Reports whether member mode is enabled and the session is valid. It contains no secrets.

**Input:** none.

```json
{ "member_mode_enabled": true, "session_valid": true }
```

### `my_profile_summary`

Profile card from `/app/dashboard`. Member ID, join date and gender are **deliberately omitted**.

**Input:** none.

```json
{
  "name": "Alex Example",
  "tour": "Example Tour",
  "region": "Example Region",
  "handicap": "12.3",
  "flight": "Blue",
  "cap_base": "Example Base"
}
```

### `my_stats`

Stat blocks from the dashboard.

**Input:** none.

```json
{ "best_round": "79", "average_score": "86.4", "season_events": "6", "total_events": "21" }
```

`awards` is included when the dashboard shows it.

### `my_rankings`

Season rankings: AFC, State, Region and National.

**Input:** `year` (optional). Example: `{ "year": "2026" }`

```json
{
  "rankings": [
    { "year": "2026", "kind": "AFC", "rank": "4", "points": "310" },
    { "year": "2026", "kind": "State", "rank": "12", "points": "310" }
  ]
}
```

### `my_handicap_history`

Handicap index chart series ("H.I") from the dashboard, oldest first.

**Input:** none.

```json
{ "points": [ { "date": "2026-01-15", "value": 13.1 }, { "date": "2026-02-15", "value": 12.3 } ] }
```

### `my_recent_scores`

The dashboard "Recent Scores" chart, which holds the last five rounds.

**Input:** none.

```json
{
  "scores": [
    { "date": "2026-03-01", "course": "Example Pines", "gross": 84, "rating": "70.1", "slope": "125", "diff": "12.6" }
  ]
}
```

### `my_tournament_history`

The dashboard tournament-history table, paged.

**Inputs:**

- `query`: matches tournament or course
- `flight`: for example `Blue` or `Blue Flight`
- `page`, `page_size`: default 25, max 100

Example: `{ "query": "pines", "page_size": "10" }`

```json
{
  "total": 1,
  "page": 1,
  "rows": [
    {
      "tournament": "AZ - Example Pines 3/1",
      "course": "Example Pines",
      "date": "2026-03-01",
      "flight": "Blue Flight",
      "tee": "White",
      "slope": "125",
      "rating": "70.1",
      "diff": "12.6",
      "gross": "84",
      "net": "72",
      "position": "3",
      "points": "40"
    }
  ]
}
```

### `my_upcoming_events`

The dashboard's **Upcoming Events** panel, which lists events **you are registered for**. If you are not registered for anything, the result is `{ "events": [] }`. To browse every upcoming event, use `find_events`.

**Input:** none.

```json
{ "events": [ { "name": "AZ - Example Pines 4/2", "date": "2026-04-02", "venue": "Example Pines", "url": "https://vgagolf.org/app/..." } ] }
```

`url` is set only when the link is a plain portal page under `https://vgagolf.org/app/`. Query strings, fragments and any other host, including sign-on links, are dropped.

### `find_events`

Upcoming events from the portal's **Find Events** page (`/app/find-events`) for every state, **sorted by date (earliest first)**. Each event can include `event_url`, the event's public Golf Genius site; see [Event links](#event-links-golf-genius).

**Inputs:**

- `state` (required)
- `query`, `date_from`, `date_to`
- `limit`: default 25, max 50
- `resolve_links`: `true` (default) or `false`

Example: `{ "state": "AZ", "date_from": "2027-03-01", "date_to": "2027-03-31" }`

```json
{
  "total": 2,
  "portal_page": "https://vgagolf.org/app/find-events",
  "events": [
    {
      "state": "Arizona",
      "state_code": "AZ",
      "date": "2027-03-05",
      "title": "AZ - Example Pines 3/5 - Exampleville",
      "city": "Exampleville",
      "portal_url": "https://vgagolf.org/app/find-events",
      "event_url": "https://www.golfgenius.com/websites/1234567890123456789"
    },
    {
      "state": "Arizona",
      "state_code": "AZ",
      "date": "2027-03-06",
      "title": "AZ - Sample Canyon 3/6 - Exampleville",
      "city": "Exampleville",
      "portal_url": "https://vgagolf.org/app/find-events",
      "link_note": "event has no public event site yet"
    }
  ]
}
```

- `total` counts every match before `limit` is applied.
- `query` matches the title, city and state name.
- `state` matches either the two-letter prefix in the title or the portal's state section.

### `find_results`

Past events from the portal's **View Results** page (`/app/view-results`), **newest first**. Use `result_id` with `tournament_results`.

**Inputs:**

- `state` (required)
- `query`, `date_from`, `date_to`
- `page`, `page_size`: default 25, max 100

Example: `{ "state": "AZ", "query": "pines", "page_size": "5" }`

```json
{
  "total": 14,
  "page": 1,
  "portal_page": "https://vgagolf.org/app/view-results",
  "results": [
    {
      "state": "Arizona",
      "state_code": "AZ",
      "date": "2026-03-01",
      "title": "AZ - Example Pines 3/1 - Exampleville",
      "city": "Exampleville",
      "result_id": "12345678901234567890",
      "portal_url": "https://vgagolf.org/app/past-tournaments/12345678901234567890"
    }
  ]
}
```

### `tournament_results`

Scorecards from `/app/past-tournaments/{id}`. The course street address is omitted.

**Inputs:**

- `tournament_id` (required): 1–25 digits, from `find_results`
- `round` (optional): for example `Round 1` or `1`

Example: `{ "tournament_id": "12345678901234567890" }`

```json
{
  "id": "12345678901234567890",
  "name": "AZ - Example Pines 3/1",
  "date": "2026-03-01",
  "course": "Example Pines",
  "portal_url": "https://vgagolf.org/app/past-tournaments/12345678901234567890",
  "rounds": [
    {
      "round": "Round 1",
      "players": [
        {
          "points": "50",
          "name": "Sam Sample",
          "flight": "Blue Flight",
          "tee": "White",
          "slope": "125",
          "rating": "70.1",
          "gross": "80",
          "net": "70",
          "holes": ["4", "5", "3", "…"]
        }
      ]
    }
  ]
}
```

### `leaderboards`

The official standings pages.

| `kind` | Portal page | Row fields |
| --- | --- | --- |
| `rankings` | `/app/member-leaderboards[-YYYY]`, the national table | `rank`, `name`, `location` (state), `region`, `division` (branch), `flight`, `points`, `state_rank`, `regional_rank`, `national_rank` |
| `afc` | `/app/afc-leaderboards[-YYYY]` | `rank`, `name`, `division` (branch), `region`, `points` |
| `liberty` | `/app/liberty-cup-standings[-YYYY]` | `rank`, `name`, `division` (branch), `points`, `points2` |

**Inputs:**

- `kind` (required)
- `year`: the portal currently links 2023 to 2026 for rankings and AFC, and 2026 to 2027 for Liberty Cup
- `location` and `region`: substring match
- `division`: exact match, case-insensitive
- `flight`: `Blue` matches `Blue Flight`
- `page`, `page_size`: default 50, max 100

Example: `{ "kind": "rankings", "location": "AZ", "flight": "Blue", "page_size": "2" }`

```json
{
  "kind": "rankings",
  "total": 57,
  "page": 1,
  "rows": [
    {
      "rank": "1",
      "name": "Sam Sample",
      "location": "AZ",
      "region": "West",
      "division": "Army",
      "flight": "Blue Flight",
      "points": "820",
      "state_rank": "1",
      "regional_rank": "3",
      "national_rank": "18"
    }
  ]
}
```

### `lookup_member` (opt-in)

Registered only with `--enable-lookup-member` or `VGA_MCP_ENABLE_LOOKUP_MEMBER=true`. It runs a short name search against the portal's member list and returns names, handicaps and flights, never ids.

**Inputs:**

- `name` (required)
- `page`
- `page_size`: default 10, max 25

```json
{ "draw": 1, "recordsTotal": 2, "recordsFiltered": 2, "data": [ { "name": "Sam Sample", "handicap": "9.8", "flight": "Red Flight" } ] }
```

## Event links (Golf Genius)

On the portal, each upcoming event's **Register** button is a Golf Genius single-sign-on (SSO) link: `https://www.golfgenius.com/sso_gg?token=…`. The token is minted for your account on every page load, so the link is a credential. vga-mcp **never returns, logs or writes it to disk**.

With `resolve_links=true`, for each returned event `find_events` does the following:

1. Sends **one** `GET` to that link: no cookies, no redirect following, and an HTML `Accept` header.
2. Reads the `Location` header and accepts it only when it stays on `https://www.golfgenius.com` and the path is `/websites/<digits>` or `/pages/<digits>`.
3. Returns `https://www.golfgenius.com/websites/<id>`, rebuilt from that path alone, as `event_url`.

That public event site has the event details, tee times, results and the registration entry point. Registration happens there, **in your browser**, never through vga-mcp.

| Situation | Result |
| --- | --- |
| Link resolved | `event_url` set |
| Golf Genius has no public site for the event yet (the redirect goes to its home page) | `link_note: "event has no public event site yet"` |
| More than 25 events in the result | Events after the 25th get `link_note: "not resolved (limit reached); narrow the search to get this link"` |
| Network or HTTP error | `link_note` with a generic message, for example `event link lookup failed` |
| `resolve_links=false` | Neither field is set, and no Golf Genius request is made |

**Limits and caveats:**

- Resolved links are cached in memory for 7 days. Requests to Golf Genius are spaced at least 400 ms apart, so a first call for 25 events can take about 10 seconds.
- Golf Genius may log each lookup against your account, because the token identifies you. Use `resolve_links=false` if you do not want that.
- Duplicate or placeholder listings on the portal often have no public site and come back with a `link_note`.
- `portal_url` for upcoming events is the Find Events page itself. The portal has no stable per-event page for upcoming events.

## Caching and politeness

| Data | Cache (in memory only) |
| --- | --- |
| Dashboard (profile, stats, rankings, charts, history, upcoming) | 20 min |
| Find Events listing (parsed rows) | 10 min |
| View Results listing (parsed rows) | 6 h |
| Leaderboards (parsed rows) | 20 min |
| Past tournament page | 1 h |
| Member lookup | 5 min |
| Resolved event links | 7 days |

In addition:

- Concurrent identical requests are coalesced (single-flight).
- Requests to `vgagolf.org` are spaced at least 1.5 s apart, with `Retry-After` and exponential backoff on 429 and 5xx responses.
- Restarting the server clears every cache. Only the cookie jar and the public-event snapshots are written to disk.

## Limits

| Limit | Value |
| --- | --- |
| Response body | 10 MiB per page (the View Results page is about 7 MB today) |
| Rows parsed per listing page | 20,000 |
| Rows parsed per leaderboard | 20,000 |
| Characters kept per listing field | 512 bytes |
| `find_events` results | 50 per call, with links resolved for at most 25 |
| Page size | 100 (25 for `lookup_member`) |

**Memory:** the Find Events and View Results listings are parsed with a streaming HTML tokenizer. The national rankings page (about 2.7 MB, more than 6,000 rows) is parsed into a DOM once, which peaks at about 55 MB allocated, and then only the rows are cached. Under a 128 MB container limit, set `GOMEMLIMIT=96MiB`.

## Security model

1. **Single user:** one VGA account per process. Do not host shared logins.
2. **Read-only:** member pages are fetched with `GET` only. The **only** `POST` is the login form to `https://vgagolf.org/app/login`. The dashboard's acknowledgment `POST` is never called.
3. **Credential destination lock:** code requires HTTPS, host `vgagolf.org` and path `/app/login`, and checks every redirect.
4. **No logout side effects:** the client never calls `/app/logout`.
5. **Path allowlist:** member requests must be relative portal paths. Absolute foreign URLs, Golf Genius URLs and forbidden paths are rejected.
6. **Cookie jar:** file mode `600`, directory `700`, `vgagolf.org` cookies only.
7. **Redaction:** logs and tool errors never include passwords, cookies, CSRF tokens, full emails, member ids or SSO tokens.
8. **Minimal output:** tools omit member id, join date, gender and street addresses.
9. **Opt-in lookup:** `lookup_member` is off unless enabled, and its page size is capped.

**Forbidden:** there are no code paths for register, pay, withdraw, profile edits, score entry, `/app/benefits`, `/app/manage-subscription`, `/app/user-profile`, bulk `/app/view-user/{id}`, or any Golf Genius page beyond the single redirect lookup above.

For the full review, see [security-review.md](security-review.md).

**CI** never receives member credentials. Tests use synthetic fixtures and `httptest` only.

## Troubleshooting

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Member tools are missing from the tool list | No credentials were found | Set `VGA_EMAIL`/`VGA_PASSWORD` in the server's environment (for Docker, in `env_file`) or create the secrets file, then restart |
| `auth_status` → `session_valid: false` | Wrong credentials, portal down, or network blocked | Log in at vgagolf.org in a browser to confirm the password, then check that the host can reach `https://vgagolf.org` |
| `login recently failed; retrying later` | A login failed within the last 5 minutes | Fix the credentials and restart, or wait 5 minutes |
| `login failed` | The portal rejected the credentials, or the login page changed | Confirm the password in a browser. If it works there, open an issue |
| `csrf token not found` | The login page markup changed | Open an issue |
| Server refuses to start on `0.0.0.0` | Member mode on a non-loopback bind without a bearer token | Set `VGA_MCP_HTTP_TOKEN` |
| `my_upcoming_events` is empty | You are not registered for any event | Use `find_events` to browse |
| Every listing comes back with `total: 0` | Portal markup changed, or the session landed on the login page | Run `auth_status`. If the session is valid, open an issue |
| `event_url` is missing and `link_note` is set | See [Event links](#event-links-golf-genius) | Narrow the search, or open the portal page |
| Fields are empty or missing | Markup drift; the parsers prefer empty fields over failing | Open an issue, with no personal data |
| Container killed (OOM) | Large leaderboard parse under a tight memory limit | Set `GOMEMLIMIT` to about 75% of the container limit |
| Slow first call | Cold cache, 1.5 s request spacing, or link resolution (400 ms per event) | Later calls hit the cache. Use `resolve_links=false` for speed |

When reporting an issue, **never** paste portal HTML, cookies, tokens or your member data. Describe the symptom and the tool arguments instead.
