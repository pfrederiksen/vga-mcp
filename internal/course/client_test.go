package course

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
)

func TestNewNilWithoutKey(t *testing.T) {
	if New("", nil, nil) != nil {
		t.Fatal("expected nil")
	}
}

func TestSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(searchResult{
			Courses: []Info{{
				ID: 1, ClubName: "Sample Links", CourseName: "Sample Links",
				Location: Location{City: "Las Vegas", State: "NV"},
				Tees:     Tees{Male: []TeeInfo{{TeeName: "White", ParTotal: 72, SlopeRating: 128, CourseRating: 71.2, TotalYards: 6500}}},
			}},
		})
	}))
	defer srv.Close()

	c := New("test-key", httputil.NewWithHTTP(srv.Client()), cache.New())
	c.Base = srv.URL
	courses, err := c.Search("Sample Links 4.4.26", "Las Vegas", "NV")
	if err != nil {
		t.Fatal(err)
	}
	if len(courses) != 1 {
		t.Fatalf("%d", len(courses))
	}
}

func TestCleanCourseName(t *testing.T) {
	if got := CleanCourseName("Chimera Golf Club 4.4.26"); got != "Chimera Golf Club" {
		t.Fatalf("%q", got)
	}
}
