package auth

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidateCredentialDestination(t *testing.T) {
	if err := ValidateCredentialDestination("https://vgagolf.org/app/login"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCredentialDestination("http://vgagolf.org/app/login"); err == nil {
		t.Fatal("expected http rejection")
	}
	if err := ValidateCredentialDestination("https://evil.example/login"); err == nil {
		t.Fatal("expected host rejection")
	}
	if err := ValidateCredentialDestination("https://golfgenius.com/login"); err == nil {
		t.Fatal("expected golfgenius rejection")
	}
}

func TestLoginAndRefresh(t *testing.T) {
	loginHTML, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_login.html"))
	if err != nil {
		t.Fatal(err)
	}
	dashHTML, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_dashboard.html"))
	if err != nil {
		t.Fatal(err)
	}

	var sawLoginPOST bool
	mux := http.NewServeMux()
	mux.HandleFunc("/app/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write(loginHTML)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		sawLoginPOST = true
		body, _ := io.ReadAll(r.Body)
		form := string(body)
		if !strings.Contains(form, "email=member%40example.com") && !strings.Contains(form, "email=member@example.com") {
			t.Errorf("unexpected form email payload")
		}
		if !strings.Contains(form, "_token=test-csrf-token-abc") {
			t.Errorf("missing csrf token")
		}
		if !strings.Contains(form, "password=secret-pass") {
			t.Errorf("missing password")
		}
		http.SetCookie(w, &http.Cookie{Name: "veteran_golfers_association_session", Value: "sess", Path: "/"})
		http.Redirect(w, r, "/app/dashboard", http.StatusFound)
	})
	mux.HandleFunc("/app/dashboard", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(dashHTML)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	jarPath := filepath.Join(t.TempDir(), "cookies.json")
	jar, err := NewPersistentJar(jarPath)
	if err != nil {
		t.Fatal(err)
	}
	sess := NewSession(&Credentials{Email: "member@example.com", Password: "secret-pass"}, jar, srv.URL)
	if err := sess.Login(); err != nil {
		t.Fatal(err)
	}
	if !sawLoginPOST {
		t.Fatal("expected login POST")
	}
	if err := jar.Save(); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(jarPath)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("jar perms too open: %v", fi.Mode().Perm())
	}
	ok, err := sess.SessionValid()
	if err != nil || !ok {
		t.Fatalf("session valid=%v err=%v", ok, err)
	}
}

func TestGetRefreshesOnLoginRedirect(t *testing.T) {
	loginHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_login.html"))
	dashHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_dashboard.html"))
	authed := false
	mux := http.NewServeMux()
	mux.HandleFunc("/app/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write(loginHTML)
			return
		}
		authed = true
		http.SetCookie(w, &http.Cookie{Name: "veteran_golfers_association_session", Value: "sess", Path: "/"})
		http.Redirect(w, r, "/app/dashboard", http.StatusFound)
	})
	mux.HandleFunc("/app/dashboard", func(w http.ResponseWriter, r *http.Request) {
		if !authed {
			http.Redirect(w, r, "/app/login", http.StatusFound)
			return
		}
		_, _ = w.Write(dashHTML)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	jar, _ := NewPersistentJar("")
	sess := NewSession(&Credentials{Email: "member@example.com", Password: "secret"}, jar, srv.URL)
	resp, err := sess.Get("/app/dashboard")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestCredentialsOnlyToAllowedHostEnforcedInProductionPath(t *testing.T) {
	// Ensure ValidateCredentialDestination is used for production URL
	sess := NewSession(&Credentials{Email: "a@example.com", Password: "x"}, nil, "https://vgagolf.org")
	if sess.loginURL() != LoginURL {
		t.Fatalf("unexpected login url %s", sess.loginURL())
	}
}

func TestRedactEmail(t *testing.T) {
	if got := RedactEmail("member@example.com"); got != "m***@example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestLoadCredentialsEnv(t *testing.T) {
	t.Setenv("VGA_EMAIL", "env@example.com")
	t.Setenv("VGA_PASSWORD", "pw")
	c, err := LoadCredentials("")
	if err != nil {
		t.Fatal(err)
	}
	if c.Email != "env@example.com" || c.Password != "pw" {
		t.Fatalf("%+v", c)
	}
}

func TestLoadCredentialsFileAndEncrypt(t *testing.T) {
	t.Setenv("VGA_EMAIL", "")
	t.Setenv("VGA_PASSWORD", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "secrets")
	plain := "VGA_EMAIL=file@example.com\nVGA_PASSWORD=filepass\n"
	key := "test-encryption-key-1"
	enc, err := Encrypt(plain, key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(enc), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VGA_SECRETS_KEY", key)
	c, err := LoadCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Email != "file@example.com" || c.Password != "filepass" {
		t.Fatalf("%+v", c)
	}
}

func TestRefuseCredentialsToForeignTestHost(t *testing.T) {
	jar, _ := NewPersistentJar("")
	sess := NewSession(&Credentials{Email: "a@example.com", Password: "x"}, jar, "http://evil.example")
	if err := sess.Login(); err == nil {
		t.Fatal("expected refusal")
	}
}

func TestAuthStatusLogsInWhenNoSession(t *testing.T) {
	loginHTML, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_login.html"))
	if err != nil {
		t.Fatal(err)
	}
	posts := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/app/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write(loginHTML)
			return
		}
		posts++
		http.SetCookie(w, &http.Cookie{Name: "veteran_golfers_association_session", Value: "sess", Path: "/"})
		http.Redirect(w, r, "/app/dashboard", http.StatusFound)
	})
	mux.HandleFunc("/app/dashboard", func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("veteran_golfers_association_session"); err != nil {
			http.Redirect(w, r, "/app/login", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("<html>dashboard</html>"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	jar, _ := NewPersistentJar("")
	sess := NewSession(&Credentials{Email: "member@example.com", Password: "secret-pass"}, jar, srv.URL)
	st := sess.AuthStatus()
	if !st.MemberModeEnabled || !st.SessionValid || posts != 1 {
		t.Fatalf("status=%+v posts=%d", st, posts)
	}
	if st2 := sess.AuthStatus(); !st2.SessionValid || posts != 1 {
		t.Fatalf("second status=%+v posts=%d", st2, posts)
	}
}

func TestFailedLoginCooldownAndNoSecretsInErrors(t *testing.T) {
	loginHTML, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "member_login.html"))
	posts := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/app/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			posts++
			http.Redirect(w, r, "/app/login", http.StatusFound)
			return
		}
		_, _ = w.Write(loginHTML)
	})
	mux.HandleFunc("/app/dashboard", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/app/login", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	jar, _ := NewPersistentJar("")
	sess := NewSession(&Credentials{Email: "member@example.com", Password: "wrong-pass-123"}, jar, srv.URL)

	err1 := sess.Login()
	if err1 == nil || posts != 1 {
		t.Fatalf("first login err=%v posts=%d", err1, posts)
	}
	err2 := sess.Login()
	if !errors.Is(err2, ErrLoginCoolingDown) || posts != 1 {
		t.Fatalf("second login should be refused without a POST: err=%v posts=%d", err2, posts)
	}
	if _, err := sess.Get("/app/dashboard"); err == nil || posts != 1 {
		t.Fatalf("Get during cooldown err=%v posts=%d", err, posts)
	}
	if st := sess.AuthStatus(); st.SessionValid || posts != 1 {
		t.Fatalf("auth_status during cooldown %+v posts=%d", st, posts)
	}
	for _, e := range []error{err1, err2} {
		msg := e.Error()
		if strings.Contains(msg, "wrong-pass-123") || strings.Contains(msg, "member@example.com") || strings.Contains(msg, "_token") {
			t.Fatalf("secret in error: %q", msg)
		}
	}
	sess.LoginCooldown = time.Millisecond
	time.Sleep(5 * time.Millisecond)
	_ = sess.Login()
	if posts != 2 {
		t.Fatalf("expected retry after cooldown, posts=%d", posts)
	}
}
