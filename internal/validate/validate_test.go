package validate

import "testing"

func TestStateCode(t *testing.T) {
	if _, err := StateCode("NV"); err != nil {
		t.Fatal(err)
	}
	if _, err := StateCode("all"); err != nil {
		t.Fatal(err)
	}
	if _, err := StateCode("Nevada"); err == nil {
		t.Fatal("expected rejection")
	}
}

func TestDateAndYear(t *testing.T) {
	if _, err := DateYYYYMMDD("2025-11-29"); err != nil {
		t.Fatal(err)
	}
	if _, err := DateYYYYMMDD("11/29/2025"); err == nil {
		t.Fatal("expected rejection")
	}
	if _, err := Year("1999"); err == nil {
		t.Fatal("expected year range rejection")
	}
	if y, err := Year("2025"); err != nil || y != 2025 {
		t.Fatalf("%d %v", y, err)
	}
}

func TestPageBounds(t *testing.T) {
	if _, err := PageSize("101", 25, 100); err == nil {
		t.Fatal("expected page_size cap")
	}
	n, err := PageSize("50", 25, 100)
	if err != nil || n != 50 {
		t.Fatalf("%d %v", n, err)
	}
}

func TestTournamentAndKind(t *testing.T) {
	if _, err := TournamentID("abc"); err == nil {
		t.Fatal("expected numeric id")
	}
	if _, err := TournamentID("12345"); err != nil {
		t.Fatal(err)
	}
	if _, err := LeaderboardKind("rankings"); err != nil {
		t.Fatal(err)
	}
	if _, err := LeaderboardKind("stripe"); err == nil {
		t.Fatal("expected kind rejection")
	}
}

func TestQueryLength(t *testing.T) {
	long := make([]byte, MaxQueryLen+1)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := Query(string(long), true); err == nil {
		t.Fatal("expected query length rejection")
	}
}

func TestEventIDOrKey(t *testing.T) {
	if _, err := EventIDOrKey("abcdef12"); err != nil {
		t.Fatal(err)
	}
	if _, err := EventIDOrKey("../etc/passwd"); err == nil {
		t.Fatal("expected rejection")
	}
}
