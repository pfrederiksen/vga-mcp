package portal

import (
	"strings"
	"testing"
)

func TestParseTournamentResults(t *testing.T) {
	html := fixture(t, "member_past_tournament.html")
	res, err := ParseTournamentResults(strings.NewReader(html), "12000000000000000001", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Name != "ZZ - Sample Ridge GC (Red/White) - Sampleville" || res.Date != "Mar. 05, 2026" || res.Course != "Red/White - 1" {
		t.Fatalf("header = %+v", res)
	}
	if res.PortalURL != "https://vgagolf.org/app/past-tournaments/12000000000000000001" {
		t.Fatal(res.PortalURL)
	}
	if len(res.Rounds) != 2 || len(res.Rounds[0].Players) != 2 || len(res.Rounds[1].Players) != 1 {
		t.Fatalf("rounds = %+v", res.Rounds)
	}
	p := res.Rounds[0].Players[0]
	if p.Name != "Sample Golfer" || p.Points != "25" || p.Tee != "White - Men" || p.Gross != "76" || p.Net != "70" || len(p.Holes) != 18 {
		t.Fatalf("player = %+v", p)
	}
	r2, _ := ParseTournamentResults(strings.NewReader(html), "1", "2")
	if len(r2.Rounds) != 1 || r2.Rounds[0].Round != "Round 2" {
		t.Fatalf("round filter = %+v", r2.Rounds)
	}
}

func TestTournamentResultsOmitAddress(t *testing.T) {
	html := fixture(t, "member_past_tournament.html")
	res, _ := ParseTournamentResults(strings.NewReader(html), "1", "")
	for _, v := range []string{res.Name, res.Date, res.Course} {
		if strings.Contains(v, "Fixture Lane") {
			t.Fatal("street address leaked")
		}
	}
}
