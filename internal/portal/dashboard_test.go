package portal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestParseProfileAndStats(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	p, err := ParseProfileSummary(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if p.Handicap == "" || p.Flight == "" {
		t.Fatalf("%+v", p)
	}
	st, err := ParseStats(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if st.BestRound == "" || st.AverageScore == "" {
		t.Fatalf("%+v", st)
	}
}

func TestParseRankingsAndUpcoming(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	ranks, err := ParseRankings(strings.NewReader(html), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(ranks) == 0 {
		t.Fatal("expected rankings")
	}
	ev, err := ParseUpcomingEvents(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if len(ev) < 2 {
		t.Fatalf("upcoming=%d", len(ev))
	}
}

func TestParseCharts(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	hc, err := ParseHandicapHistory(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if len(hc) < 3 {
		t.Fatalf("handicap points=%d", len(hc))
	}
	scores, err := ParseRecentScores(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if len(scores) != 5 {
		t.Fatalf("scores=%d", len(scores))
	}
}
