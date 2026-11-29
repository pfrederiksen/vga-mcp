package mcp

import (
	"crypto/subtle"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestBearerAuthorizedConstantTime(t *testing.T) {
	if !bearerAuthorized("Bearer secret-token", "secret-token") {
		t.Fatal("expected auth")
	}
	if bearerAuthorized("Bearer wrong", "secret-token") {
		t.Fatal("expected reject")
	}
	if bearerAuthorized("Basic secret-token", "secret-token") {
		t.Fatal("expected reject non-bearer")
	}
	// Sanity: subtle still returns 1 for equal slices
	if subtle.ConstantTimeCompare([]byte("ab"), []byte("ab")) != 1 {
		t.Fatal("constant time compare broken")
	}
}

func TestNonLoopbackMemberModeRequiresToken(t *testing.T) {
	t.Setenv("VGA_EMAIL", "member@example.com")
	t.Setenv("VGA_PASSWORD", "pw")
	dir := t.TempDir()
	_, err := New(Config{
		DataDir:     dir,
		SecretsPath: filepath.Join(dir, "missing"),
		HTTPAddr:    "0.0.0.0:8080",
	})
	if err == nil {
		t.Fatal("expected refusal without bearer token")
	}
}

func TestServeHTTPRejectsNonLoopbackWithoutToken(t *testing.T) {
	t.Setenv("VGA_EMAIL", "")
	t.Setenv("VGA_PASSWORD", "")
	dir := t.TempDir()
	s, err := New(Config{DataDir: dir, SecretsPath: filepath.Join(dir, "missing"), HTTPAddr: "0.0.0.0:9"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ServeHTTP(); err == nil {
		t.Fatal("expected ServeHTTP to refuse non-loopback without token")
	}
}

func TestReadOnlyHTTPMethodsAndBannedPaths(t *testing.T) {
	roots := []string{
		filepath.Join("..", "auth"),
		filepath.Join("..", "portal"),
		filepath.Join("."),
	}
	postOK := regexp.MustCompile(`http\.MethodPost|MethodPost`)
	bannedURL := regexp.MustCompile(`(?i)(register|pay|withdraw|/edit|logout|benefits|manage-subscription|user-profile|view-user|golfgenius)`)
	methodMutating := regexp.MustCompile(`http\.Method(Put|Patch|Delete)|Method(Put|Patch|Delete)`)

	var files []string
	for _, root := range roots {
		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			if strings.HasSuffix(path, "_test.go") {
				return nil
			}
			if strings.HasSuffix(path, ".go") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	loginPostSeen := false
	for _, f := range files {
		b, err := os.ReadFile(f) // #nosec G304
		if err != nil {
			t.Fatal(err)
		}
		content := string(b)
		if methodMutating.MatchString(content) {
			t.Errorf("%s: mutating HTTP method found", f)
		}
		isLogin := strings.HasSuffix(f, filepath.Join("auth", "login.go"))
		if postOK.MatchString(content) {
			if isLogin {
				loginPostSeen = true
			} else {
				// Only login.go may POST.
				t.Errorf("%s: unexpected MethodPost outside login", f)
			}
		}
		// Allow comments mentioning banned paths, but not string literals used as URLs.
		for _, line := range strings.Split(content, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			// Skip the ban-list definitions themselves in login.go / this test.
			if strings.Contains(line, `"/app/`) && bannedURL.MatchString(line) &&
				(strings.Contains(line, "banned") || isLogin || strings.Contains(f, "security_test")) {
				continue
			}
			if strings.Contains(line, `"/app/`) && bannedURL.MatchString(line) &&
				!strings.Contains(line, "not allowed") &&
				!strings.Contains(line, "banned") {
				if !isLogin {
					t.Errorf("%s: suspicious banned path usage: %s", f, trimmed)
				}
			}
		}
	}
	if !loginPostSeen {
		t.Fatal("expected login POST in auth/login.go")
	}
}

func TestBearerMiddleware(t *testing.T) {
	token := "test-token-xyz"
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !bearerAuthorized(r.Header.Get("Authorization"), token) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})
	req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rr.Code)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	rr2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("status %d", rr2.Code)
	}
}

// Only the event-link resolver may reference Golf Genius, and only its
// single-sign-on path.
func TestGolfGeniusReferencesConfinedToResolver(t *testing.T) {
	for _, root := range []string{filepath.Join("..", "auth"), filepath.Join("..", "portal"), filepath.Join("..", "scraper"), "."} {
		_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			b, _ := os.ReadFile(path) // #nosec G304
			for _, line := range strings.Split(string(b), "\n") {
				tl := strings.TrimSpace(line)
				if strings.HasPrefix(tl, "//") {
					continue
				}
				if strings.Contains(tl, "golfgenius.com") || strings.Contains(tl, "sso_gg") {
					if filepath.Base(path) != "eventlinks.go" && !strings.Contains(tl, "out of scope") && !strings.Contains(tl, `"golfgenius"`) {
						t.Errorf("%s: Golf Genius reference outside resolver: %s", path, tl)
					}
				}
			}
			return nil
		})
	}
}
