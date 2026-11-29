package auth

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestJarSaveMode600AndDir700(t *testing.T) {
	dir := t.TempDir()
	// Intentionally create a too-open dir; Save should tighten.
	subdir := filepath.Join(dir, "share")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(subdir, "cookies.json")
	jar, err := NewPersistentJar(path)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("https://vgagolf.org/")
	jar.SetCookies(u, []*http.Cookie{{Name: "veteran_golfers_association_session", Value: "abc", Path: "/"}})
	if err := jar.Save(); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("jar perms %v", fi.Mode().Perm())
	}
	di, err := os.Stat(subdir)
	if err != nil {
		t.Fatal(err)
	}
	if di.Mode().Perm()&0o077 != 0 {
		t.Fatalf("dir perms %v", di.Mode().Perm())
	}
}
