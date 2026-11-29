package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// PersistentJar is a cookie jar that can be saved/loaded from disk (mode 0600).
type PersistentJar struct {
	mu   sync.Mutex
	jar  http.CookieJar
	path string
}

type storedCookie struct {
	Name     string    `json:"name"`
	Value    string    `json:"value"`
	Path     string    `json:"path"`
	Domain   string    `json:"domain"`
	Expires  time.Time `json:"expires,omitempty"`
	Secure   bool      `json:"secure"`
	HTTPOnly bool      `json:"http_only"`
}

// NewPersistentJar creates a jar optionally backed by path.
func NewPersistentJar(path string) (*PersistentJar, error) {
	j, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	pj := &PersistentJar{jar: j, path: path}
	if path != "" {
		if err := pj.Load(); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return pj, nil
}

// Cookies implements http.CookieJar.
func (p *PersistentJar) Cookies(u *url.URL) []*http.Cookie {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.jar.Cookies(u)
}

// SetCookies implements http.CookieJar.
func (p *PersistentJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.jar.SetCookies(u, cookies)
}

// Load reads cookies from disk.
func (p *PersistentJar) Load() error {
	if p.path == "" {
		return nil
	}
	data, err := os.ReadFile(p.path) // #nosec G304
	if err != nil {
		return err
	}
	var stored []storedCookie
	if err := json.Unmarshal(data, &stored); err != nil {
		return err
	}
	byHost := make(map[string][]*http.Cookie)
	for _, sc := range stored {
		c := &http.Cookie{
			Name:     sc.Name,
			Value:    sc.Value,
			Path:     sc.Path,
			Domain:   sc.Domain,
			Expires:  sc.Expires,
			Secure:   sc.Secure,
			HttpOnly: sc.HTTPOnly,
		}
		host := sc.Domain
		if host == "" {
			host = "vgagolf.org"
		}
		byHost[host] = append(byHost[host], c)
	}
	for host, cookies := range byHost {
		u, err := url.Parse("https://" + host + "/")
		if err != nil {
			continue
		}
		p.jar.SetCookies(u, cookies)
	}
	return nil
}

// Save writes cookies for vgagolf.org to disk with mode 0600; dirs are 0700.
func (p *PersistentJar) Save() error {
	if p.path == "" {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	u, _ := url.Parse("https://vgagolf.org/")
	cookies := p.jar.Cookies(u)
	stored := make([]storedCookie, 0, len(cookies))
	for _, c := range cookies {
		stored = append(stored, storedCookie{
			Name:     c.Name,
			Value:    c.Value,
			Path:     c.Path,
			Domain:   c.Domain,
			Expires:  c.Expires,
			Secure:   c.Secure,
			HTTPOnly: c.HttpOnly,
		})
	}
	data, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(p.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Tighten dir perms if broader than 0700.
	if err := tightenDirPerms(dir, 0o700); err != nil {
		return err
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, p.path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Chmod(p.path, 0o600); err != nil {
		return err
	}
	return EnsureMode600(p.path)
}

// Path returns the jar file path.
func (p *PersistentJar) Path() string {
	return p.path
}

// EnsureMode600 checks the jar file mode when it exists and fixes if broader.
func EnsureMode600(path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	if fi.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(path, 0o600); err != nil {
			return fmt.Errorf("cookie jar permissions too open (%v) and chmod failed: %w", fi.Mode().Perm(), err)
		}
		fi, err = os.Stat(path)
		if err != nil {
			return err
		}
		if fi.Mode().Perm()&0o077 != 0 {
			return fmt.Errorf("cookie jar permissions too open: %v", fi.Mode().Perm())
		}
	}
	return nil
}

func tightenDirPerms(dir string, mode os.FileMode) error {
	fi, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if fi.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(dir, mode); err != nil {
			return fmt.Errorf("directory permissions too open (%v): %w", fi.Mode().Perm(), err)
		}
	}
	return nil
}
