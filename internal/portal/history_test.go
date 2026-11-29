package portal

import (
	"strings"
	"testing"
)

func TestParseTournamentHistory(t *testing.T) {
	html := fixture(t, "member_dashboard.html")
	rows, total, err := ParseTournamentHistory(strings.NewReader(html), HistoryFilter{Page: 1, PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(rows) != 1 {
		t.Fatalf("total=%d rows=%d", total, len(rows))
	}
	want := TournamentHistoryRow{
		Tournament: "ZZ - Sample Ridge GC 10.12.26 - Sampleville", Course: "Sample Ridge Golf Club",
		Date: "2026-10-12", Flight: "Sample B Flight", Tee: "White - Men", Slope: "125", Rating: "70.1",
		Diff: "15.2", Gross: "88", Net: "76", Position: "3", Points: "20",
	}
	if rows[0] != want {
		t.Fatalf("row0 = %+v", rows[0])
	}
	filtered, _, _ := ParseTournamentHistory(strings.NewReader(html), HistoryFilter{Flight: "B", PageSize: 50})
	if len(filtered) != 2 {
		t.Fatalf("flight letter filter=%d", len(filtered))
	}
	q, _, _ := ParseTournamentHistory(strings.NewReader(html), HistoryFilter{Query: "championship", PageSize: 50})
	if len(q) != 1 || q[0].Position != "11" {
		t.Fatalf("query filter=%+v", q)
	}
}
