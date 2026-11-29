# Tools

## Public

### `list_state_events`

- **Inputs:** `state` (`XX` or `all`); optional `date_from`, `date_to`, `city`, `course`
- **Output:** events **sorted by date** (earliest first, then state and title; undated last). Each event has `id`, `stable_key`, `state`, `title`, `date_text`, `city`, `source_url`, `also_in`, and, when the page gives a full date, `date` (`YYYY-MM-DD`). `date_from`/`date_to` are inclusive and compare against `date`; undated events are kept. `city` and `course` are case-insensitive substrings of `city` and `title`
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

Member tools are registered only when credentials are configured. They are **GET/read-only**, and their output omits member ids, join dates, gender and street addresses. Full input and output examples are in [member-mode.md](member-mode.md#tools).

| Tool | Inputs | Output | Source |
| --- | --- | --- | --- |
| `auth_status` | none | `member_mode_enabled`, `session_valid`; logs in once if there is no session | — |
| `my_profile_summary` | none | `name`, `tour`, `region`, `handicap`, `flight`, `cap_base` | `/app/dashboard` |
| `my_stats` | none | `best_round`, `average_score`, `season_events`, `total_events`, `awards` | `/app/dashboard` |
| `my_rankings` | `year` | `rankings[]`: `year`, `kind` (AFC/State/Region/National), `rank`, `points` | `/app/dashboard` |
| `my_handicap_history` | none | `points[]`: `date` (`YYYY-MM-DD`), `value` | dashboard chart |
| `my_recent_scores` | none | `scores[]`: `date`, `course`, `gross`, `rating`, `slope`, `diff` | dashboard chart |
| `my_tournament_history` | `query`, `flight`, `page`, `page_size` (≤100) | `total`, `page`, `rows[]`: `tournament`, `course`, `date`, `flight`, `tee`, `slope`, `rating`, `diff`, `gross`, `net`, `position`, `points` | dashboard table |
| `my_upcoming_events` | none | `events[]`: `name`, `date`, `venue`, `url`; only events you are registered for | dashboard |
| `find_events` | `state` (required), `query`, `date_from`, `date_to`, `limit` (default 25, ≤50), `resolve_links` (default `true`) | `total`, `portal_page`, `events[]` (see [Listing fields](#listing-fields)); **earliest first** | `/app/find-events` |
| `find_results` | `state` (required), `query`, `date_from`, `date_to`, `page`, `page_size` (≤100) | `total`, `page`, `portal_page`, `results[]` (see [Listing fields](#listing-fields)); **newest first** | `/app/view-results` |
| `tournament_results` | `tournament_id` (required, 1–25 digits), `round` | `id`, `name`, `date`, `course`, `portal_url`, `rounds[]`: `round`, `players[]` (`points`, `name`, `flight`, `tee`, `slope`, `rating`, `gross`, `net`, `holes[]`) | `/app/past-tournaments/{id}` |
| `leaderboards` | `kind` (required: `rankings`, `afc` or `liberty`), `year`, `location`, `region`, `division`, `flight`, `page`, `page_size` (default 50, ≤100) | `kind`, `total`, `page`, `rows[]`: `rank`, `name`, `points`, `points2`, `location`, `region`, `division`, `flight`, `state_rank`, `regional_rank`, `national_rank` (each only when the page has it) | `/app/member-leaderboards`, `/app/afc-leaderboards`, `/app/liberty-cup-standings` (with `-YYYY` for `year`) |
| `lookup_member` | `name` (required), `page`, `page_size` (≤25) | `recordsTotal`, `recordsFiltered`, `data[]`: `name`, `handicap`, `flight` | `/app/memberlist-ajax`; off unless `--enable-lookup-member` is set |

### Listing fields

`find_events` and `find_results` return the same object:

| Field | Meaning |
| --- | --- |
| `state` | The portal's state section, for example `Utah` |
| `state_code` | The two-letter prefix from the title, for example `UT` |
| `date` | `YYYY-MM-DD` |
| `title` | Event title as shown on the portal |
| `city` | Trailing city from the title, when present |
| `result_id` | `find_results` only; pass it to `tournament_results` |
| `portal_url` | The `/app/past-tournaments/<id>` page for results; the Find Events page for upcoming events |
| `event_url` | `find_events` only; the public Golf Genius event site |
| `link_note` | Why `event_url` is missing |

### Filtering and sorting

- `state` is a two-letter code or `all`. It matches either `state_code` or the state section.
- `query` is a case-insensitive substring of title, city and state.
- `date_from` and `date_to` are inclusive `YYYY-MM-DD` bounds. Rows without a date are kept.
- Ties on date sort by title. Undated rows sort last.
- Leaderboard filters:
  - `location` and `region` are substring matches.
  - `division` (branch) is an exact match, case-insensitive.
  - `flight` matches with or without the word "Flight" (`Blue` matches `Blue Flight`).

### Event links

On the portal, each upcoming event's **Register** button is a Golf Genius single-sign-on link that carries a per-page-load login token. `find_events` never returns that link. Instead, for each returned event (at most 25 per call), it does the following:

1. Makes **one** `GET` to the link, **without following the redirect** and without cookies.
2. Keeps only the redirect target's public path, for example `https://www.golfgenius.com/websites/<id>`.

That public page has the event details, tee sheets and the registration entry point. Results are cached in memory for 7 days. If no link is available, `link_note` explains why. Set `resolve_links=false` to skip this step. Details and limits are in [member-mode.md](member-mode.md#event-links-golf-genius).

Out of scope: benefits, manage-subscription, user-profile edits, register/pay/withdraw, and any Golf Genius page beyond that one redirect lookup.
