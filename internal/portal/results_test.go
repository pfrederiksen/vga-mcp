package portal

import (
	"strings"
	"testing"
)

func TestParseTournamentResults(t *testing.T) {
	html := fixture(t, "member_past_tournament.html")
	res, err := ParseTournamentResults(strings.NewReader(html), "123", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Name == "" {
		t.Fatal("expected name")
	}
	if len(res.Rounds) == 0 || len(res.Rounds[0].Players) == 0 {
		t.Fatalf("%+v", res)
	}
	if res.Rounds[0].Players[0].Name == "" {
		t.Fatal("empty player")
	}
}
