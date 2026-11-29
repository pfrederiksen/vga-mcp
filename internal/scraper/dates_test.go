package scraper

import "testing"

func TestISODate(t *testing.T) {
	cases := map[string]string{
		"Dec 10 2026":     "2026-12-10",
		"Mar 05 2027":     "2027-03-05",
		"Jan 2, 2027":     "2027-01-02",
		"January 2, 2027": "2027-01-02",
		"2027-03-06":      "2027-03-06",
		"12.10.26":        "2026-12-10",
		"3/7/2027":        "2027-03-07",
		"Mar 13":          "",
		"":                "",
		"not a date":      "",
	}
	for in, want := range cases {
		if got := ISODate(in); got != want {
			t.Errorf("ISODate(%q) = %q want %q", in, got, want)
		}
	}
}

func TestFilterEventsSortsAndFiltersByDate(t *testing.T) {
	events := []*Event{
		NewEvent("UT", "Late", "Aug 07 2027", "", "UT - Late", "x"),
		NewEvent("UT", "Undated", "", "", "UT - Undated", "x"),
		NewEvent("NV", "Early", "Dec 10 2026", "", "NV - Early", "x"),
		NewEvent("UT", "Mid", "Mar 05 2027", "", "UT - Mid", "x"),
	}
	got := FilterEvents(events, "all", "", "", "", "")
	want := []string{"Early", "Mid", "Late", "Undated"}
	for i, e := range got {
		if e.Title != want[i] {
			t.Fatalf("order[%d] = %s (%v)", i, e.Title, titles(got))
		}
	}
	ranged := FilterEvents(events, "UT", "", "", "2027-03-01", "2027-03-31")
	if titles(ranged) != "Mid,Undated" {
		t.Fatalf("ranged = %s", titles(ranged))
	}
	// Snapshot data written before the date field existed still sorts.
	legacy := []*Event{{State: "UT", Title: "B", DateText: "Mar 06 2027"}, {State: "UT", Title: "A", DateText: "Mar 05 2027"}}
	if titles(FilterEvents(legacy, "UT", "", "", "", "")) != "A,B" {
		t.Fatal("legacy events not sorted")
	}
}

func titles(ev []*Event) string {
	s := ""
	for i, e := range ev {
		if i > 0 {
			s += ","
		}
		s += e.Title
	}
	return s
}
