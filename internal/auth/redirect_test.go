package auth

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginRedirectOffHostRefused(t *testing.T) {
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("evil host should not receive credential POST (method=%s cookie=%q)", r.Method, r.Header.Get("Cookie"))
		_, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer evil.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/app/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`<input name="_token" value="tok">`))
			return
		}
		http.Redirect(w, r, evil.URL+"/steal", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	jar, _ := NewPersistentJar("")
	sess := NewSession(&Credentials{Email: "a@example.com", Password: "secret"}, jar, srv.URL)
	err := sess.Login()
	if err == nil {
		t.Fatal("expected login to fail on off-host redirect")
	}
}

func TestValidateCredentialDestinationPath(t *testing.T) {
	if err := ValidateCredentialDestination("https://vgagolf.org/app/dashboard"); err == nil {
		t.Fatal("expected path rejection")
	}
	if err := ValidateCredentialDestination("https://vgagolf.org/app/login"); err != nil {
		t.Fatal(err)
	}
}

func TestSafeErrorNeverContainsPassword(t *testing.T) {
	err := RedactError("login failed", errors.New("password=secret-pass email=user@example.com"))
	if strings.Contains(err.Error(), "secret-pass") || strings.Contains(err.Error(), "user@example.com") {
		t.Fatalf("leaked: %v", err)
	}
	msg := SanitizeURLError(errors.New(`Get "https://x/?password=secret": boom`))
	if strings.Contains(msg, "secret") {
		t.Fatalf("leaked sanitize: %s", msg)
	}
}

func TestResolveMemberURLRejectsForeignAndBanned(t *testing.T) {
	sess := NewSession(&Credentials{Email: "a@example.com", Password: "x"}, nil, "https://vgagolf.org")
	if _, err := sess.resolveMemberURL("https://evil.example/app/dashboard"); err == nil {
		t.Fatal("expected foreign URL rejection")
	}
	for _, p := range []string{"/app/logout", "/app/benefits", "/app/manage-subscription", "/app/user-profile", "/app/view-user/1"} {
		if _, err := sess.resolveMemberURL(p); err == nil {
			t.Fatalf("expected ban for %s", p)
		}
	}
	u, err := sess.resolveMemberURL("/app/dashboard")
	if err != nil || u != "https://vgagolf.org/app/dashboard" {
		t.Fatalf("got %s err=%v", u, err)
	}
}
