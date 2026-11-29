package portal

// ProfileSummary is dashboard profile fields (member id omitted by default).
type ProfileSummary struct {
	Name     string `json:"name,omitempty"`
	Handicap string `json:"handicap,omitempty"`
	Flight   string `json:"flight,omitempty"`
	Region   string `json:"region,omitempty"`
	State    string `json:"state,omitempty"`
}

// Stats are dashboard season/career stats.
type Stats struct {
	BestRound    string `json:"best_round,omitempty"`
	AverageScore string `json:"average_score,omitempty"`
	SeasonEvents string `json:"season_events,omitempty"`
	TotalEvents  string `json:"total_events,omitempty"`
	Awards       string `json:"awards,omitempty"`
}

// Ranking is one rankings-by-year row.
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
	Label string  `json:"label,omitempty"`
	Gross float64 `json:"gross"`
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
}

// TournamentResult is a past tournament scorecard summary (addresses omitted).
type TournamentResult struct {
	ID     string           `json:"id"`
	Name   string           `json:"name,omitempty"`
	Date   string           `json:"date,omitempty"`
	Course string           `json:"course,omitempty"`
	Rounds []RoundScorecard `json:"rounds,omitempty"`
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
	Rank     string `json:"rank,omitempty"`
	Name     string `json:"name"`
	Points   string `json:"points,omitempty"`
	Location string `json:"location,omitempty"`
	Region   string `json:"region,omitempty"`
	Division string `json:"division,omitempty"`
	Flight   string `json:"flight,omitempty"`
}

// MemberMatch is a short lookup_member hit.
type MemberMatch struct {
	Name     string `json:"name"`
	Handicap string `json:"handicap,omitempty"`
	Flight   string `json:"flight,omitempty"`
}
