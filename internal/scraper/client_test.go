package scraper

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
)

func TestClientFetchStateEventsZeroIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><p>hello</p></body></html>`))
	}))
	defer srv.Close()

	c := NewClient(httputil.NewWithHTTP(srv.Client()), cache.New())
	c.BaseState = srv.URL
	_, err := c.FetchStateEvents()
	if err != ErrNoEvents {
		t.Fatalf("expected ErrNoEvents, got %v", err)
	}
}

func TestClientFetchStateEventsOK(t *testing.T) {
	html, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "state_events.html"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(html)
	}))
	defer srv.Close()

	c := NewClient(httputil.NewWithHTTP(srv.Client()), cache.New())
	c.BaseState = srv.URL
	events, err := c.FetchStateEvents()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatal("expected events")
	}
}

func TestClientFetchOthers(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/national-events/", serveFixture(t, "national_events.html"))
	mux.HandleFunc("/leaders/", serveFixture(t, "leaders.html"))
	mux.HandleFunc("/chapters/", serveFixture(t, "chapters.html"))
	mux.HandleFunc("/2025-nationals-final/", serveFixture(t, "nationals_results.html"))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := NewClient(httputil.NewWithHTTP(srv.Client()), cache.New())
	c.BaseNat = srv.URL + "/national-events/"
	c.BaseLead = srv.URL + "/leaders/"
	c.BaseChap = srv.URL + "/chapters/"
	c.BaseRes = srv.URL + "/2025-nationals-final/"

	if _, err := c.FetchNationalEvents(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FetchLeaders(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FetchChapters(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FetchNationalsResults(0); err != nil {
		t.Fatal(err)
	}
}

func serveFixture(t *testing.T, name string) http.HandlerFunc {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}
}

func TestSnapshotDiff(t *testing.T) {
	dir := t.TempDir()
	store, err := NewSnapshotStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	e1 := NewEvent("NV", "A", "d", "c", "raw1", "u")
	e2 := NewEvent("NV", "B", "d", "c", "raw2", "u")
	if err := store.Save("NV", FromEvents([]*Event{e1})); err != nil {
		t.Fatal(err)
	}
	prev, err := store.Load("NV")
	if err != nil {
		t.Fatal(err)
	}
	newer := DiffNew(prev, []*Event{e1, e2})
	if len(newer) != 1 || newer[0].ID != e2.ID {
		t.Fatalf("unexpected diff: %+v", newer)
	}
}
