package scraper

import (
	"strings"
	"testing"
)

func TestParseNationalsResults(t *testing.T) {
	res, err := ParseNationalsResults(strings.NewReader(fixture(t, "nationals_results.html")), "https://vgagolf.org/2025-nationals-final/")
	if err != nil {
		t.Fatal(err)
	}
	if res.Year != 2025 {
		t.Fatalf("year=%d", res.Year)
	}
	if len(res.Flights) < 2 {
		t.Fatalf("expected flights, got %d", len(res.Flights))
	}
	if len(res.Flights[0].Rows) == 0 {
		t.Fatal("expected rows")
	}
	if res.Flights[0].Rows[0].Player == "" {
		t.Fatal("empty player")
	}
	if res.Flights[0].Rows[0].Position == "" {
		t.Fatal("empty position for first-place row with player")
	}
	if res.Flights[0].Rows[0].Position != "1" {
		t.Fatalf("position=%q", res.Flights[0].Rows[0].Position)
	}
}

func TestNationalsResultsURLForYear(t *testing.T) {
	u := NationalsResultsURLForYear(2024)
	if !strings.Contains(u, "2024-nationals-final") {
		t.Fatalf("got %s", u)
	}
}
