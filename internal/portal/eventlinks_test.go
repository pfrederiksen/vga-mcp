package portal

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/pfrederiksen/vga-mcp/internal/cache"
)

func testResolver(t *testing.T, h http.HandlerFunc) (*LinkResolver, string) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	r := NewLinkResolver(cache.New())
	r.BaseHost = u.Host
	r.Scheme = "http"
	return r, srv.URL
}

func TestResolveFollowsNothingAndKeepsOnlyPublicPath(t *testing.T) {
	var hits int
	r, base := testResolver(t, func(w http.ResponseWriter, req *http.Request) {
		hits++
		if req.URL.Path != "/sso_gg" {
			t.Errorf("followed redirect to %s", req.URL.Path)
		}
		if req.Header.Get("Cookie") != "" {
			t.Error("cookie sent")
		}
		http.Redirect(w, req, "/websites/13000000000000000009?ref=abc", http.StatusFound)
	})
	got, err := r.Resolve("k", base+"/sso_gg?token=secret-token")
	if err != nil {
		t.Fatal(err)
	}
	if got != "http://"+r.BaseHost+"/websites/13000000000000000009" {
		t.Fatal(got)
	}
	if _, err := r.Resolve("k", base+"/sso_gg?token=secret-token"); err != nil || hits != 1 {
		t.Fatalf("cache miss: hits=%d err=%v", hits, err)
	}
}

func TestResolveRejectsUnexpectedTargets(t *testing.T) {
	r, base := testResolver(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Query().Get("token") {
		case "offsite":
			http.Redirect(w, req, "https://evil.example/websites/1300000000", http.StatusFound)
		case "home":
			http.Redirect(w, req, "/", http.StatusFound)
		case "register":
			http.Redirect(w, req, "/register/13000000000", http.StatusFound)
		default:
			_, _ = w.Write([]byte("ok"))
		}
	})
	for _, c := range []string{"offsite", "home", "register", "ok"} {
		_, err := r.Resolve(c, base+"/sso_gg?token="+c)
		if err == nil {
			t.Fatalf("%s: expected error", c)
		}
		if strings.Contains(err.Error(), "token=") {
			t.Fatalf("%s: token in error: %v", c, err)
		}
	}
	for _, bad := range []string{
		"https://evil.example/sso_gg?token=x",
		base + "/websites/1?token=x",
		"ftp://" + r.BaseHost + "/sso_gg",
		"::not a url",
	} {
		if _, err := r.Resolve(bad, bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestResolveTransportErrorHidesToken(t *testing.T) {
	r := NewLinkResolver(cache.New())
	r.BaseHost = "127.0.0.1:1"
	r.Scheme = "http"
	_, err := r.Resolve("k", "http://127.0.0.1:1/sso_gg?token=secret-token")
	if err == nil || strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("err = %v", err)
	}
}
