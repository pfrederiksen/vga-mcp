package portal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseMemberListAjax(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "memberlist_ajax.json"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := ParseMemberListAjax(strings.NewReader(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Data) != 2 || res.RecordsTotal != 3 || res.RecordsFiltered != 2 {
		t.Fatalf("%+v", res)
	}
	if res.Data[0] != (MemberMatch{Name: "Sample Golfer", Handicap: "12.4", Flight: "Senior A"}) {
		t.Fatalf("%+v", res.Data[0])
	}
}

func TestParseMemberListAjaxArrayShape(t *testing.T) {
	res, err := ParseMemberListAjax(strings.NewReader(`{"draw":1,"recordsTotal":1,"recordsFiltered":1,"data":[["Demo Player","15.1","B"]]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Data) != 1 || res.Data[0].Name != "Demo Player" {
		t.Fatalf("%+v", res)
	}
}
