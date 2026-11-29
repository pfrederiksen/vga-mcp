package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	DefaultConfigDirName = "vga-mcp"
	DefaultDataDirName   = "vga-mcp"
	SecretsFileName      = "secrets"
	CookieJarFileName    = "cookies.json"
	SnapshotFileName     = "snapshot.json"
)

// Expand expands a leading ~/ to the user home directory.
func Expand(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("home directory: %w", err)
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

// DefaultConfigDir returns ~/.config/vga-mcp.
func DefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", DefaultConfigDirName), nil
}

// DefaultDataDir returns ~/.local/share/vga-mcp.
func DefaultDataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", DefaultDataDirName), nil
}

// DefaultSecretsPath returns ~/.config/vga-mcp/secrets.
func DefaultSecretsPath() (string, error) {
	dir, err := DefaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, SecretsFileName), nil
}

// DefaultCookieJarPath returns ~/.local/share/vga-mcp/cookies.json.
func DefaultCookieJarPath() (string, error) {
	dir, err := DefaultDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, CookieJarFileName), nil
}

// EnsureDir creates dir with the given mode if it does not exist, then
// tightens permissions if the directory is broader than mode.
func EnsureDir(dir string, mode os.FileMode) error {
	if err := os.MkdirAll(dir, mode); err != nil {
		return err
	}
	fi, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if fi.Mode().Perm()&^mode != 0 || fi.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(dir, mode); err != nil {
			return fmt.Errorf("tighten dir perms: %w", err)
		}
	}
	return nil
}
