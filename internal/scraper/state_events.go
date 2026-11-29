package scraper

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var (
	stateEventPattern        = regexp.MustCompile(`^([A-Z]{2})\s*-\s*(.+?)\s*-\s*(.+)$`)
	stateEventPatternNoCity  = regexp.MustCompile(`^([A-Z]{2})\s*-\s*(.+)$`)
	bracketedDatePattern     = regexp.MustCompile(`^\[(.*?)\]$`)
	dateEventPattern         = regexp.MustCompile(`^\[(.*?)\]\s+([A-Z]{2})\s*-\s*(.+?)\s*-\s*(.+)$`)
	dateEventPatternNoCity   = regexp.MustCompile(`^\[(.*?)\]\s+([A-Z]{2})\s*-\s*(.+)$`)
	stateChampionshipPattern = regexp.MustCompile(`^(20\d{2})\s+([A-Z]{2})\s+State Championship$`)
	monthPattern             = regexp.MustCompile(`^(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)$`)
	dayPattern               = regexp.MustCompile(`^\d{1,2}$`)
	yearPattern              = regexp.MustCompile(`^20\d{2}$`)
	dateInTitleDot           = regexp.MustCompile(`\d{1,2}\.\d{1,2}\.\d{2,4}`)
	dateInTitleMonth         = regexp.MustCompile(`(?i)(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+\d{1,2}`)
	dateInTitleSlash         = regexp.MustCompile(`\d{1,2}/\d{1,2}/\d{2,4}`)
)

// ParseStateEvents extracts state events from HTML.
func ParseStateEvents(r io.Reader, sourceURL string) ([]*Event, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	events := make([]*Event, 0)
	allText := doc.Text()
	lines := strings.Split(allText, "\n")

	var currentDate string
	var recentMonth, recentDay string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if monthPattern.MatchString(line) {
			recentMonth = line
			recentDay = ""
			continue
		}
		if recentMonth != "" && dayPattern.MatchString(line) {
			recentDay = line
			continue
		}
		if recentMonth != "" && recentDay != "" && yearPattern.MatchString(line) {
			currentDate = fmt.Sprintf("%s %s %s", recentMonth, recentDay, line)
			continue
		}

		if matches := dateEventPattern.FindStringSubmatch(line); matches != nil {
			events = append(events, newEventWithDatePrefix(
				matches[2], strings.TrimSpace(matches[3]), strings.TrimSpace(matches[1]),
				strings.TrimSpace(matches[4]), line, matches[1], sourceURL,
			))
			continue
		}
		if matches := dateEventPatternNoCity.FindStringSubmatch(line); matches != nil {
			title := strings.TrimSpace(matches[3])
			if isInvalidStandaloneTitle(title) {
				continue
			}
			events = append(events, newEventWithDatePrefix(
				matches[2], title, strings.TrimSpace(matches[1]), "", line, matches[1], sourceURL,
			))
			continue
		}
		if matches := bracketedDatePattern.FindStringSubmatch(line); matches != nil {
			currentDate = strings.TrimSpace(matches[1])
			continue
		}
		if matches := stateChampionshipPattern.FindStringSubmatch(line); matches != nil {
			events = append(events, NewEvent(
				matches[2], line, resolveEventDate(currentDate, line), "", line, sourceURL,
			))
			currentDate = ""
			continue
		}
		if matches := stateEventPattern.FindStringSubmatch(line); matches != nil {
			title := strings.TrimSpace(matches[2])
			events = append(events, NewEvent(
				matches[1], title, resolveEventDate(currentDate, title),
				strings.TrimSpace(matches[3]), line, sourceURL,
			))
			currentDate = ""
			continue
		}
		if matches := stateEventPatternNoCity.FindStringSubmatch(line); matches != nil {
			title := strings.TrimSpace(matches[2])
			if isInvalidStandaloneTitle(title) {
				continue
			}
			events = append(events, NewEvent(
				matches[1], title, resolveEventDate(currentDate, title), "", line, sourceURL,
			))
			currentDate = ""
		}
	}

	seen := make(map[string]bool)
	unique := make([]*Event, 0, len(events))
	for _, evt := range events {
		if !seen[evt.ID] {
			seen[evt.ID] = true
			unique = append(unique, evt)
		}
	}
	return unique, nil
}

func newEventWithDatePrefix(state, title, dateText, city, rawLine, datePrefix, sourceURL string) *Event {
	raw := strings.TrimSpace(strings.TrimPrefix(rawLine, "["+datePrefix+"]"))
	return NewEvent(state, title, dateText, city, raw, sourceURL)
}

func isInvalidStandaloneTitle(title string) bool {
	return strings.Contains(title, "http") || len(title) < 5
}

func resolveEventDate(currentDate, title string) string {
	if currentDate != "" {
		return currentDate
	}
	return extractDate(title)
}

func extractDate(title string) string {
	if match := dateInTitleDot.FindString(title); match != "" {
		return match
	}
	if match := dateInTitleMonth.FindString(title); match != "" {
		return match
	}
	if match := dateInTitleSlash.FindString(title); match != "" {
		return match
	}
	return ""
}

// MarkDuplicates marks cross-state duplicates via AlsoIn on the primary event.
func MarkDuplicates(events []*Event) []*Event {
	dupIndex := make(map[string][]*Event)
	for _, evt := range events {
		key := GenerateDuplicationKey(evt.Title, evt.DateText)
		dupIndex[key] = append(dupIndex[key], evt)
	}

	deduped := make([]*Event, 0)
	seen := make(map[string]bool)

	for _, evtList := range dupIndex {
		if len(evtList) <= 1 {
			deduped = append(deduped, evtList[0])
			continue
		}
		sort.Slice(evtList, func(i, j int) bool {
			return evtList[i].State < evtList[j].State
		})
		primary := evtList[0]
		others := make([]string, 0, len(evtList)-1)
		for _, evt := range evtList[1:] {
			others = append(others, evt.State)
			seen[evt.ID] = true
		}
		primary.AlsoIn = others
		deduped = append(deduped, primary)
	}

	out := make([]*Event, 0, len(deduped))
	for _, evt := range deduped {
		if !seen[evt.ID] {
			out = append(out, evt)
		}
	}
	return out
}

// FilterEvents applies optional state/city/course/date filters and returns
// events sorted by date (undated events last), then state and title.
func FilterEvents(events []*Event, state, city, course, dateFrom, dateTo string) []*Event {
	state = strings.ToUpper(strings.TrimSpace(state))
	city = strings.ToLower(strings.TrimSpace(city))
	course = strings.ToLower(strings.TrimSpace(course))
	out := make([]*Event, 0, len(events))
	for _, evt := range events {
		if evt.Date == "" {
			evt.Date = ISODate(evt.DateText)
		}
		if state != "" && state != "ALL" && evt.State != state {
			continue
		}
		if city != "" && !strings.Contains(strings.ToLower(evt.City), city) {
			continue
		}
		if course != "" && !strings.Contains(strings.ToLower(evt.Title), course) {
			continue
		}
		if dateFrom != "" && evt.Date != "" && evt.Date < dateFrom {
			continue
		}
		if dateTo != "" && evt.Date != "" && evt.Date > dateTo {
			continue
		}
		out = append(out, evt)
	}
	SortEventsByDate(out)
	return out
}

// SortEventsByDate sorts events by ISO date (undated last), then state, title.
func SortEventsByDate(events []*Event) {
	sort.SliceStable(events, func(i, j int) bool {
		a, b := events[i], events[j]
		da, db := a.Date, b.Date
		if da == "" {
			da = ISODate(a.DateText)
		}
		if db == "" {
			db = ISODate(b.DateText)
		}
		if da != db {
			if da == "" {
				return false
			}
			if db == "" {
				return true
			}
			return da < db
		}
		if a.State != b.State {
			return a.State < b.State
		}
		return a.Title < b.Title
	})
}

var isoDateLayouts = []string{
	"Jan 2 2006", "Jan 02 2006", "Jan 2, 2006", "Jan 02, 2006", "January 2 2006", "January 2, 2006",
	"2006-01-02", "1/2/2006", "01/02/2006", "1/2/06", "1.2.06", "1.2.2006",
}

// ISODate converts the date formats seen on vgagolf.org to YYYY-MM-DD.
// Dates without a year return "".
func ISODate(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return ""
	}
	for _, layout := range isoDateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return ""
}

// SearchEvents ranks events by simple substring relevance.
func SearchEvents(events []*Event, query string, state, dateFrom, dateTo string) []*Event {
	q := strings.ToLower(strings.TrimSpace(query))
	filtered := FilterEvents(events, state, "", "", dateFrom, dateTo)
	if q == "" {
		return filtered
	}
	type scored struct {
		evt   *Event
		score int
	}
	var hits []scored
	for _, evt := range filtered {
		score := 0
		fields := []string{evt.Title, evt.City, evt.State, evt.Raw, evt.DateText}
		for _, f := range fields {
			lf := strings.ToLower(f)
			if lf == q {
				score += 10
			} else if strings.Contains(lf, q) {
				score += 3
			}
		}
		if score > 0 {
			hits = append(hits, scored{evt, score})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].evt.State < hits[j].evt.State
	})
	out := make([]*Event, len(hits))
	for i, h := range hits {
		out[i] = h.evt
	}
	return out
}

// FindEvent returns an event by id or stable key.
func FindEvent(events []*Event, idOrKey string) *Event {
	idOrKey = strings.TrimSpace(idOrKey)
	for _, evt := range events {
		if evt.ID == idOrKey || evt.StableKey == idOrKey {
			return evt
		}
	}
	return nil
}
