package scraper

import (
	"fmt"
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var stateNameToCode = map[string]string{
	"alabama": "AL", "alaska": "AK", "arizona": "AZ", "arkansas": "AR",
	"california": "CA", "colorado": "CO", "connecticut": "CT", "delaware": "DE",
	"district of columbia": "DC", "florida": "FL", "georgia": "GA", "hawaii": "HI",
	"idaho": "ID", "illinois": "IL", "indiana": "IN", "iowa": "IA", "kansas": "KS",
	"kentucky": "KY", "louisiana": "LA", "maine": "ME", "maryland": "MD",
	"massachusetts": "MA", "michigan": "MI", "minnesota": "MN", "mississippi": "MS",
	"missouri": "MO", "montana": "MT", "nebraska": "NE", "nevada": "NV",
	"new hampshire": "NH", "new jersey": "NJ", "new mexico": "NM", "new york": "NY",
	"north carolina": "NC", "north dakota": "ND", "ohio": "OH", "oklahoma": "OK",
	"oregon": "OR", "pennsylvania": "PA", "rhode island": "RI", "south carolina": "SC",
	"south dakota": "SD", "tennessee": "TN", "texas": "TX", "utah": "UT",
	"vermont": "VT", "virginia": "VA", "washington": "WA", "west virginia": "WV",
	"wisconsin": "WI", "wyoming": "WY",
}

// ParseChapters extracts published chapter listings from HTML.
func ParseChapters(r io.Reader) ([]Chapter, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	var chapters []Chapter
	doc.Find(".mix.state-chapter, .state-chapter").Each(func(_ int, s *goquery.Selection) {
		stateCode, _ := s.Attr("data-state")
		stateCode = strings.ToUpper(strings.TrimSpace(stateCode))
		stateName := strings.TrimSpace(s.Find("h1").First().Text())
		if stateCode == "" && stateName != "" {
			if code, ok := stateNameToCode[strings.ToLower(stateName)]; ok {
				stateCode = code
			}
		}
		s.Find(".leader").Each(func(_ int, leader *goquery.Selection) {
			name := strings.TrimSpace(leader.Find("h1").First().Text())
			// Strip nested img/mailto noise
			name = collapseWS(name)
			role := strings.TrimSpace(leader.Find("p").First().Text())
			email := extractMailto(leader)
			chapters = append(chapters, Chapter{
				State:     stateName,
				StateCode: stateCode,
				Director:  name,
				Email:     email,
				Role:      role,
			})
		})
		// Empty chapter with just a heading
		if s.Find(".leader").Length() == 0 && (stateName != "" || stateCode != "") {
			chapters = append(chapters, Chapter{
				State:     stateName,
				StateCode: stateCode,
			})
		}
	})

	return chapters, nil
}

// FilterChapters filters by state name or code.
func FilterChapters(chapters []Chapter, state string) []Chapter {
	state = strings.TrimSpace(state)
	if state == "" {
		return chapters
	}
	upper := strings.ToUpper(state)
	lower := strings.ToLower(state)
	out := make([]Chapter, 0)
	for _, c := range chapters {
		if strings.EqualFold(c.StateCode, upper) ||
			strings.Contains(strings.ToLower(c.State), lower) {
			out = append(out, c)
		}
	}
	return out
}
