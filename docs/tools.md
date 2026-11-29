# Tools

## Public

### `list_state_events`

- **Inputs:** `state` (`XX` or `all`); optional `date_from`, `date_to`, `city`, `course`
- **Output:** events sorted by date (undated last); each has `date_text` and, when the page gives a full date, `date` (`YYYY-MM-DD`)
- **Source:** `https://vgagolf.org/state-events/`
- A successful fetch that parses **zero** events is an error (likely markup change).

### `list_national_events`

- **Inputs:** optional `series` (AFC, Liberty Cup, Senior, Regionals, Nationals)
- **Source:** `https://vgagolf.org/national-events/`

### `search_events` / `get_event`

Operate on the cached public state-event list. `get_event` accepts event `id` or `stable_key`.

### `list_new_events`

Compares the current public list to a local snapshot under the data directory (`snapshot.json` / `snapshot_XX.json`).

### `list_leaders` / `list_chapters` / `list_nationals_results`

Public WordPress pages. Nationals results default to the latest published year page (for example `/2025-nationals-final/`).

### `get_course_info`

Registered only when `GOLF_COURSE_API_KEY` is set. Uses golfcourseapi.com; results cached ~30 days.

## Member (credentials required)

All member tools are **GET/read-only**. Default payloads omit member ids and street addresses.

| Tool | Notes |
| --- | --- |
| `auth_status` | No secrets in output |
| `my_profile_summary` | Dashboard fields |
| `my_stats` | Best round, averages, counts |
| `my_rankings` | Optional `year` |
| `my_handicap_history` | JS chart series |
| `my_recent_scores` | Last five gross |
| `my_tournament_history` | Paged / filterable |
| `my_upcoming_events` | Dashboard "Upcoming Events" (events you are registered for) |
| `find_events` | `/app/find-events`; `state` (`XX`/`all`), optional `query`, `date_from`, `date_to`, `limit` (≤50), `resolve_links` (default `true`). Sorted by date. See *Event links* below |
| `find_results` | `/app/view-results`; same filters plus `page`/`page_size`; newest first; returns `result_id` and `portal_url` |
| `tournament_results` | `/app/past-tournaments/{id}` (ids from `find_results`); optional `round` |
| `leaderboards` | `rankings` (national table with state/regional/national rank) \| `afc` \| `liberty`; optional `year`, filters `location`, `region`, `division` (branch), `flight` |
| `lookup_member` | Off by default; small page size cap |

### Event links

On the portal, each upcoming event's **Register** button is a Golf Genius single-sign-on link that carries a per-page-load login token. `find_events` never returns that link. Instead, for each returned event (at most 25 per call) it makes **one** `GET` to the link **without following the redirect**, without cookies, and keeps only the redirect target's public path, for example `https://www.golfgenius.com/websites/<id>`. That public page has the event details, tee sheets and the registration entry point. Results are cached for 7 days. Set `resolve_links=false` to skip this step.

Out of scope: benefits, manage-subscription, user-profile edits, register/pay/withdraw, and any Golf Genius page beyond that one redirect lookup.
