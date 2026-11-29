package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
	"github.com/pfrederiksen/vga-mcp/internal/scraper"
)

func testServer(t *testing.T) (*Server, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/state-events/", serveFix(t, "state_events.html"))
	mux.HandleFunc("/national-events/", serveFix(t, "national_events.html"))
	mux.HandleFunc("/leaders/", serveFix(t, "leaders.html"))
	mux.HandleFunc("/chapters/", serveFix(t, "chapters.html"))
	mux.HandleFunc("/2025-nationals-final/", serveFix(t, "nationals_results.html"))
	srv := httptest.NewServer(mux)

	dataDir := t.TempDir()
	s := &Server{
		Cfg:      Config{DataDir: dataDir},
		Cache:    cache.New(),
		Scraper:  scraper.NewClient(httputil.NewWithHTTP(srv.Client()), cache.New()),
		Snapshot: mustSnap(t, dataDir),
	}
	s.Scraper.BaseState = srv.URL + "/state-events/"
	s.Scraper.BaseNat = srv.URL + "/national-events/"
	s.Scraper.BaseLead = srv.URL + "/leaders/"
	s.Scraper.BaseChap = srv.URL + "/chapters/"
	s.Scraper.BaseRes = srv.URL + "/2025-nationals-final/"
	return s, srv
}

func mustSnap(t *testing.T, dir string) *scraper.SnapshotStore {
	t.Helper()
	s, err := scraper.NewSnapshotStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func serveFix(t *testing.T, name string) http.HandlerFunc {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(b)
	}
}

func call(t *testing.T, h func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), args map[string]any) *mcp.CallToolResult {
	t.Helper()
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := h(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestPublicToolHandlers(t *testing.T) {
	s, srv := testServer(t)
	defer srv.Close()

	res := call(t, s.handleListStateEvents, map[string]any{"state": "NV"})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
	res = call(t, s.handleListStateEvents, map[string]any{"state": "all"})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
	res = call(t, s.handleListNationalEvents, map[string]any{})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
	res = call(t, s.handleSearchEvents, map[string]any{"query": "Chimera"})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
	events, err := s.Scraper.FetchStateEvents()
	if err != nil {
		t.Fatal(err)
	}
	res = call(t, s.handleGetEvent, map[string]any{"id": events[0].ID})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
	res = call(t, s.handleListNewEvents, map[string]any{"state": "NV"})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
	res = call(t, s.handleListLeaders, map[string]any{})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
	res = call(t, s.handleListChapters, map[string]any{"state": "NV"})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
	res = call(t, s.handleListNationalsResults, map[string]any{"year": "2025"})
	if res.IsError {
		t.Fatalf("%+v", res)
	}
}

func TestMemberToolsUnregisteredWithoutCreds(t *testing.T) {
	t.Setenv("VGA_EMAIL", "")
	t.Setenv("VGA_PASSWORD", "")
	dir := t.TempDir()
	srv, err := New(Config{
		DataDir:     dir,
		SecretsPath: filepath.Join(dir, "missing-secrets"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if srv.Session != nil && srv.Session.Enabled() {
		t.Fatal("member mode should be off")
	}
}

func TestIsLoopbackAddr(t *testing.T) {
	if !isLoopbackAddr("127.0.0.1:8080") {
		t.Fatal("expected loopback")
	}
	if isLoopbackAddr("0.0.0.0:8080") {
		t.Fatal("expected non-loopback")
	}
}
