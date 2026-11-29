package scraper

import (
	"fmt"
	"html"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const maxNationalsRows = 500

var yearInURL = regexp.MustCompile(`/(20\d{2})-`)

// ParseNationalsResults extracts public championship result summaries.
func ParseNationalsResults(r io.Reader, pageURL string) (*NationalsResults, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	title := sanitizeText(doc.Find("title").First().Text())
	if title == "" {
		title = sanitizeText(doc.Find("h1").First().Text())
	}
	year := 0
	if m := yearInURL.FindStringSubmatch(pageURL); len(m) == 2 {
		year, _ = strconv.Atoi(m[1])
	}
	if year == 0 {
		if m := regexp.MustCompile(`20\d{2}`).FindString(title); m != "" {
			year, _ = strconv.Atoi(m)
		}
	}

	results := &NationalsResults{
		Year:  year,
		Title: title,
		URL:   pageURL,
	}

	currentFlight := ""
	totalRows := 0
	doc.Find("h2, h3, h4, table").Each(func(_ int, s *goquery.Selection) {
		if totalRows >= maxNationalsRows {
			return
		}
		if s.Is("h2, h3, h4") {
			text := sanitizeText(s.Text())
			lower := strings.ToLower(text)
			if strings.Contains(lower, "flight") || strings.Contains(lower, "division") ||
				strings.Contains(lower, "results") {
				currentFlight = text
			}
			return
		}
		if !s.Is("table") {
			return
		}
		flight := NationalsFlight{Name: currentFlight}
		rowIndex := 0
		s.Find("tbody tr").Each(func(_ int, tr *goquery.Selection) {
			if totalRows >= maxNationalsRows {
				return
			}
			cells := tr.Find("td")
			if cells.Length() < 2 {
				return
			}
			pos := extractPosition(cells.Eq(0), rowIndex)
			player := sanitizeText(cells.Eq(1).Find("h3, .player-name, strong").First().Text())
			if player == "" {
				player = sanitizeText(cells.Eq(1).Text())
			}
			if player == "" {
				return
			}
			rowIndex++
			totalRows++
			row := NationalsResultRow{
				Position: pos,
				Player:   player,
				Flight:   currentFlight,
			}
			if cells.Length() > 2 {
				row.ToPar = sanitizeText(cells.Eq(2).Text())
			}
			if cells.Length() > 3 {
				row.R1 = sanitizeText(cells.Eq(3).Text())
			}
			if cells.Length() > 4 {
				row.R2 = sanitizeText(cells.Eq(4).Text())
			}
			if cells.Length() > 5 {
				row.Total = sanitizeText(cells.Eq(5).Text())
			}
			flight.Rows = append(flight.Rows, row)
		})
		if len(flight.Rows) > 0 {
			results.Flights = append(results.Flights, flight)
		}
	})

	return results, nil
}

// extractPosition derives a standings position from cell text, image alt/title/class,
// or falls back to 1-based row order so first-place icon rows are never empty.
func extractPosition(cell *goquery.Selection, rowIndex int) string {
	pos := sanitizeText(cell.Text())
	if pos != "" {
		return pos
	}
	// Image/icon champions often use alt/title or class names.
	if img := cell.Find("img").First(); img.Length() > 0 {
		for _, attr := range []string{"alt", "title"} {
			if v, ok := img.Attr(attr); ok {
				v = sanitizeText(v)
				if n := positionFromHint(v); n != "" {
					return n
				}
			}
		}
	}
	if cls, ok := cell.Attr("class"); ok {
		if n := positionFromHint(cls); n != "" {
			return n
		}
	}
	if cls, ok := cell.Parent().Attr("class"); ok {
		if n := positionFromHint(cls); n != "" {
			return n
		}
	}
	// SVG title / aria-label
	if v, ok := cell.Find("[aria-label]").First().Attr("aria-label"); ok {
		if n := positionFromHint(v); n != "" {
			return n
		}
	}
	return strconv.Itoa(rowIndex + 1)
}

func positionFromHint(hint string) string {
	lower := strings.ToLower(hint)
	switch {
	case strings.Contains(lower, "1st"), strings.Contains(lower, "first"),
		strings.Contains(lower, "champion"), strings.Contains(lower, "winner"),
		strings.Contains(lower, "gold"), strings.Contains(lower, "place-1"),
		strings.Contains(lower, "pos-1"), strings.Contains(lower, "rank-1"):
		return "1"
	case strings.Contains(lower, "2nd"), strings.Contains(lower, "second"),
		strings.Contains(lower, "silver"), strings.Contains(lower, "place-2"):
		return "2"
	case strings.Contains(lower, "3rd"), strings.Contains(lower, "third"),
		strings.Contains(lower, "bronze"), strings.Contains(lower, "place-3"):
		return "3"
	}
	if m := regexp.MustCompile(`\b(\d{1,3})\b`).FindStringSubmatch(hint); len(m) == 2 {
		return m[1]
	}
	return ""
}

func sanitizeText(s string) string {
	s = html.UnescapeString(s)
	s = strings.Join(strings.Fields(s), " ")
	return s
}

// NationalsResultsURLForYear returns a conventional WordPress nationals results URL.
func NationalsResultsURLForYear(year int) string {
	if year <= 0 {
		return NationalsResultsURL
	}
	return fmt.Sprintf("https://vgagolf.org/%d-nationals-final/", year)
}
