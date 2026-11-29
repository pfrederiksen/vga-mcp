package portal

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseFindEventsListing(t *testing.T) {
	html := fixture(t, "member_find_events.html")
	ev, err := ParseEventListing(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	if len(ev) != 6 {
		t.Fatalf("events=%d", len(ev))
	}
	e := ev[0]
	if e.State != "Arizona" || e.StateCode != "AZ" || e.Date != "2027-01-09" || e.City != "Testville" || e.PortalURL != FindEventsURL {
		t.Fatalf("event0 = %+v", e)
	}
	for _, e := range ev {
		if e.ssoURL == "" {
			t.Fatalf("missing sso link: %+v", e)
		}
	}
	b, _ := json.Marshal(ev)
	if strings.Contains(string(b), "token") || strings.Contains(string(b), "SYNTHETIC-FIXTURE-TOKEN") {
		t.Fatalf("sso token serialized: %s", b)
	}
}

func TestFilterAndSortListing(t *testing.T) {
	ev, _ := ParseEventListing(strings.NewReader(fixture(t, "member_find_events.html")))
	ut := FilterAndSortListing(ev, ListingFilter{State: "UT"}, false)
	if len(ut) != 4 {
		t.Fatalf("UT=%d", len(ut))
	}
	want := []string{"2026-12-14", "2027-03-05", "2027-03-06", "2027-03-07"}
	for i, e := range ut {
		if e.Date != want[i] {
			t.Fatalf("order = %+v", ut)
		}
	}
	mar := FilterAndSortListing(ev, ListingFilter{State: "all", DateFrom: "2027-03-01", DateTo: "2027-03-06"}, false)
	if len(mar) != 2 {
		t.Fatalf("march = %+v", mar)
	}
	q := FilterAndSortListing(ev, ListingFilter{State: "all", Query: "canyon"}, false)
	if len(q) != 1 || q[0].City != "Sampleville" {
		t.Fatalf("query = %+v", q)
	}
	desc := FilterAndSortListing(ev, ListingFilter{}, true)
	if desc[0].Date != "2027-03-07" {
		t.Fatalf("desc = %+v", desc[0])
	}
}

func TestParseViewResultsListing(t *testing.T) {
	ev, err := ParseEventListing(strings.NewReader(fixture(t, "member_view_results.html")))
	if err != nil {
		t.Fatal(err)
	}
	if len(ev) != 3 {
		t.Fatalf("results=%d", len(ev))
	}
	if ev[0].ResultID != "12000000000000000001" || ev[0].PortalURL != PastTournamentURL("12000000000000000001") || ev[0].ssoURL != "" {
		t.Fatalf("result0 = %+v", ev[0])
	}
}

func TestParseTitle(t *testing.T) {
	cases := map[string]parsedTitle{
		"UT - Green Valley 3/5 - Sampleville":               {code: "UT", name: "Green Valley 3/5", city: "Sampleville"},
		"UT-Glen Example - Testburg":                        {code: "UT", name: "Glen Example", city: "Testburg"},
		"NV - Mock Hills 12.12.26 -  Example City":          {code: "NV", name: "Mock Hills 12.12.26", city: "Example City"},
		"UT - Sample Bluff - West Example - (USE THIS ONE)": {code: "UT", name: "Sample Bluff", city: "West Example"},
		"2026 ZZ State Championship":                        {name: "2026 ZZ State Championship"},
	}
	for in, want := range cases {
		if got := parseTitle(in); got != want {
			t.Errorf("%q = %+v want %+v", in, got, want)
		}
	}
}

func TestListingToleratesMalformedHTML(t *testing.T) {
	for _, in := range []string{"", "<div class='t-event'", "<div class=\"t-event\"><span class=\"t-event-title\">", strings.Repeat("<div class='t-event'>", 500)} {
		if _, err := ParseEventListing(strings.NewReader(in)); err != nil {
			t.Fatalf("%q: %v", in, err)
		}
	}
}

func TestStateCodeForName(t *testing.T) {
	if StateCodeForName(" utah ") != "UT" || StateCodeForName("New Mexico") != "NM" || StateCodeForName("Bahrain") != "" {
		t.Fatal("state map")
	}
}

func TestListingCapsFieldLength(t *testing.T) {
	huge := strings.Repeat("A", 1<<20)
	in := `<div class="t-event"><span class="t-event-title">UT - ` + huge + ` - City</span></div>`
	ev, err := ParseEventListing(strings.NewReader(in))
	if err != nil || len(ev) != 1 {
		t.Fatalf("ev=%d err=%v", len(ev), err)
	}
	if len(ev[0].Title) > maxListingFieldBytes {
		t.Fatalf("title len %d", len(ev[0].Title))
	}
}

func TestListingCapsRowCount(t *testing.T) {
	row := `<div class="t-event"><span class="t-event-title">UT - X - Y</span></div>`
	ev, _ := ParseEventListing(strings.NewReader(strings.Repeat(row, maxListingEvents+50)))
	if len(ev) > maxListingEvents {
		t.Fatalf("rows %d", len(ev))
	}
}

func TestPortalLinkAllowlist(t *testing.T) {
	cases := map[string]string{
		"https://vgagolf.org/app/find-events":            "https://vgagolf.org/app/find-events",
		"/app/past-tournaments/12?x=1#f":                 "https://vgagolf.org/app/past-tournaments/12",
		"https://www.golfgenius.com/sso_gg?token=secret": "",
		"http://vgagolf.org/app/x":                       "",
		"https://user:pw@vgagolf.org/app/x":              "",
		"https://vgagolf.org/state-events/":              "",
		"javascript:alert(1)":                            "",
	}
	for in, want := range cases {
		if got := portalLink(in); got != want {
			t.Errorf("portalLink(%q) = %q want %q", in, got, want)
		}
	}
}
