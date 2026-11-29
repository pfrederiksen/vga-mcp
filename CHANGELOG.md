# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `find_events`: every upcoming event from the member portal's Find Events page.
  - Filter by state, text and date range; results are sorted by date.
  - Each event can include `event_url`, a direct link to its public Golf Genius event page. The token-bearing sign-on link is resolved once, with no redirect following, and is never returned.
  - `resolve_links=false` skips link resolution.
- `find_results`: past events from View Results, newest first, with `result_id` and the portal results link.
- `leaderboards`:
  - `year` selects a season page.
  - The national rankings table adds `state_rank`, `regional_rank` and `national_rank`.
  - Liberty Cup rows add `points2`.
- `my_recent_scores` adds `date`, `course`, `rating`, `slope` and `diff`. `my_profile_summary` adds `tour` and `cap_base`.
- `my_upcoming_events` adds a portal `url` when one is available.
- `tournament_results` adds the event's `portal_url`, and its `round` filter selects one round.
- `auth_status` now logs in on demand when there is no session yet.
- A login cooldown: after a failed login, no new credential POST is sent for 5 minutes.
- Documentation:
  - full member-mode guide with synthetic examples, event-link behaviour, caching, limits and troubleshooting
  - configuration reference
  - architecture of the session flow and parsers
  - a member-mode security review
- A new README header image.

### Changed

- Member parsers were rewritten against the current portal markup: dashboard profile, stats, rankings, chart series, history table, leaderboards, past tournaments and member search.
- `list_state_events` results are sorted by date, and each event carries an ISO `date` when its date text is complete. `date_from`/`date_to` compare ISO dates.
- Large listing pages are parsed with a streaming tokenizer. Parsed rows, not raw HTML, are cached: Find Events for 10 minutes, View Results for 6 hours, leaderboards for 20 minutes.
- Numeric ids accept up to 25 digits, which covers past-tournament ids.

### Security

- The event-link resolver is locked to `https://www.golfgenius.com/sso_gg`.
  - Only same-scheme, same-host redirects to `/websites/<id>` or `/pages/<id>` are accepted.
  - URLs with userinfo are rejected.
  - Returned URLs are rebuilt from the validated path.
- Portal links in tool output are limited to clean `https://vgagolf.org/app/...` URLs.
- Captured listing fields are capped at 512 bytes, and rows at 20,000 per page.
- New tests cover output leaks across all member tools, input validation for the new tools, and confinement of Golf Genius references.
- See [docs/security-review.md](docs/security-review.md#member-mode-review-portal-parsers-event-finders-and-link-resolver).

## [0.1.0]

### Added

- First release: a read-only MCP server for public VGA events, leaders, chapters and nationals results, with optional single-user member mode, stdio and Streamable HTTP transports, polite caching, and a security review.
