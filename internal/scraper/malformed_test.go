package scraper

import (
	"strings"
	"testing"
)

func TestParsersTolerateMalformedHTML(t *testing.T) {
	malformed := []string{
		"",
		"<html><table><tr><td>broken",
		"<html><!-- --><table><tbody><tr><td></td></tr></tbody></table>",
		strings.Repeat("<div>", 1000) + strings.Repeat("</div>", 500),
		"<html><body><script>alert(1)</script><p>NV - Sample CC - Reno</p></body></html>",
		"<html><table><tbody><tr><td><img alt='1st'></td><td><h3>Demo Player</h3></td></tr></tbody></table>",
	}
	for i, html := range malformed {
		if _, err := ParseStateEvents(strings.NewReader(html), "https://vgagolf.org/state-events/"); err != nil && i == 0 {
			// empty may return empty slice with nil error — either is fine as long as no panic
			_ = err
		}
		_, _ = ParseNationalEvents(strings.NewReader(html))
		_, _ = ParseLeaders(strings.NewReader(html))
		_, _ = ParseChapters(strings.NewReader(html))
		_, _ = ParseNationalsResults(strings.NewReader(html), "https://vgagolf.org/2025-nationals-final/")
	}
}

func FuzzParseStateEvents(f *testing.F) {
	f.Add([]byte("<p>NV - Sample CC - Reno</p>"))
	f.Add([]byte(""))
	f.Add([]byte("<table><tr><td>x</td></tr></table>"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseStateEvents(strings.NewReader(string(data)), "https://vgagolf.org/state-events/")
	})
}

func FuzzParseNationalsResults(f *testing.F) {
	f.Add([]byte(`<table><tbody><tr><td></td><td><h3>P</h3></td></tr></tbody></table>`))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseNationalsResults(strings.NewReader(string(data)), "https://vgagolf.org/2025-nationals-final/")
	})
}

func TestNationalsFirstPlaceIconPosition(t *testing.T) {
	res, err := ParseNationalsResults(strings.NewReader(fixture(t, "nationals_results.html")), "https://vgagolf.org/2025-nationals-final/")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Flights) == 0 || len(res.Flights[0].Rows) == 0 {
		t.Fatal("expected rows")
	}
	pos := res.Flights[0].Rows[0].Position
	if pos == "" {
		t.Fatal("first-place position must not be empty when player present")
	}
	if pos != "1" {
		t.Fatalf("position=%q want 1", pos)
	}
	if res.Flights[0].Rows[0].Player == "" {
		t.Fatal("empty player")
	}
}
