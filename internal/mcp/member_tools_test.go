package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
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

	// Fake Golf Genius: /sso_gg redirects to a public event site.
	var ggHits int
	gg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sso_gg" || r.Method != http.MethodGet || r.Header.Get("Cookie") != "" {
			http.Error(w, "unexpected", http.StatusBadRequest)
			return
		}
		ggHits++
		ids := map[string]string{"u1": "13000000000000000001", "u2": "13000000000000000002", "u3": "13000000000000000003"}
		tok := strings.TrimPrefix(strings.TrimSuffix(r.URL.Query().Get("token"), "=="), "SYNTHETIC-FIXTURE-TOKEN-")
		id, ok := ids[tok]
		if !ok {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		http.Redirect(w, r, "/websites/"+id, http.StatusFound)
	}))
	defer gg.Close()
	findHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_find_events.html"))
	findHTML = []byte(strings.ReplaceAll(string(findHTML), "https://www.golfgenius.com", gg.URL))
	resultsHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_view_results.html"))
	mux.HandleFunc("/app/find-events", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(findHTML)
	})
	mux.HandleFunc("/app/view-results", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(resultsHTML)
	})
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
	ggURL, _ := url.Parse(gg.URL)
	if err := s.Portal.Resolver.UseLoopbackForTest(ggURL.Host); err != nil {
		t.Fatal(err)
	}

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

	// find_events: UT in March, sorted by date, with resolved public links.
	res := call(t, s.handleFindEvents, map[string]any{"state": "ut", "date_from": "2027-03-01", "date_to": "2027-03-31"})
	mustOK(t, res)
	var fe struct {
		Total  int                   `json:"total"`
		Events []portal.ListingEvent `json:"events"`
	}
	decodeResult(t, res, &fe)
	if fe.Total != 3 || len(fe.Events) != 3 {
		t.Fatalf("find_events = %+v", fe)
	}
	wantDates := []string{"2027-03-05", "2027-03-06", "2027-03-07"}
	for i, e := range fe.Events {
		if e.Date != wantDates[i] {
			t.Fatalf("not date sorted: %+v", fe.Events)
		}
		if !strings.HasPrefix(e.EventURL, "http://"+ggURL.Host+"/websites/1300000000000000000") {
			t.Fatalf("event %d url = %q note=%q", i, e.EventURL, e.LinkNote)
		}
	}
	if text := resultText(res); strings.Contains(text, "token") || strings.Contains(text, "SYNTHETIC-FIXTURE-TOKEN") || strings.Contains(text, "sso_gg") {
		t.Fatalf("sso token leaked: %s", text)
	}
	hitsAfterFirst := ggHits
	mustOK(t, call(t, s.handleFindEvents, map[string]any{"state": "UT", "date_from": "2027-03-01", "date_to": "2027-03-31"}))
	if ggHits != hitsAfterFirst {
		t.Fatalf("event links were not cached (%d -> %d)", hitsAfterFirst, ggHits)
	}
	noLinks := call(t, s.handleFindEvents, map[string]any{"state": "NV", "resolve_links": "false"})
	mustOK(t, noLinks)
	if strings.Contains(resultText(noLinks), "event_url") {
		t.Fatal("resolve_links=false still resolved")
	}
	if r := call(t, s.handleFindEvents, map[string]any{"state": "UT", "resolve_links": "maybe"}); !r.IsError {
		t.Fatal("expected resolve_links validation error")
	}

	// find_results: newest first, with ids usable by tournament_results.
	rr := call(t, s.handleFindResults, map[string]any{"state": "NV"})
	mustOK(t, rr)
	var fr struct {
		Total   int                   `json:"total"`
		Results []portal.ListingEvent `json:"results"`
	}
	decodeResult(t, rr, &fr)
	if fr.Total != 2 || fr.Results[0].Date != "2026-11-02" || fr.Results[0].ResultID != "12000000000000000001" ||
		fr.Results[0].PortalURL != "https://vgagolf.org/app/past-tournaments/12000000000000000001" {
		t.Fatalf("find_results = %+v", fr)
	}
	mustOK(t, call(t, s.handleTournamentResults, map[string]any{"tournament_id": fr.Results[0].ResultID}))

	// No member tool output may carry credentials, CSRF tokens, SSO tokens,
	// profile ids or the street address.
	var all strings.Builder
	for _, c := range []struct {
		h    func(context.Context, mcplib.CallToolRequest) (*mcplib.CallToolResult, error)
		args map[string]any
	}{
		{s.handleAuthStatus, nil}, {s.handleMyProfileSummary, nil}, {s.handleMyStats, nil},
		{s.handleMyRankings, nil}, {s.handleMyHandicapHistory, nil}, {s.handleMyRecentScores, nil},
		{s.handleMyTournamentHistory, nil}, {s.handleMyUpcomingEvents, nil},
		{s.handleTournamentResults, map[string]any{"tournament_id": "12000000000000000001"}},
		{s.handleLeaderboards, map[string]any{"kind": "rankings"}},
		{s.handleLookupMember, map[string]any{"name": "Sample"}},
		{s.handleFindEvents, map[string]any{"state": "all"}},
		{s.handleFindResults, map[string]any{"state": "all"}},
	} {
		all.WriteString(resultText(call(t, c.h, c.args)))
	}
	out := all.String()
	for _, bad := range []string{"member@example.com", "secret", "synthetic-csrf", "_token", "sso_gg",
		"SYNTHETIC-FIXTURE-TOKEN", "view-user", "10001", "Fixture Lane", "01/02/2020"} {
		if strings.Contains(out, bad) {
			t.Errorf("member tool output contains %q", bad)
		}
	}
}

func TestFindToolsValidateInput(t *testing.T) {
	jar, _ := auth.NewPersistentJar("")
	sess := auth.NewSession(&auth.Credentials{Email: "member@example.com", Password: "secret"}, jar, "http://127.0.0.1:1")
	s := &Server{Session: sess, Portal: portal.NewClient(sess, cache.New())}
	bad := []map[string]any{
		{},
		{"state": "Utah"},
		{"state": "U1"},
		{"state": "UT", "date_from": "03/05/2027"},
		{"state": "UT", "date_to": "2027-13-01"},
		{"state": "UT", "query": strings.Repeat("x", 500)},
		{"state": "UT", "limit": "51"},
		{"state": "UT", "limit": "-1"},
		{"state": "UT", "resolve_links": "sometimes"},
	}
	for _, a := range bad {
		if r := call(t, s.handleFindEvents, a); !r.IsError {
			t.Errorf("find_events accepted %v", a)
		}
	}
	for _, a := range []map[string]any{{}, {"state": "NV", "page": "0"}, {"state": "NV", "page_size": "101"}, {"state": "NV", "page": "abc"}} {
		if r := call(t, s.handleFindResults, a); !r.IsError {
			t.Errorf("find_results accepted %v", a)
		}
	}
	for _, id := range []string{"", "12a", "../1", strings.Repeat("1", 26)} {
		if r := call(t, s.handleTournamentResults, map[string]any{"tournament_id": id}); !r.IsError {
			t.Errorf("tournament_results accepted %q", id)
		}
	}
}

func resultText(res *mcplib.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(mcplib.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func decodeResult(t *testing.T, res *mcplib.CallToolResult, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(resultText(res)), v); err != nil {
		t.Fatalf("decode: %v: %s", err, resultText(res))
	}
}
