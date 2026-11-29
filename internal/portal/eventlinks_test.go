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
	if err := r.UseLoopbackForTest(u.Host); err != nil {
		t.Fatal(err)
	}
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
	if got != "http://"+r.host+"/websites/13000000000000000009" {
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
		"ftp://" + r.host + "/sso_gg",
		"http://user:pw@" + r.host + "/sso_gg?token=x",
		"::not a url",
	} {
		if _, err := r.Resolve(bad, bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestResolveTransportErrorHidesToken(t *testing.T) {
	r := NewLinkResolver(cache.New())
	if err := r.UseLoopbackForTest("127.0.0.1:1"); err != nil {
		t.Fatal(err)
	}
	_, err := r.Resolve("k", "http://127.0.0.1:1/sso_gg?token=secret-token")
	if err == nil || strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("err = %v", err)
	}
}

func TestResolverDefaultsAndTestOverrideAreLocked(t *testing.T) {
	r := NewLinkResolver(nil)
	if r.host != "www.golfgenius.com" || r.scheme != "https" {
		t.Fatalf("defaults %s %s", r.scheme, r.host)
	}
	for _, bad := range []string{"evil.example:80", "10.0.0.5:8080", "vgagolf.org:443", "nohostport"} {
		if err := r.UseLoopbackForTest(bad); err == nil {
			t.Fatalf("accepted test host %q", bad)
		}
	}
	// Production resolver refuses anything but https://www.golfgenius.com/sso_gg.
	for _, bad := range []string{
		"http://www.golfgenius.com/sso_gg?token=x",
		"https://golfgenius.com/sso_gg?token=x",
		"https://www.golfgenius.com.evil.example/sso_gg?token=x",
		"https://www.golfgenius.com/register?token=x",
		"https://vgagolf.org/app/register",
	} {
		if _, err := r.validSSO(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if _, err := r.validSSO("https://www.golfgenius.com/sso_gg?token=abc"); err != nil {
		t.Fatal(err)
	}
}

func TestResolveRejectsSchemeDowngradeRedirect(t *testing.T) {
	r, base := testResolver(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Location", "https://"+req.Host+"/websites/13000000000000000001")
		w.WriteHeader(http.StatusFound)
	})
	if _, err := r.Resolve("k", base+"/sso_gg?token=t"); err == nil {
		t.Fatal("accepted scheme change in redirect")
	}
}
