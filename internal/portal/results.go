package portal

import (
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ParseTournamentResults parses /app/past-tournaments/{id} HTML.
// Street addresses are omitted from the default output.
func ParseTournamentResults(r io.Reader, id string, roundFilter string) (*TournamentResult, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	res := &TournamentResult{
		ID:     id,
		Name:   firstText(doc, "h1, .tournament-name, .page-title"),
		Date:   findLabeled(doc, doc.Text(), "date"),
		Course: findLabeled(doc, doc.Text(), "course"),
	}
	// Strip anything that looks like a street address from course field
	res.Course = stripAddress(res.Course)

	doc.Find(".round, [data-round], table").Each(func(_ int, s *goquery.Selection) {
		roundName := collapse(s.Find("h2, h3, h4, caption").First().Text())
		if s.Is("table") {
			roundName = collapse(s.PrevAllFiltered("h2, h3, h4").First().Text())
		}
		if roundFilter != "" && roundName != "" &&
			!strings.EqualFold(roundName, roundFilter) &&
			!strings.Contains(strings.ToLower(roundName), strings.ToLower(roundFilter)) {
			return
		}
		var players []PlayerScore
		table := s
		if !s.Is("table") {
			table = s.Find("table").First()
		}
		table.Find("tbody tr").Each(func(_ int, tr *goquery.Selection) {
			if len(players) >= maxParsedRows {
				return
			}
			cells := cellTexts(tr)
			if len(cells) < 2 {
				return
			}
			ps := PlayerScore{}
			// Common layout: points, name, flight, tee, slope, rating, gross, net, h1..h18
			if len(cells) >= 8 {
				ps.Points = cells[0]
				ps.Name = cells[1]
				ps.Flight = cells[2]
				ps.Tee = cells[3]
				ps.Slope = cells[4]
				ps.Rating = cells[5]
				ps.Gross = cells[6]
				ps.Net = cells[7]
				if len(cells) > 8 {
					ps.Holes = cells[8:]
				}
			} else {
				ps.Name = cells[0]
				if len(cells) > 1 {
					ps.Gross = cells[1]
				}
				if len(cells) > 2 {
					ps.Net = cells[2]
				}
			}
			if ps.Name == "" {
				return
			}
			players = append(players, ps)
		})
		if len(players) > 0 {
			res.Rounds = append(res.Rounds, RoundScorecard{Round: roundName, Players: players})
		}
	})
	return res, nil
}

func stripAddress(s string) string {
	// Drop trailing comma+number street patterns lightly
	if i := strings.Index(s, ","); i > 0 {
		rest := strings.TrimSpace(s[i+1:])
		if len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
			return strings.TrimSpace(s[:i])
		}
	}
	return s
}
