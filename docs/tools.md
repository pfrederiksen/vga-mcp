# Tools

## Public

### `list_state_events`

- **Inputs:** `state` (`XX` or `all`); optional `date_from`, `date_to`, `city`, `course`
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
| `my_upcoming_events` | Dashboard upcoming |
| `tournament_results` | `/app/past-tournaments/{id}` |
| `leaderboards` | `rankings` \| `afc` \| `liberty` |
| `lookup_member` | Off by default; small page size cap |

Out of scope: benefits, manage-subscription, user-profile edits, register/pay/withdraw, Golf Genius.
