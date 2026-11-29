package portal

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var (
	// jsArrayVar matches `var text12 = [{...},{...}];` style chart data.
	jsArrayVar = regexp.MustCompile(`(?s)var\s+([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(\[\s*\{.*?\}\s*\])\s*;`)
	// jsSeries matches `name: "H.I", data: text12` inside an ApexCharts series.
	jsSeries   = regexp.MustCompile(`(?s)name\s*:\s*["']([^"']+)["']\s*,\s*data\s*:\s*([A-Za-z_][A-Za-z0-9_]*)`)
	yearPrefix = regexp.MustCompile(`^(\d{4})\b`)
	mdyDash    = regexp.MustCompile(`^(\d{1,2})-(\d{1,2})-(\d{4})$`)
)

// ParseProfileSummary extracts the Player Information block. Member ID,
// join date and gender are intentionally skipped.
func ParseProfileSummary(r io.Reader) (*ProfileSummary, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	p := &ProfileSummary{}
	block := doc.Find(".profile-info-detail").First()
	if block.Length() == 0 {
		return p, nil
	}
	p.Name = collapse(block.Find("h1").First().Text())
	block.Find("li").Each(func(_ int, li *goquery.Selection) {
		label := strings.ToLower(strings.TrimSuffix(collapse(li.Find("span").First().Text()), ":"))
		value := ownText(li)
		switch label {
		case "tour":
			p.Tour = value
		case "region":
			p.Region = value
		case "handicap":
			p.Handicap = value
		case "flight":
			p.Flight = value
		case "cap base":
			p.CapBase = value
		}
	})
	return p, nil
}

// ParseStats extracts the Stats block and the Awards text.
func ParseStats(r io.Reader) (*Stats, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	s := &Stats{}
	doc.Find(".stat-block li").Each(func(_ int, li *goquery.Selection) {
		label := strings.ToLower(ownText(li))
		value := collapse(li.Find("span").First().Text())
		switch strings.TrimSuffix(label, ":") {
		case "best round":
			s.BestRound = value
		case "average score":
			s.AverageScore = value
		case "season events":
			s.SeasonEvents = value
		case "total events":
			s.TotalEvents = value
		}
	})
	awards := doc.Find(".awardSec .badge-col, .badge-col").First()
	if awards.Length() > 0 {
		var names []string
		awards.Find("figure").Each(func(_ int, f *goquery.Selection) {
			n := collapse(f.Text())
			if n == "" {
				n, _ = f.Find("img").Attr("alt")
				if n == "" {
					n, _ = f.Find("img").Attr("title")
				}
			}
			if n = strings.TrimSpace(n); n != "" {
				names = append(names, n)
			}
		})
		if len(names) > 0 {
			s.Awards = strings.Join(names, ", ")
		} else {
			s.Awards = collapse(awards.Text())
		}
	}
	return s, nil
}

// ParseRankings extracts the Rankings block: one row per season with AFC,
// State, Region and National ranks plus that season's points.
func ParseRankings(r io.Reader, year string) ([]Ranking, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	out := []Ranking{}
	doc.Find(".points-block .ranking-row").Each(func(_ int, row *goquery.Selection) {
		left := row.Find(".ranking-left-layout").First()
		y := ""
		if m := yearPrefix.FindStringSubmatch(collapse(left.Find("h5").First().Text())); m != nil {
			y = m[1]
		}
		if year != "" && y != year {
			return
		}
		points := ""
		row.Find(".ranking-right-layout dd, .ranking-right-layout li").EachWithBreak(func(_ int, s *goquery.Selection) bool {
			if strings.Contains(strings.ToLower(ownText(s)), "point") {
				points = collapse(s.Find("span").First().Text())
				return false
			}
			return true
		})
		left.Find("li").Each(func(_ int, li *goquery.Selection) {
			kind := strings.TrimSuffix(ownText(li), ":")
			if kind == "" {
				return
			}
			out = append(out, Ranking{
				Year:   y,
				Kind:   kind,
				Rank:   collapse(li.Find("span").First().Text()),
				Points: points,
			})
		})
	})
	return out, nil
}

type chartPoint struct {
	X         string          `json:"x"`
	Y         json.RawMessage `json:"y"`
	EventName string          `json:"eventname"`
	Rating    json.RawMessage `json:"rating"`
	Slope     json.RawMessage `json:"slope"`
	Diff      json.RawMessage `json:"diff"`
}

// chartSeries maps ApexCharts series names (e.g. "H.I", "Recent Scores")
// to their parsed data arrays.
func chartSeries(html string) map[string][]chartPoint {
	vars := map[string]string{}
	for _, m := range jsArrayVar.FindAllStringSubmatch(html, -1) {
		vars[m[1]] = m[2]
	}
	out := map[string][]chartPoint{}
	for _, m := range jsSeries.FindAllStringSubmatch(html, -1) {
		raw, ok := vars[m[2]]
		if !ok {
			continue
		}
		var pts []chartPoint
		if err := json.Unmarshal([]byte(raw), &pts); err != nil {
			continue
		}
		out[strings.ToLower(strings.TrimSpace(m[1]))] = pts
	}
	return out
}

// ParseHandicapHistory extracts the handicap index ("H.I") chart series.
func ParseHandicapHistory(r io.Reader) ([]HandicapPoint, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	series := chartSeries(string(body))
	pts := series["h.i"]
	if pts == nil {
		for k, v := range series {
			if strings.Contains(k, "handicap") || strings.Contains(k, "index") {
				pts = v
				break
			}
		}
	}
	out := make([]HandicapPoint, 0, len(pts))
	for _, p := range pts {
		v, ok := rawNumber(p.Y)
		if !ok {
			continue
		}
		out = append(out, HandicapPoint{Date: isoFromMDY(p.X), Value: v})
	}
	if len(out) == 0 {
		// Fallback: the "12 Month History" modal table (Date, Handicap).
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
		if err == nil {
			doc.Find("#LowIndexList table tr").Each(func(_ int, tr *goquery.Selection) {
				c := cellTexts(tr)
				if len(c) < 2 {
					return
				}
				if v, err := strconv.ParseFloat(c[1], 64); err == nil {
					out = append(out, HandicapPoint{Date: isoFromMDY(c[0]), Value: v})
				}
			})
		}
	}
	return out, nil
}

// ParseRecentScores extracts the "Recent Scores" chart series.
func ParseRecentScores(r io.Reader) ([]ScorePoint, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	series := chartSeries(string(body))
	pts := series["recent scores"]
	out := make([]ScorePoint, 0, len(pts))
	for _, p := range pts {
		v, ok := rawNumber(p.Y)
		if !ok {
			continue
		}
		out = append(out, ScorePoint{
			Date:   isoFromMDY(p.X),
			Course: strings.TrimSpace(p.EventName),
			Gross:  v,
			Rating: rawString(p.Rating),
			Slope:  rawString(p.Slope),
			Diff:   rawString(p.Diff),
		})
	}
	return out, nil
}

// ParseUpcomingEvents extracts the Upcoming Events block.
func ParseUpcomingEvents(r io.Reader) ([]UpcomingEvent, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	out := []UpcomingEvent{}
	doc.Find(".upcoming-events li").Each(func(_ int, li *goquery.Selection) {
		text := collapse(li.Text())
		if text == "" || strings.Contains(strings.ToLower(text), "no results meet") {
			return
		}
		ev := UpcomingEvent{}
		a := li.Find("a").First()
		if a.Length() > 0 {
			ev.Name = collapse(a.Text())
			if href, ok := a.Attr("href"); ok {
				ev.URL = portalLink(href)
			}
		}
		if ev.Name == "" {
			ev.Name = text
		}
		li.Find("span, small, .date").EachWithBreak(func(_ int, s *goquery.Selection) bool {
			t := collapse(s.Text())
			if t != "" && t != ev.Name {
				ev.Date = isoFromMDY(t)
				return false
			}
			return true
		})
		if t := parseTitle(ev.Name); t.city != "" {
			ev.Venue = t.city
		}
		out = append(out, ev)
	})
	return out, nil
}

// portalLink returns href as an absolute https://vgagolf.org/app/... URL with
// query and fragment removed, or "" for anything else (third-party or
// single-sign-on links are never returned).
func portalLink(href string) string {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return ""
	}
	if u.Host == "" && u.Scheme == "" {
		u.Scheme, u.Host = "https", "vgagolf.org"
	}
	if u.Scheme != "https" || !strings.EqualFold(u.Host, "vgagolf.org") || u.User != nil || !strings.HasPrefix(u.Path, "/app/") {
		return ""
	}
	return "https://vgagolf.org" + u.EscapedPath()
}

// ownText returns an element's direct text nodes, excluding child elements.
func ownText(s *goquery.Selection) string {
	var b strings.Builder
	s.Contents().Each(func(_ int, c *goquery.Selection) {
		if goquery.NodeName(c) == "#text" {
			b.WriteString(c.Text())
			b.WriteString(" ")
		}
	})
	return collapse(b.String())
}

func rawNumber(m json.RawMessage) (float64, bool) {
	s := rawString(m)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func rawString(m json.RawMessage) string {
	if len(m) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(m, &s); err == nil {
		return strings.TrimSpace(s)
	}
	var f json.Number
	if err := json.Unmarshal(m, &f); err == nil {
		return f.String()
	}
	return ""
}

// isoFromMDY converts MM-DD-YYYY to YYYY-MM-DD; other input is returned trimmed.
func isoFromMDY(s string) string {
	s = strings.TrimSpace(s)
	if m := mdyDash.FindStringSubmatch(s); m != nil {
		mo, _ := strconv.Atoi(m[1])
		d, _ := strconv.Atoi(m[2])
		return fmt.Sprintf("%s-%02d-%02d", m[3], mo, d)
	}
	return s
}

func firstText(doc *goquery.Document, sel string) string {
	return collapse(doc.Find(sel).First().Text())
}

func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// lowerHeaders returns lowercased header labels from a table's first header
// row. Some portal tables use <td> in <thead>, so both are accepted.
func lowerHeaders(table *goquery.Selection) []string {
	var h []string
	row := table.Find("thead tr").First()
	if row.Length() == 0 {
		row = table.Find("tr").First()
	}
	row.Find("th, td").Each(func(_ int, s *goquery.Selection) {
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

const maxParsedRows = 5000

func cellTexts(tr *goquery.Selection) []string {
	var cells []string
	tr.Find("td").Each(func(_ int, td *goquery.Selection) {
		cells = append(cells, collapse(td.Text()))
	})
	return cells
}

// bodyRows returns data rows of a table (rows outside <thead>).
func bodyRows(table *goquery.Selection) *goquery.Selection {
	return table.Find("tr").FilterFunction(func(_ int, tr *goquery.Selection) bool {
		return tr.ParentsFiltered("thead").Length() == 0 && tr.Find("th").Length() == 0
	})
}
