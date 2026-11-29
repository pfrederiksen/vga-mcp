package portal

import (
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// PastTournamentURL is the member-portal page for a past tournament.
func PastTournamentURL(id string) string {
	return "https://vgagolf.org/app/past-tournaments/" + id
}

// ParseTournamentResults parses /app/past-tournaments/{id} HTML.
// The course street address is never returned, and player profile links
// (member ids) are dropped.
func ParseTournamentResults(r io.Reader, id string, roundFilter string) (*TournamentResult, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	res := &TournamentResult{ID: id, PortalURL: PastTournamentURL(id)}
	doc.Find(".tournament_view li").Each(func(_ int, li *goquery.Selection) {
		label := strings.ToLower(strings.TrimSuffix(collapse(li.Find("label").First().Text()), ":"))
		value := ownText(li)
		switch label {
		case "tournament name":
			res.Name = value
		case "round date":
			res.Date = value
		case "course name":
			res.Course = value
		}
	})
	if res.Name == "" {
		res.Name = firstText(doc, "h1")
	}

	rf := strings.ToLower(strings.TrimSpace(roundFilter))
	panes := doc.Find(".tab-pane")
	if panes.Length() == 0 {
		panes = doc.Find("body")
	}
	panes.Each(func(i int, pane *goquery.Selection) {
		roundName := collapse(pane.Find("h3, h4").First().Text())
		if roundName == "" {
			roundName = "Round " + itoa(i+1)
		}
		if rf != "" && !strings.EqualFold(roundName, rf) && !strings.HasSuffix(strings.ToLower(roundName), " "+rf) {
			return
		}
		pane.Find("table").Each(func(_ int, table *goquery.Selection) {
			headers := lowerHeaders(table)
			if !containsAny(headers, "gross", "net") {
				return
			}
			rc := RoundScorecard{Round: roundName, Players: []PlayerScore{}}
			bodyRows(table).Each(func(_ int, tr *goquery.Selection) {
				if len(rc.Players) >= maxParsedRows {
					return
				}
				cells := cellTexts(tr)
				if len(cells) < 4 {
					return
				}
				rc.Players = append(rc.Players, mapPlayerRow(headers, cells))
			})
			res.Rounds = append(res.Rounds, rc)
		})
	})
	return res, nil
}

func mapPlayerRow(headers, cells []string) PlayerScore {
	ps := PlayerScore{}
	var first, last string
	for i, h := range headers {
		if i >= len(cells) {
			break
		}
		c := cells[i]
		switch {
		case h == "points" || h == "pts":
			ps.Points = c
		case h == "first name":
			first = c
		case h == "last name":
			last = c
		case h == "name" || h == "player":
			ps.Name = c
		case h == "flight":
			ps.Flight = c
		case h == "played" || h == "tee" || h == "tee played":
			ps.Tee = c
		case h == "slope":
			ps.Slope = c
		case h == "rating":
			ps.Rating = c
		case strings.Contains(h, "gross"):
			ps.Gross = c
		case strings.Contains(h, "net"):
			ps.Net = c
		case isHoleNumber(h):
			ps.Holes = append(ps.Holes, c)
		}
	}
	if ps.Name == "" {
		ps.Name = strings.TrimSpace(first + " " + last)
	}
	return ps
}

func isHoleNumber(h string) bool {
	if h == "" || len(h) > 2 {
		return false
	}
	for _, r := range h {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func itoa(i int) string {
	const digits = "0123456789"
	if i < 10 {
		return string(digits[i])
	}
	return itoa(i/10) + string(digits[i%10])
}
