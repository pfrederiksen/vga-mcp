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
	if len(res.Data) != 2 {
		t.Fatalf("%+v", res)
	}
	if res.Data[0].Name == "" {
		t.Fatal("empty name")
	}
}
