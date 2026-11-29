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
	want := ProfileSummary{Name: "Alex Example", Tour: "Sample Tour", Region: "West Region", Handicap: "12.3", Flight: "Sample B", CapBase: "11.8"}
	if *p != want {
		t.Fatalf("profile = %+v", p)
	}
	st, err := ParseStats(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if st.BestRound != "81" || st.AverageScore != "88" || st.SeasonEvents != "4" || st.TotalEvents != "21" || st.Awards != "No Awards" {
		t.Fatalf("stats = %+v", st)
	}
}

func TestProfileOmitsMemberID(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	p, _ := ParseProfileSummary(strings.NewReader(html))
	for _, v := range []string{p.Name, p.Tour, p.Region, p.Handicap, p.Flight, p.CapBase} {
		if strings.Contains(v, "10001") || strings.Contains(v, "01/02/2020") {
			t.Fatalf("member id or join date leaked: %+v", p)
		}
	}
}

func TestParseRankings(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	ranks, err := ParseRankings(strings.NewReader(html), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(ranks) != 8 {
		t.Fatalf("rankings=%d %+v", len(ranks), ranks)
	}
	if ranks[0] != (Ranking{Year: "2027", Kind: "AFC", Rank: "120", Points: "42"}) {
		t.Fatalf("first = %+v", ranks[0])
	}
	y, _ := ParseRankings(strings.NewReader(html), "2026")
	if len(y) != 4 || y[3].Kind != "National" || y[3].Rank != "2500" || y[3].Points != "130" {
		t.Fatalf("2026 = %+v", y)
	}
}

func TestParseUpcoming(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	ev, err := ParseUpcomingEvents(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if len(ev) != 2 || ev[0].Date != "2027-03-05" || ev[0].Venue != "Sampleville" || ev[0].URL == "" {
		t.Fatalf("upcoming=%+v", ev)
	}
	empty := `<div class="upcoming-events blue-box mx-3"><ul><li>No results meet that criteria</li></ul></div>`
	ev, _ = ParseUpcomingEvents(strings.NewReader(empty))
	if len(ev) != 0 {
		t.Fatalf("empty state parsed as events: %+v", ev)
	}
}

func TestParseCharts(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	hc, err := ParseHandicapHistory(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if len(hc) != 4 || hc[0].Date != "2026-01-01" || hc[3].Value != 12.3 {
		t.Fatalf("handicap=%+v", hc)
	}
	scores, err := ParseRecentScores(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if len(scores) != 5 {
		t.Fatalf("scores=%d", len(scores))
	}
	s0 := scores[0]
	if s0.Gross != 88 || s0.Date != "2026-10-12" || s0.Course != "Sample Ridge Golf Club" || s0.Slope != "125" || s0.Rating != "70.1" || s0.Diff != "15.2" {
		t.Fatalf("score0=%+v", s0)
	}
}

func TestHandicapFallsBackToModalTable(t *testing.T) {
	html := `<div class="modal" id="LowIndexList"><table class="table"><thead><tr><th>Date</th><th>Handicap</th></tr></thead>
<tbody><tr><td>01-01-2026</td><td>13.0</td></tr><tr><td>02-01-2026</td><td>12.6</td></tr></tbody></table></div>`
	hc, _ := ParseHandicapHistory(strings.NewReader(html))
	if len(hc) != 2 || hc[1].Date != "2026-02-01" || hc[1].Value != 12.6 {
		t.Fatalf("%+v", hc)
	}
}
