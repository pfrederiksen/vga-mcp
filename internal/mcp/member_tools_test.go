package mcp

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	mcplib "github.com/mark3labs/mcp-go/mcp"

	"github.com/pfrederiksen/vga-mcp/internal/auth"
	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
	"github.com/pfrederiksen/vga-mcp/internal/portal"
	"github.com/pfrederiksen/vga-mcp/internal/scraper"
)

func TestMemberToolHandlers(t *testing.T) {
	loginHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_login.html"))
	dashHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_dashboard.html"))
	pastHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_past_tournament.html"))
	lbHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_leaderboard.html"))
	ajax, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "memberlist_ajax.json"))

	mux := http.NewServeMux()
	mux.HandleFunc("/app/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write(loginHTML)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "1", Path: "/"})
		http.Redirect(w, r, "/app/dashboard", http.StatusFound)
	})
	mux.HandleFunc("/app/dashboard", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(dashHTML)
	})
	mux.HandleFunc("/app/past-tournaments/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(pastHTML)
	})
	mux.HandleFunc("/app/member-leaderboards", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(lbHTML)
	})
	mux.HandleFunc("/app/memberlist-ajax", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(ajax)
	})
	mux.HandleFunc("/state-events/", serveFix(t, "state_events.html"))
	hs := httptest.NewServer(mux)
	defer hs.Close()

	jar, _ := auth.NewPersistentJar("")
	sess := auth.NewSession(&auth.Credentials{Email: "member@example.com", Password: "secret"}, jar, hs.URL)
	if err := sess.Login(); err != nil {
		t.Fatal(err)
	}

	dataDir := t.TempDir()
	s := &Server{
		Cfg: Config{
			DataDir:            dataDir,
			EnableLookupMember: true,
		},
		Cache:    cache.New(),
		Scraper:  scraper.NewClient(httputil.NewWithHTTP(hs.Client()), cache.New()),
		Session:  sess,
		Portal:   portal.NewClient(sess, cache.New()),
		Snapshot: mustSnap(t, dataDir),
	}
	s.Scraper.BaseState = hs.URL + "/state-events/"

	mustOK := func(t *testing.T, res *mcplib.CallToolResult) {
		t.Helper()
		if res.IsError {
			t.Fatalf("%+v", res)
		}
	}

	mustOK(t, call(t, s.handleAuthStatus, nil))
	mustOK(t, call(t, s.handleMyProfileSummary, nil))
	mustOK(t, call(t, s.handleMyStats, nil))
	mustOK(t, call(t, s.handleMyRankings, map[string]any{}))
	mustOK(t, call(t, s.handleMyHandicapHistory, nil))
	mustOK(t, call(t, s.handleMyRecentScores, nil))
	mustOK(t, call(t, s.handleMyTournamentHistory, map[string]any{"page": "1"}))
	mustOK(t, call(t, s.handleMyUpcomingEvents, nil))
	mustOK(t, call(t, s.handleTournamentResults, map[string]any{"tournament_id": "99"}))
	mustOK(t, call(t, s.handleLeaderboards, map[string]any{"kind": "rankings"}))
	mustOK(t, call(t, s.handleLookupMember, map[string]any{"name": "Sample"}))
}
