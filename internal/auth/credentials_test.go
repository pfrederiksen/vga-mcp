package auth

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCredentialsRedaction(t *testing.T) {
	c := Credentials{Email: "member@example.com", Password: "super-secret-password"}
	s := fmt.Sprintf("%v", c)
	gs := fmt.Sprintf("%#v", c)
	if strings.Contains(s, "super-secret-password") || strings.Contains(gs, "super-secret-password") {
		t.Fatalf("password leaked: %s / %s", s, gs)
	}
	if strings.Contains(s, "member@example.com") {
		t.Fatalf("full email leaked: %s", s)
	}
	lv := c.LogValue()
	if lv.Kind() != slog.KindGroup {
		t.Fatalf("expected group log value")
	}
}

func TestRefuseWorldReadableSecrets(t *testing.T) {
	t.Setenv("VGA_EMAIL", "")
	t.Setenv("VGA_PASSWORD", "")
	t.Setenv("VGA_SECRETS_KEY", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "secrets")
	if err := os.WriteFile(path, []byte("VGA_EMAIL=a@example.com\nVGA_PASSWORD=x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadCredentials(path)
	if err == nil {
		t.Fatal("expected refusal of world-readable secrets")
	}
	if !strings.Contains(err.Error(), "permissions") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadCredentialsMode600(t *testing.T) {
	t.Setenv("VGA_EMAIL", "")
	t.Setenv("VGA_PASSWORD", "")
	t.Setenv("VGA_SECRETS_KEY", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "secrets")
	if err := os.WriteFile(path, []byte("VGA_EMAIL=a@example.com\nVGA_PASSWORD=x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := LoadCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Email != "a@example.com" {
		t.Fatalf("%+v", c)
	}
}
