package portal

import (
	"io"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// HistoryFilter filters tournament history rows.
type HistoryFilter struct {
	Query    string
	Flight   string
	Page     int
	PageSize int
}

// ParseTournamentHistory parses the dashboard Tournament History HTML table.
func ParseTournamentHistory(r io.Reader, f HistoryFilter) ([]TournamentHistoryRow, int, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, 0, err
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = 25
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}

	var rows []TournamentHistoryRow
	tables := doc.Find("table#empTable22")
	if tables.Length() == 0 {
		tables = doc.Find("table")
	}
	tables.Each(func(_ int, table *goquery.Selection) {
		headers := lowerHeaders(table)
		if !containsAny(headers, "tournament") || !containsAny(headers, "gross", "net", "diff") {
			return
		}
		bodyRows(table).Each(func(_ int, tr *goquery.Selection) {
			if len(rows) >= maxParsedRows {
				return
			}
			cells := cellTexts(tr)
			if len(cells) < 2 {
				return
			}
			row := mapHistoryRow(headers, cells)
			if f.Query != "" && !strings.Contains(strings.ToLower(row.Tournament+" "+row.Course), strings.ToLower(f.Query)) {
				return
			}
			if f.Flight != "" && !flightMatches(row.Flight, f.Flight) {
				return
			}
			rows = append(rows, row)
		})
	})

	total := len(rows)
	start := (f.Page - 1) * f.PageSize
	if start >= total {
		return []TournamentHistoryRow{}, total, nil
	}
	end := start + f.PageSize
	if end > total {
		end = total
	}
	return rows[start:end], total, nil
}

func mapHistoryRow(headers, cells []string) TournamentHistoryRow {
	row := TournamentHistoryRow{}
	get := func(i int) string {
		if i >= 0 && i < len(cells) {
			return cells[i]
		}
		return ""
	}
	// Prefer header mapping
	idx := func(names ...string) int {
		for i, h := range headers {
			for _, n := range names {
				if strings.Contains(h, n) {
					return i
				}
			}
		}
		return -1
	}
	if len(headers) >= 3 {
		row.Tournament = get(idx("tournament", "event"))
		row.Course = get(idx("course"))
		row.Date = isoFromMDY(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(get(idx("date"))), "</")))
		row.Flight = get(idx("flight"))
		row.Tee = get(idx("tee"))
		row.Slope = get(idx("slope"))
		row.Rating = get(idx("rating"))
		row.Diff = get(idx("diff"))
		row.Gross = get(idx("gross"))
		row.Net = get(idx("net"))
		row.Position = get(idx("pos", "position"))
		row.Points = get(idx("points", "pts"))
		if row.Tournament == "" {
			row.Tournament = get(0)
		}
		return row
	}
	// Positional fallback matching common VGA table layout
	for i, c := range cells {
		switch i {
		case 0:
			row.Tournament = c
		case 1:
			row.Course = c
		case 2:
			row.Date = c
		case 3:
			row.Flight = c
		case 4:
			row.Tee = c
		case 5:
			row.Slope = c
		case 6:
			row.Rating = c
		case 7:
			row.Diff = c
		case 8:
			row.Gross = c
		case 9:
			row.Net = c
		case 10:
			row.Position = c
		case 11:
			row.Points = c
		}
	}
	return row
}

// ParsePageInt parses a page number from a string arg.
func ParsePageInt(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return def
	}
	return n
}
