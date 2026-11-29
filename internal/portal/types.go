package portal

// ProfileSummary is dashboard profile fields. Member ID, join date and
// gender are deliberately not returned.
type ProfileSummary struct {
	Name     string `json:"name,omitempty"`
	Tour     string `json:"tour,omitempty"`
	Region   string `json:"region,omitempty"`
	Handicap string `json:"handicap,omitempty"`
	Flight   string `json:"flight,omitempty"`
	CapBase  string `json:"cap_base,omitempty"`
}

// Stats are dashboard season/career stats.
type Stats struct {
	BestRound    string `json:"best_round,omitempty"`
	AverageScore string `json:"average_score,omitempty"`
	SeasonEvents string `json:"season_events,omitempty"`
	TotalEvents  string `json:"total_events,omitempty"`
	Awards       string `json:"awards,omitempty"`
}

// Ranking is one ranking for a season year.
type Ranking struct {
	Year   string `json:"year,omitempty"`
	Kind   string `json:"kind"` // AFC, State, Region, National
	Rank   string `json:"rank,omitempty"`
	Points string `json:"points,omitempty"`
}

// HandicapPoint is one point in handicap history.
type HandicapPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

// ScorePoint is one recent gross score.
type ScorePoint struct {
	Date   string  `json:"date,omitempty"`
	Course string  `json:"course,omitempty"`
	Gross  float64 `json:"gross"`
	Rating string  `json:"rating,omitempty"`
	Slope  string  `json:"slope,omitempty"`
	Diff   string  `json:"diff,omitempty"`
}

// TournamentHistoryRow is one tournament history table row.
type TournamentHistoryRow struct {
	Tournament string `json:"tournament"`
	Course     string `json:"course,omitempty"`
	Date       string `json:"date,omitempty"`
	Flight     string `json:"flight,omitempty"`
	Tee        string `json:"tee,omitempty"`
	Slope      string `json:"slope,omitempty"`
	Rating     string `json:"rating,omitempty"`
	Diff       string `json:"diff,omitempty"`
	Gross      string `json:"gross,omitempty"`
	Net        string `json:"net,omitempty"`
	Position   string `json:"position,omitempty"`
	Points     string `json:"points,omitempty"`
}

// UpcomingEvent is a member upcoming event.
type UpcomingEvent struct {
	Name  string `json:"name"`
	Date  string `json:"date,omitempty"`
	Venue string `json:"venue,omitempty"`
	URL   string `json:"url,omitempty"`
}

// TournamentResult is a past tournament scorecard summary (addresses omitted).
type TournamentResult struct {
	ID        string           `json:"id"`
	Name      string           `json:"name,omitempty"`
	Date      string           `json:"date,omitempty"`
	Course    string           `json:"course,omitempty"`
	PortalURL string           `json:"portal_url,omitempty"`
	Rounds    []RoundScorecard `json:"rounds,omitempty"`
}

// RoundScorecard is one round of a tournament.
type RoundScorecard struct {
	Round   string        `json:"round,omitempty"`
	Players []PlayerScore `json:"players"`
}

// PlayerScore is one player's scorecard row.
type PlayerScore struct {
	Points string   `json:"points,omitempty"`
	Name   string   `json:"name"`
	Flight string   `json:"flight,omitempty"`
	Tee    string   `json:"tee,omitempty"`
	Slope  string   `json:"slope,omitempty"`
	Rating string   `json:"rating,omitempty"`
	Gross  string   `json:"gross,omitempty"`
	Net    string   `json:"net,omitempty"`
	Holes  []string `json:"holes,omitempty"`
}

// LeaderboardRow is one standings row.
type LeaderboardRow struct {
	Rank         string `json:"rank,omitempty"`
	Name         string `json:"name"`
	Points       string `json:"points,omitempty"`
	Points2      string `json:"points2,omitempty"`
	Location     string `json:"location,omitempty"`
	Region       string `json:"region,omitempty"`
	Division     string `json:"division,omitempty"`
	Flight       string `json:"flight,omitempty"`
	StateRank    string `json:"state_rank,omitempty"`
	RegionalRank string `json:"regional_rank,omitempty"`
	NationalRank string `json:"national_rank,omitempty"`
}

// MemberMatch is a short lookup_member hit.
type MemberMatch struct {
	Name     string `json:"name"`
	Handicap string `json:"handicap,omitempty"`
	Flight   string `json:"flight,omitempty"`
}

// ListingEvent is one event from the member portal's Find Events or View
// Results listings.
type ListingEvent struct {
	State     string `json:"state"`                // full state/section name, e.g. "Utah"
	StateCode string `json:"state_code,omitempty"` // two-letter prefix from the title, e.g. "UT"
	Date      string `json:"date,omitempty"`       // YYYY-MM-DD
	Title     string `json:"title"`
	City      string `json:"city,omitempty"`
	// ResultID is the past-tournament id (View Results only).
	ResultID string `json:"result_id,omitempty"`
	// PortalURL is the member-portal page for this listing.
	PortalURL string `json:"portal_url,omitempty"`
	// EventURL is the public Golf Genius event site, resolved on request.
	EventURL string `json:"event_url,omitempty"`
	// LinkNote explains a missing EventURL.
	LinkNote string `json:"link_note,omitempty"`

	// ssoURL is the per-session single-sign-on link. It carries a login
	// token, so it is never serialized or logged.
	ssoURL string
}
