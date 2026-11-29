package validate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxQueryLen       = 200
	MaxPageSize       = 100
	MaxLookupPageSize = 25
	MinYear           = 2000
	MaxYear           = 2100
)

var (
	stateCodeRe      = regexp.MustCompile(`(?i)^[A-Z]{2}$`)
	dateRe           = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	numericIDRe      = regexp.MustCompile(`^\d{1,25}$`)
	hexKeyRe         = regexp.MustCompile(`(?i)^[a-f0-9]{8,64}$`)
	leaderboardKinds = map[string]struct{}{
		"rankings": {},
		"afc":      {},
		"liberty":  {},
	}
)

// StateCode validates a two-letter state code or "all".
func StateCode(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("state is required")
	}
	if strings.EqualFold(s, "all") {
		return "all", nil
	}
	if !stateCodeRe.MatchString(s) {
		return "", fmt.Errorf("state must be a two-letter code or 'all'")
	}
	return strings.ToUpper(s), nil
}

// OptionalState validates an optional state code (empty allowed).
func OptionalState(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	return StateCode(s)
}

// DateYYYYMMDD validates an optional YYYY-MM-DD date.
func DateYYYYMMDD(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if !dateRe.MatchString(s) {
		return "", fmt.Errorf("date must be YYYY-MM-DD")
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return "", fmt.Errorf("invalid date")
	}
	return s, nil
}

// Year validates an optional year in [MinYear, MaxYear]. Zero means unset.
func Year(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	y, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("year must be an integer")
	}
	if y < MinYear || y > MaxYear {
		return 0, fmt.Errorf("year must be between %d and %d", MinYear, MaxYear)
	}
	return y, nil
}

// YearString validates and returns a year string (or empty).
func YearString(s string) (string, error) {
	y, err := Year(s)
	if err != nil {
		return "", err
	}
	if y == 0 {
		return "", nil
	}
	return strconv.Itoa(y), nil
}

// Page bounds a 1-based page number.
func Page(s string, def int) (int, error) {
	if strings.TrimSpace(s) == "" {
		if def <= 0 {
			def = 1
		}
		return def, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("page must be a positive integer")
	}
	if n > 10000 {
		return 0, fmt.Errorf("page is too large")
	}
	return n, nil
}

// PageSize bounds page size to [1, max].
func PageSize(s string, def, max int) (int, error) {
	if max <= 0 {
		max = MaxPageSize
	}
	if strings.TrimSpace(s) == "" {
		if def <= 0 {
			def = 25
		}
		if def > max {
			def = max
		}
		return def, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("page_size must be a positive integer")
	}
	if n > max {
		return 0, fmt.Errorf("page_size must be at most %d", max)
	}
	return n, nil
}

// Query validates a search query length.
func Query(s string, required bool) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		if required {
			return "", fmt.Errorf("query is required")
		}
		return "", nil
	}
	if utf8.RuneCountInString(s) > MaxQueryLen {
		return "", fmt.Errorf("query must be at most %d characters", MaxQueryLen)
	}
	return s, nil
}

// TournamentID requires a numeric tournament id.
func TournamentID(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("tournament_id is required")
	}
	if !numericIDRe.MatchString(s) {
		return "", fmt.Errorf("tournament_id must be numeric")
	}
	return s, nil
}

// LeaderboardKind validates rankings|afc|liberty.
func LeaderboardKind(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", fmt.Errorf("kind is required")
	}
	if _, ok := leaderboardKinds[s]; !ok {
		return "", fmt.Errorf("kind must be one of: rankings, afc, liberty")
	}
	return s, nil
}

// EventIDOrKey validates an event id or stable key (hex) or returns a bounded string.
func EventIDOrKey(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("id is required")
	}
	if utf8.RuneCountInString(s) > 128 {
		return "", fmt.Errorf("id is too long")
	}
	// Prefer hex keys; allow other short opaque ids used by fixtures/tests.
	if hexKeyRe.MatchString(s) {
		return strings.ToLower(s), nil
	}
	if regexp.MustCompile(`^[A-Za-z0-9_-]{4,128}$`).MatchString(s) {
		return s, nil
	}
	return "", fmt.Errorf("id must be a hex key or alphanumeric identifier")
}

// BoundedString trims and caps length for optional free-text filters.
func BoundedString(s string, max int) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if max <= 0 {
		max = MaxQueryLen
	}
	if utf8.RuneCountInString(s) > max {
		return "", fmt.Errorf("value must be at most %d characters", max)
	}
	return s, nil
}
