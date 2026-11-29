package scraper

import (
	"strings"
	"testing"
)

func TestParseChapters(t *testing.T) {
	chapters, err := ParseChapters(strings.NewReader(fixture(t, "chapters.html")))
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) < 3 {
		t.Fatalf("expected >=3 chapters, got %d", len(chapters))
	}
	nv := FilterChapters(chapters, "NV")
	if len(nv) != 1 {
		t.Fatalf("expected 1 NV chapter, got %d", len(nv))
	}
	if !strings.HasSuffix(nv[0].Email, "@example.com") {
		t.Fatalf("unexpected email %q", nv[0].Email)
	}
}
