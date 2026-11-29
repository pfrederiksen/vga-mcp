package scraper

import (
	"crypto/sha1" // #nosec G505 - non-cryptographic event IDs
	"fmt"
	"strings"
	"time"
)

// ErrNoEvents indicates a successful fetch that parsed zero recognizable events.
var ErrNoEvents = fmt.Errorf("no recognizable events found")

const (
	StateEventsURL      = "https://vgagolf.org/state-events/"
	NationalEventsURL   = "https://vgagolf.org/national-events/"
	LeadersURL          = "https://vgagolf.org/leaders/"
	ChaptersURL         = "https://vgagolf.org/chapters/"
	NationalsResultsURL = "https://vgagolf.org/2025-nationals-final/"

	EventsTTL = 20 * time.Minute
	StaticTTL = 24 * time.Hour
	CourseTTL = 30 * 24 * time.Hour
)

// Event is a public VGA state event.
type Event struct {
	ID        string   `json:"id"`
	StableKey string   `json:"stable_key"`
	State     string   `json:"state"`
	Title     string   `json:"title"`
	DateText  string   `json:"date_text"`
	Date      string   `json:"date,omitempty"` // YYYY-MM-DD when DateText has a full date
	City      string   `json:"city,omitempty"`
	Raw       string   `json:"raw"`
	SourceURL string   `json:"source_url"`
	AlsoIn    []string `json:"also_in,omitempty"`
}

// NationalEvent is a public national championship listing.
type NationalEvent struct {
	Name    string `json:"name"`
	Date    string `json:"date"`
	Venue   string `json:"venue"`
	Address string `json:"address,omitempty"`
	Series  string `json:"series"`
}

// Leader is a publicly listed VGA leader/staff/region contact.
type Leader struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Type   string `json:"type"` // board, staff, region, state
	Email  string `json:"email,omitempty"`
	State  string `json:"state,omitempty"`
	Region string `json:"region,omitempty"`
}

// Chapter is a published chapter/region listing.
type Chapter struct {
	State     string `json:"state"`
	StateCode string `json:"state_code,omitempty"`
	Name      string `json:"name,omitempty"`
	Director  string `json:"director,omitempty"`
	Email     string `json:"email,omitempty"`
	Role      string `json:"role,omitempty"`
}

// NationalsResultRow is one player row from a public nationals results page.
type NationalsResultRow struct {
	Position string `json:"position"`
	Player   string `json:"player"`
	ToPar    string `json:"to_par,omitempty"`
	R1       string `json:"r1,omitempty"`
	R2       string `json:"r2,omitempty"`
	Total    string `json:"total,omitempty"`
	Flight   string `json:"flight,omitempty"`
	Division string `json:"division,omitempty"`
}

// NationalsResults is a published championship results page summary.
type NationalsResults struct {
	Year    int               `json:"year"`
	Title   string            `json:"title"`
	URL     string            `json:"url"`
	Flights []NationalsFlight `json:"flights"`
}

// NationalsFlight groups result rows under a flight/division heading.
type NationalsFlight struct {
	Name string               `json:"name"`
	Rows []NationalsResultRow `json:"rows"`
}

// GenerateID creates a deterministic ID from state + raw line.
func GenerateID(state, raw string) string {
	h := sha1.New() // #nosec G401
	h.Write([]byte(state + "|" + raw))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// GenerateStableKey creates a stable key from state + normalized title.
func GenerateStableKey(state, title string) string {
	normalized := strings.ToLower(strings.TrimSpace(title))
	h := sha1.New() // #nosec G401
	h.Write([]byte(state + "|" + normalized))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// NewEvent constructs an Event with deterministic IDs.
func NewEvent(state, title, dateText, city, raw, sourceURL string) *Event {
	return &Event{
		ID:        GenerateID(state, raw),
		StableKey: GenerateStableKey(state, title),
		State:     state,
		Title:     title,
		DateText:  dateText,
		Date:      ISODate(dateText),
		City:      city,
		Raw:       raw,
		SourceURL: sourceURL,
		AlsoIn:    []string{},
	}
}

// NormalizeCourseTitle normalizes a course title for cross-state dedup.
func NormalizeCourseTitle(title string) string {
	normalized := strings.ToLower(strings.TrimSpace(title))
	normalized = strings.Join(strings.Fields(normalized), " ")
	replacements := map[string]string{
		" golf club":    "",
		" golf course":  "",
		" country club": "",
		" cc":           "",
		" gc":           "",
		"the ":          "",
	}
	for old, neu := range replacements {
		normalized = strings.ReplaceAll(normalized, old, neu)
	}
	return normalized
}

// GenerateDuplicationKey builds a key for detecting cross-state duplicates.
func GenerateDuplicationKey(title, dateText string) string {
	return fmt.Sprintf("%s|%s", NormalizeCourseTitle(title), dateText)
}
