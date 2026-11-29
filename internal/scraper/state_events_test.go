package scraper

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", "fixtures", name)
	data, err := os.ReadFile(p) // #nosec G304
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return string(data)
}

func TestParseStateEvents(t *testing.T) {
	events, err := ParseStateEvents(strings.NewReader(fixture(t, "state_events.html")), "https://vgagolf.org/state-events/")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatal("expected events")
	}
	counts := map[string]int{}
	for _, e := range events {
		counts[e.State]++
		if e.ID == "" || e.StableKey == "" || e.Raw == "" {
			t.Fatalf("missing fields: %+v", e)
		}
	}
	for _, st := range []string{"NV", "CA", "TX", "UT"} {
		if counts[st] == 0 {
			t.Errorf("missing state %s", st)
		}
	}
}

func TestParseStateEventsEmptyIsNotErrorFromParser(t *testing.T) {
	events, err := ParseStateEvents(strings.NewReader(`<html><body><p>no events</p></body></html>`), "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("expected 0, got %d", len(events))
	}
}

func TestExtractDate(t *testing.T) {
	if got := extractDate("Chimera Golf Club 4.4.26"); got != "4.4.26" {
		t.Fatalf("got %q", got)
	}
	if got := extractDate("Event with Jan 24 date"); got != "Jan 24" {
		t.Fatalf("got %q", got)
	}
}

func TestFilterAndSearch(t *testing.T) {
	events, err := ParseStateEvents(strings.NewReader(fixture(t, "state_events.html")), "https://vgagolf.org/state-events/")
	if err != nil {
		t.Fatal(err)
	}
	nv := FilterEvents(events, "NV", "", "", "", "")
	if len(nv) == 0 {
		t.Fatal("expected NV events")
	}
	hits := SearchEvents(events, "Chimera", "", "", "")
	if len(hits) == 0 {
		t.Fatal("expected search hits")
	}
	evt := FindEvent(events, hits[0].ID)
	if evt == nil {
		t.Fatal("FindEvent by id failed")
	}
	if FindEvent(events, hits[0].StableKey) == nil {
		t.Fatal("FindEvent by stable key failed")
	}
}

func TestMarkDuplicates(t *testing.T) {
	a := NewEvent("CA", "Sample GC", "Jan 1 2026", "X", "CA - Sample GC - X", "u")
	b := NewEvent("NV", "Sample GC", "Jan 1 2026", "Y", "NV - Sample GC - Y", "u")
	out := MarkDuplicates([]*Event{a, b})
	if len(out) != 1 {
		t.Fatalf("expected 1 primary, got %d", len(out))
	}
	if len(out[0].AlsoIn) != 1 {
		t.Fatalf("expected AlsoIn, got %+v", out[0].AlsoIn)
	}
}
