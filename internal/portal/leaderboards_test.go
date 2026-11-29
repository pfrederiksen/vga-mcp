package portal

import (
	"strings"
	"testing"
)

func TestParseMemberLeaderboard(t *testing.T) {
	html := fixture(t, "member_leaderboard.html")
	rows, total, err := ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(rows) != 3 {
		t.Fatalf("total=%d rows=%d", total, len(rows))
	}
	want := LeaderboardRow{Rank: "3", Name: "Alex Example", Points: "500", Location: "Nevada", Region: "West Region",
		Division: "Army", Flight: "Senior C", StateRank: "1", RegionalRank: "2", NationalRank: "3"}
	if rows[0] != want {
		t.Fatalf("row0 = %+v", rows[0])
	}
	filtered, _, _ := ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{Flight: "B"})
	if len(filtered) != 1 || filtered[0].Name != "Casey Demo" {
		t.Fatalf("flight filter = %+v", filtered)
	}
	loc, _, _ := ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{Location: "utah"})
	if len(loc) != 1 {
		t.Fatalf("location filter = %+v", loc)
	}
	if strings.Contains(html, "view-user/10001") {
		for _, r := range rows {
			if strings.Contains(r.Name, "10001") {
				t.Fatal("member id leaked")
			}
		}
	}
}

func TestParseAFCCards(t *testing.T) {
	html := fixture(t, "member_afc.html")
	rows, total, err := ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 4 {
		t.Fatalf("total=%d %+v", total, rows)
	}
	if rows[0] != (LeaderboardRow{Rank: "1", Name: "Alex Example", Points: "310", Region: "West Region", Division: "Army"}) {
		t.Fatalf("row0 = %+v", rows[0])
	}
	if rows[3].Division != "Marine Corps" || rows[3].Region != "South Region" {
		t.Fatalf("row3 = %+v", rows[3])
	}
	navy, _, _ := ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{Division: "marine corps"})
	if len(navy) != 1 {
		t.Fatalf("division filter = %+v", navy)
	}
}

func TestParseLibertyCards(t *testing.T) {
	html := fixture(t, "member_liberty.html")
	rows, total, err := ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 {
		t.Fatalf("total=%d", total)
	}
	if rows[0] != (LeaderboardRow{Rank: "1", Name: "Alex Example", Points: "-3.5", Points2: "4", Division: "Army"}) {
		t.Fatalf("row0 = %+v", rows[0])
	}
	if rows[2].Division != "Coast Guard" {
		t.Fatalf("row2 = %+v", rows[2])
	}
}

func TestLeaderboardPath(t *testing.T) {
	cases := map[[2]string]string{
		{"afc", ""}:          "/app/afc-leaderboards",
		{"afc", "2025"}:      "/app/afc-leaderboards-2025",
		{"liberty", ""}:      "/app/liberty-cup-standings",
		{"liberty", "2026"}:  "/app/liberty-cup-standings-2026",
		{"rankings", ""}:     "/app/member-leaderboards",
		{"rankings", "2024"}: "/app/member-leaderboards-2024",
		{"rankings", "20x4"}: "/app/member-leaderboards",
		{"afc", "../x"}:      "/app/afc-leaderboards",
	}
	for in, want := range cases {
		if got := LeaderboardPath(in[0], in[1]); got != want {
			t.Errorf("%v = %s want %s", in, got, want)
		}
	}
}

func TestFlightMatches(t *testing.T) {
	for _, c := range []struct {
		have, want string
		ok         bool
	}{
		{"Senior B", "B", true},
		{"Senior B Flight", "senior b", true},
		{"Senior B", "Senior B", true},
		{"Veteran C", "B", false},
		{"Senior BB", "B", false},
	} {
		if got := flightMatches(c.have, c.want); got != c.ok {
			t.Errorf("%q vs %q = %v", c.have, c.want, got)
		}
	}
}
