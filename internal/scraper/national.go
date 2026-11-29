package scraper

import (
	"fmt"
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ParseNationalEvents extracts national championship listings from HTML.
func ParseNationalEvents(r io.Reader) ([]NationalEvent, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	var series string
	var events []NationalEvent

	doc.Find("h1, .event-item").Each(func(_ int, s *goquery.Selection) {
		if s.Is("h1") {
			text := strings.TrimSpace(s.Text())
			if text == "" || strings.Contains(strings.ToLower(text), "upcoming") {
				return
			}
			series = text
			return
		}
		if !s.HasClass("event-item") {
			return
		}
		month := strings.TrimSpace(s.Find(".month").First().Text())
		day := strings.TrimSpace(s.Find(".day").First().Text())
		year := strings.TrimSpace(s.Find(".year").First().Text())
		name := strings.TrimSpace(s.Find(".event-item__title").First().Text())
		courseSel := s.Find(".event-item__course").First()
		venue := strings.TrimSpace(courseSel.Clone().Children().Remove().End().Text())
		address := strings.TrimSpace(courseSel.Find("span").First().Text())
		if name == "" {
			return
		}
		date := strings.TrimSpace(strings.Join([]string{month, day, year}, " "))
		events = append(events, NationalEvent{
			Name:    name,
			Date:    date,
			Venue:   venue,
			Address: address,
			Series:  series,
		})
	})

	return events, nil
}

// FilterNationalEvents filters by optional series substring.
func FilterNationalEvents(events []NationalEvent, series string) []NationalEvent {
	series = strings.TrimSpace(series)
	if series == "" {
		return events
	}
	lower := strings.ToLower(series)
	out := make([]NationalEvent, 0)
	for _, e := range events {
		if strings.Contains(strings.ToLower(e.Series), lower) ||
			strings.Contains(strings.ToLower(e.Name), lower) {
			out = append(out, e)
		}
	}
	return out
}
