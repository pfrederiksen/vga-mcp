package scraper

import (
	"strings"
	"testing"
)

func TestParseLeaders(t *testing.T) {
	leaders, err := ParseLeaders(strings.NewReader(fixture(t, "leaders.html")))
	if err != nil {
		t.Fatal(err)
	}
	if len(leaders) < 4 {
		t.Fatalf("expected >=4 leaders, got %d", len(leaders))
	}
	var hasEmail bool
	for _, l := range leaders {
		if l.Name == "" {
			t.Fatal("empty name")
		}
		if l.Email != "" {
			hasEmail = true
			if !strings.HasSuffix(l.Email, "@example.com") {
				t.Fatalf("fixture emails must be example.com: %s", l.Email)
			}
		}
	}
	if !hasEmail {
		t.Fatal("expected at least one email")
	}
	filtered := FilterLeaders(leaders, "staff")
	if len(filtered) == 0 {
		t.Fatal("expected staff filter")
	}
}
