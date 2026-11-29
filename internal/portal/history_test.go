package portal

import (
	"strings"
	"testing"
)

func TestParseTournamentHistory(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	rows, total, err := ParseTournamentHistory(strings.NewReader(html), HistoryFilter{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	if total < 3 {
		t.Fatalf("total=%d", total)
	}
	if len(rows) != 2 {
		t.Fatalf("page size rows=%d", len(rows))
	}
	if rows[0].Tournament == "" || rows[0].Gross == "" {
		t.Fatalf("%+v", rows[0])
	}
	filtered, _, err := ParseTournamentHistory(strings.NewReader(html), HistoryFilter{Flight: "B", PageSize: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 1 {
		t.Fatalf("flight filter=%d", len(filtered))
	}
}
