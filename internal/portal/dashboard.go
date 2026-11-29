package portal

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var (
	labelValuePattern = regexp.MustCompile(`(?i)(handicap|flight|region|state|best\s*round|average\s*score|season\s*events|total\s*events|awards)\s*[:\-]?\s*([^\n<]+)`)
	jsNumberArray     = regexp.MustCompile(`(?is)(handicap|index|scores?|gross)[^;]{0,80}?\[([0-9.,\s\-]+)\]`)
	jsLabeledSeries   = regexp.MustCompile(`(?is)data\s*:\s*\[([0-9.,\s\-]+)\]`)
	jsLabelArray      = regexp.MustCompile(`(?is)labels?\s*:\s*\[([^\]]+)\]`)
)

// ParseProfileSummary extracts dashboard profile fields (no member id).
func ParseProfileSummary(r io.Reader) (*ProfileSummary, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	text := doc.Text()
	p := &ProfileSummary{}
	p.Name = firstText(doc, ".profile-name, .user-name, h1.page-title, .card-title")
	p.Handicap = findLabeled(doc, text, "handicap")
	p.Flight = findLabeled(doc, text, "flight")
	p.Region = findLabeled(doc, text, "region")
	p.State = findLabeled(doc, text, "state")
	return p, nil
}

// ParseStats extracts dashboard stats.
func ParseStats(r io.Reader) (*Stats, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	text := doc.Text()
	s := &Stats{
		BestRound:    findLabeled(doc, text, "best round"),
		AverageScore: findLabeled(doc, text, "average score"),
		SeasonEvents: findLabeled(doc, text, "season events"),
		TotalEvents:  findLabeled(doc, text, "total events"),
		Awards:       findLabeled(doc, text, "awards"),
	}
	return s, nil
}

// ParseRankings extracts rankings-by-year style blocks.
func ParseRankings(r io.Reader, year string) ([]Ranking, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	var out []Ranking
	doc.Find("table").Each(func(_ int, table *goquery.Selection) {
		headers := lowerHeaders(table)
		if !containsAny(headers, "rank", "points", "afc", "national", "region", "state") {
			return
		}
		table.Find("tbody tr").Each(func(_ int, tr *goquery.Selection) {
			cells := cellTexts(tr)
			if len(cells) < 2 {
				return
			}
			rk := Ranking{Year: year}
			// Heuristic: kind from nearby heading or first text column
			rk.Kind = inferRankingKind(table, cells)
			rk.Rank = cells[0]
			if len(cells) > 1 {
				rk.Points = cells[len(cells)-1]
			}
			if year != "" && rk.Year == "" {
				rk.Year = year
			}
			out = append(out, rk)
		})
	})
	// Also parse definition-style ranking cards
	doc.Find(".ranking, .rank-card, [data-ranking]").Each(func(_ int, s *goquery.Selection) {
		kind := strings.TrimSpace(s.Find(".ranking-kind, .title, h5, h4").First().Text())
		rank := strings.TrimSpace(s.Find(".rank, .ranking-value").First().Text())
		points := strings.TrimSpace(s.Find(".points").First().Text())
		if kind == "" && rank == "" {
			return
		}
		out = append(out, Ranking{Year: year, Kind: kind, Rank: rank, Points: points})
	})
	if year != "" {
		filtered := make([]Ranking, 0, len(out))
		for _, rk := range out {
			if rk.Year == "" || rk.Year == year {
				rk.Year = year
				filtered = append(filtered, rk)
			}
		}
		out = filtered
	}
	return out, nil
}

// ParseHandicapHistory extracts Chart.js-style handicap series from page JS.
func ParseHandicapHistory(r io.Reader) ([]HandicapPoint, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	html := string(body)
	labels := parseJSStringArray(html, "handicap")
	values := parseJSNumberSeries(html, "handicap")
	if len(values) == 0 {
		values = parseJSNumberSeries(html, "index")
	}
	out := make([]HandicapPoint, 0, len(values))
	for i, v := range values {
		pt := HandicapPoint{Value: v}
		if i < len(labels) {
			pt.Date = labels[i]
		} else {
			pt.Date = fmt.Sprintf("%d", i+1)
		}
		out = append(out, pt)
	}
	return out, nil
}

// ParseRecentScores extracts last-N gross scores from Chart.js series.
func ParseRecentScores(r io.Reader) ([]ScorePoint, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	html := string(body)
	labels := parseJSStringArray(html, "score")
	if len(labels) == 0 {
		labels = parseJSStringArray(html, "gross")
	}
	values := parseJSNumberSeries(html, "score")
	if len(values) == 0 {
		values = parseJSNumberSeries(html, "gross")
	}
	out := make([]ScorePoint, 0, len(values))
	for i, v := range values {
		pt := ScorePoint{Gross: v}
		if i < len(labels) {
			pt.Label = labels[i]
		}
		out = append(out, pt)
	}
	if len(out) > 5 {
		out = out[len(out)-5:]
	}
	return out, nil
}

// ParseUpcomingEvents extracts upcoming events from the dashboard.
func ParseUpcomingEvents(r io.Reader) ([]UpcomingEvent, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	var out []UpcomingEvent
	doc.Find("#upcoming-events tr, .upcoming-events tr, table.upcoming tbody tr").Each(func(_ int, tr *goquery.Selection) {
		cells := cellTexts(tr)
		if len(cells) == 0 {
			return
		}
		ev := UpcomingEvent{Name: cells[0]}
		if len(cells) > 1 {
			ev.Date = cells[1]
		}
		if len(cells) > 2 {
			ev.Venue = cells[2]
		}
		out = append(out, ev)
	})
	if len(out) == 0 {
		doc.Find(".upcoming-event, .event-card").Each(func(_ int, s *goquery.Selection) {
			name := strings.TrimSpace(s.Find(".event-name, h4, h5, strong").First().Text())
			date := strings.TrimSpace(s.Find(".event-date, .date").First().Text())
			venue := strings.TrimSpace(s.Find(".event-venue, .venue").First().Text())
			if name == "" {
				return
			}
			out = append(out, UpcomingEvent{Name: name, Date: date, Venue: venue})
		})
	}
	return out, nil
}

func findLabeled(doc *goquery.Document, text, label string) string {
	// Try dt/dd or label/value pairs
	lower := strings.ToLower(label)
	var found string
	doc.Find("dt, th, .stat-label, label, .label").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if strings.Contains(strings.ToLower(s.Text()), lower) {
			n := s.Next()
			found = strings.TrimSpace(n.Text())
			if found == "" {
				found = strings.TrimSpace(s.Parent().Find(".stat-value, .value, td").First().Text())
			}
			return found == ""
		}
		return true
	})
	if found != "" {
		return collapse(found)
	}
	for _, m := range labelValuePattern.FindAllStringSubmatch(text, -1) {
		if strings.EqualFold(strings.TrimSpace(m[1]), label) ||
			strings.Contains(strings.ToLower(m[1]), lower) {
			return collapse(m[2])
		}
	}
	return ""
}

func firstText(doc *goquery.Document, sel string) string {
	return collapse(doc.Find(sel).First().Text())
}

func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func lowerHeaders(table *goquery.Selection) []string {
	var h []string
	table.Find("thead th, tr").First().Find("th").Each(func(_ int, s *goquery.Selection) {
		h = append(h, strings.ToLower(collapse(s.Text())))
	})
	return h
}

func containsAny(ss []string, needles ...string) bool {
	joined := strings.Join(ss, " ")
	for _, n := range needles {
		if strings.Contains(joined, n) {
			return true
		}
	}
	return false
}

const maxParsedRows = 2000

func cellTexts(tr *goquery.Selection) []string {
	var cells []string
	tr.Find("td").Each(func(_ int, td *goquery.Selection) {
		cells = append(cells, collapse(td.Text()))
	})
	return cells
}

func inferRankingKind(table *goquery.Selection, cells []string) string {
	heading := collapse(table.PrevAllFiltered("h1, h2, h3, h4, h5").First().Text())
	if heading != "" {
		return heading
	}
	if len(cells) > 1 {
		return cells[1]
	}
	return "ranking"
}

func parseJSNumberSeries(html, hint string) []float64 {
	lower := strings.ToLower(html)
	idx := strings.Index(lower, strings.ToLower(hint))
	search := html
	if idx >= 0 {
		end := idx + 800
		if end > len(html) {
			end = len(html)
		}
		search = html[idx:end]
	}
	m := jsLabeledSeries.FindStringSubmatch(search)
	if m == nil {
		m = jsNumberArray.FindStringSubmatch(html)
		if m == nil {
			return nil
		}
		return splitFloats(m[len(m)-1])
	}
	return splitFloats(m[1])
}

func parseJSStringArray(html, hint string) []string {
	lower := strings.ToLower(html)
	idx := strings.Index(lower, strings.ToLower(hint))
	search := html
	if idx >= 0 {
		end := idx + 800
		if end > len(html) {
			end = len(html)
		}
		search = html[idx:end]
	}
	m := jsLabelArray.FindStringSubmatch(search)
	if m == nil {
		m = jsLabelArray.FindStringSubmatch(html)
		if m == nil {
			return nil
		}
	}
	raw := m[1]
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Trim(p, `"'`)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitFloats(s string) []float64 {
	parts := strings.Split(s, ",")
	out := make([]float64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.ParseFloat(p, 64)
		if err != nil {
			continue
		}
		out = append(out, v)
	}
	return out
}
