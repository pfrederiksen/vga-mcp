package portal

import (
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// LeaderboardFilter filters standings rows.
type LeaderboardFilter struct {
	Location string
	Region   string
	Division string
	Flight   string
	Page     int
	PageSize int
}

// ParseLeaderboard parses the member rankings table (/app/member-leaderboards)
// and the AFC / Liberty Cup card layouts, then filters and pages the rows.
// Member profile ids are dropped.
func ParseLeaderboard(r io.Reader, f LeaderboardFilter) ([]LeaderboardRow, int, error) {
	all, err := ParseLeaderboardAll(r)
	if err != nil {
		return nil, 0, err
	}
	rows, total := FilterLeaderboard(all, f)
	return rows, total, nil
}

// ParseLeaderboardAll parses every standings row without filtering.
func ParseLeaderboardAll(r io.Reader) ([]LeaderboardRow, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	rows := []LeaderboardRow{}
	add := func(row LeaderboardRow) {
		if len(rows) < maxLeaderboardRows {
			rows = append(rows, row)
		}
	}
	if doc.Find(".afc_category_box").Length() > 0 {
		parseBranchCards(doc, add)
	} else {
		parseRankingTables(doc, add)
	}
	return rows, nil
}

// maxLeaderboardRows bounds the national rankings table (about 6k rows today).
const maxLeaderboardRows = 20000

// FilterLeaderboard applies filters and paging to parsed rows.
func FilterLeaderboard(all []LeaderboardRow, f LeaderboardFilter) ([]LeaderboardRow, int) {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = 50
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
	rows := make([]LeaderboardRow, 0, 64)
	for _, row := range all {
		if matchLeaderboardFilter(row, f) {
			rows = append(rows, row)
		}
	}
	total := len(rows)
	start := (f.Page - 1) * f.PageSize
	if start >= total {
		return []LeaderboardRow{}, total
	}
	end := start + f.PageSize
	if end > total {
		end = total
	}
	return rows[start:end], total
}

func matchLeaderboardFilter(row LeaderboardRow, f LeaderboardFilter) bool {
	if f.Location != "" && !strings.Contains(strings.ToLower(row.Location), strings.ToLower(f.Location)) {
		return false
	}
	if f.Region != "" && !strings.Contains(strings.ToLower(row.Region), strings.ToLower(f.Region)) {
		return false
	}
	if f.Division != "" && !strings.EqualFold(row.Division, f.Division) {
		return false
	}
	if f.Flight != "" && !flightMatches(row.Flight, f.Flight) {
		return false
	}
	return true
}

// parseRankingTables handles tables whose header row may use <td> cells.
// Real portal columns: First Name, Last Name, State, Region, Branch, Flight,
// Referrals, Points, State (rank), Regional (rank), National (rank), Stats.
func parseRankingTables(doc *goquery.Document, add func(LeaderboardRow)) {
	doc.Find("table").Each(func(_ int, table *goquery.Selection) {
		headers := lowerHeaders(table)
		if !containsAny(headers, "point") {
			return
		}
		bodyRows(table).Each(func(_ int, tr *goquery.Selection) {
			cells := cellTexts(tr)
			if len(cells) < 2 {
				return
			}
			add(mapRankingRow(headers, cells))
		})
	})
}

func mapRankingRow(headers, cells []string) LeaderboardRow {
	row := LeaderboardRow{}
	var first, last string
	seenPoints := false
	for i, h := range headers {
		if i >= len(cells) {
			break
		}
		c := cells[i]
		switch {
		case h == "first name":
			first = c
		case h == "last name":
			last = c
		case h == "name" || h == "player":
			row.Name = c
		case h == "rank" || h == "pos" || h == "position":
			row.Rank = c
		case strings.Contains(h, "point"):
			row.Points = c
			seenPoints = true
		case h == "state" && !seenPoints:
			row.Location = c
		case (h == "location" || h == "city") && !seenPoints:
			row.Location = c
		case h == "state" && seenPoints:
			row.StateRank = c
		case h == "region" && !seenPoints:
			row.Region = c
		case h == "regional" || (h == "region" && seenPoints):
			row.RegionalRank = c
		case h == "national":
			row.NationalRank = c
		case h == "branch" || h == "division":
			row.Division = c
		case h == "flight":
			row.Flight = c
		}
	}
	if row.Name == "" {
		row.Name = strings.TrimSpace(first + " " + last)
	}
	if row.Rank == "" {
		row.Rank = row.NationalRank
	}
	return row
}

// parseBranchCards handles AFC and Liberty Cup pages: one column per branch
// (class "col Army"), optional region boxes with a <label>, and member rows
// with .name, .points and (Liberty) .points2.
func parseBranchCards(doc *goquery.Document, add func(LeaderboardRow)) {
	doc.Find(".afc_category_box").Each(func(_ int, box *goquery.Selection) {
		branch := branchFromClass(box.Parent())
		box.Find(".resion_box").Each(func(_ int, rb *goquery.Selection) {
			region := collapse(rb.Find("label").First().Text())
			rank := 0
			rb.Find(".member").Each(func(_ int, m *goquery.Selection) {
				rank++
				pts := m.Find(".points").First()
				row := LeaderboardRow{
					Rank:     itoa(rank),
					Name:     collapse(m.Find(".name").First().Text()),
					Points:   ownText(pts),
					Points2:  collapse(m.Find(".points2").First().Text()),
					Region:   region,
					Division: branch,
				}
				if row.Points == "" {
					row.Points = collapse(pts.Text())
				}
				if row.Name == "" {
					return
				}
				add(row)
			})
		})
	})
}

func branchFromClass(s *goquery.Selection) string {
	class, _ := s.Attr("class")
	fields := strings.Fields(class)
	var keep []string
	for _, f := range fields {
		if f == "col" || strings.HasPrefix(f, "col-") {
			continue
		}
		keep = append(keep, f)
	}
	return strings.Join(keep, " ")
}

// LeaderboardPath returns the member portal path for a leaderboard kind.
// year must be empty or a validated 4-digit year.
func LeaderboardPath(kind, year string) string {
	y := ""
	if len(year) == 4 {
		y = year
		for _, r := range year {
			if r < '0' || r > '9' {
				y = ""
				break
			}
		}
	}
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "afc":
		if y != "" {
			return "/app/afc-leaderboards-" + y
		}
		return "/app/afc-leaderboards"
	case "liberty":
		if y != "" {
			return "/app/liberty-cup-standings-" + y
		}
		return "/app/liberty-cup-standings"
	default:
		if y != "" {
			return "/app/member-leaderboards-" + y
		}
		return "/app/member-leaderboards"
	}
}

// flightMatches accepts an exact flight ("Senior B"), its letter ("B"), or
// the portal's "Senior B Flight" spelling.
func flightMatches(have, want string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(have), " Flight"))
	w := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(want), " Flight"))
	h = strings.TrimSuffix(h, " flight")
	w = strings.TrimSuffix(w, " flight")
	return h == w || strings.HasSuffix(h, " "+w)
}
