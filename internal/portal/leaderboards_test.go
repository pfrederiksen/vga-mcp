package portal

import (
	"strings"
	"testing"
)

func TestParseLeaderboard(t *testing.T) {
	html := fixture(t, "member_leaderboard.html")
	rows, total, err := ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(rows) != 3 {
		t.Fatalf("total=%d rows=%d", total, len(rows))
	}
	filtered, _, err := ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{Flight: "B"})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 1 {
		t.Fatalf("got %d", len(filtered))
	}
}

func TestLeaderboardPath(t *testing.T) {
	if p := LeaderboardPath("afc", ""); p != "/app/afc-leaderboards" {
		t.Fatal(p)
	}
	if p := LeaderboardPath("liberty", "2026"); !strings.Contains(p, "2026") {
		t.Fatal(p)
	}
}
