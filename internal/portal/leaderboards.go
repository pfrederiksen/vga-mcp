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

// ParseLeaderboard parses rankings/AFC/Liberty standings HTML tables.
func ParseLeaderboard(r io.Reader, f LeaderboardFilter) ([]LeaderboardRow, int, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, 0, err
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = 50
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}

	var rows []LeaderboardRow
	doc.Find("table").Each(func(_ int, table *goquery.Selection) {
		headers := lowerHeaders(table)
		table.Find("tbody tr").Each(func(_ int, tr *goquery.Selection) {
			if len(rows) >= maxParsedRows {
				return
			}
			cells := cellTexts(tr)
			if len(cells) < 2 {
				return
			}
			row := LeaderboardRow{}
			if len(headers) > 0 {
				for i, h := range headers {
					if i >= len(cells) {
						break
					}
					switch {
					case strings.Contains(h, "rank") || strings.Contains(h, "pos"):
						row.Rank = cells[i]
					case strings.Contains(h, "name") || strings.Contains(h, "player"):
						row.Name = cells[i]
					case strings.Contains(h, "point"):
						row.Points = cells[i]
					case strings.Contains(h, "location") || strings.Contains(h, "city"):
						row.Location = cells[i]
					case strings.Contains(h, "region"):
						row.Region = cells[i]
					case strings.Contains(h, "division"):
						row.Division = cells[i]
					case strings.Contains(h, "flight"):
						row.Flight = cells[i]
					}
				}
			}
			if row.Name == "" {
				row.Rank = cells[0]
				row.Name = cells[1]
				if len(cells) > 2 {
					row.Points = cells[len(cells)-1]
				}
			}
			if f.Location != "" && !strings.Contains(strings.ToLower(row.Location), strings.ToLower(f.Location)) {
				return
			}
			if f.Region != "" && !strings.Contains(strings.ToLower(row.Region), strings.ToLower(f.Region)) {
				return
			}
			if f.Division != "" && !strings.EqualFold(row.Division, f.Division) {
				return
			}
			if f.Flight != "" && !strings.EqualFold(row.Flight, f.Flight) {
				return
			}
			rows = append(rows, row)
		})
	})

	total := len(rows)
	start := (f.Page - 1) * f.PageSize
	if start >= total {
		return []LeaderboardRow{}, total, nil
	}
	end := start + f.PageSize
	if end > total {
		end = total
	}
	return rows[start:end], total, nil
}

// LeaderboardPath returns the member portal path for a leaderboard kind.
// year must already be validated as a 4-digit year when used for liberty.
func LeaderboardPath(kind, year string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "afc":
		return "/app/afc-leaderboards"
	case "liberty":
		y := year
		if y == "" {
			y = "2025"
		}
		// Only allow digits to prevent path injection.
		for _, r := range y {
			if r < '0' || r > '9' {
				y = "2025"
				break
			}
		}
		return "/app/liberty-cup-standings-" + y
	default:
		return "/app/member-leaderboards"
	}
}
