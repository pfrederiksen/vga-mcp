package scraper

import (
	"strings"
	"testing"
)

func TestParseNationalEvents(t *testing.T) {
	events, err := ParseNationalEvents(strings.NewReader(fixture(t, "national_events.html")))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) < 3 {
		t.Fatalf("expected >=3 events, got %d", len(events))
	}
	found := false
	for _, e := range events {
		if e.Name == "" || e.Series == "" {
			t.Fatalf("missing fields: %+v", e)
		}
		if strings.Contains(e.Name, "AFC") {
			found = true
			if e.Venue == "" {
				t.Fatal("expected venue")
			}
		}
	}
	if !found {
		t.Fatal("expected AFC event")
	}
	filtered := FilterNationalEvents(events, "Liberty")
	if len(filtered) == 0 {
		t.Fatal("expected liberty filter hits")
	}
}
