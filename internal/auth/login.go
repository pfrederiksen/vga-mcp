package auth

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/pfrederiksen/vga-mcp/internal/httputil"
	"github.com/pfrederiksen/vga-mcp/internal/version"
)

const (
	AllowedHost   = "vgagolf.org"
	LoginPath     = "/app/login"
	DashboardPath = "/app/dashboard"
	LoginURL      = "https://vgagolf.org/app/login"
	DashboardURL  = "https://vgagolf.org/app/dashboard"
	maxRedirects  = 10
)

// Session manages read-only authenticated access to the VGA member portal.
type Session struct {
	Creds   *Credentials
	HTTP    *http.Client
	Jar     *PersistentJar
	BaseURL string // override for tests, default https://vgagolf.org
	Logger  *slog.Logger

	// LoginCooldown is how long to wait after a failed login before posting
	// credentials again (protects the account from lockout and avoids
	// hammering the portal). Zero means DefaultLoginCooldown.
	LoginCooldown time.Duration

	loginMu       sync.Mutex
	lastLoginFail time.Time
}

// DefaultLoginCooldown is the minimum gap between failed login attempts.
const DefaultLoginCooldown = 5 * time.Minute

// ErrLoginCoolingDown is returned while a previous login failure is recent.
var ErrLoginCoolingDown = fmt.Errorf("login recently failed; retrying later")

// NewSession builds a session. baseURL empty means production.
func NewSession(creds *Credentials, jar *PersistentJar, baseURL string) *Session {
	if baseURL == "" {
		baseURL = "https://vgagolf.org"
	}
	transport := httputil.NewTransport()
	hc := &http.Client{
		Transport: transport,
		Jar:       jar,
		Timeout:   httputil.DefaultTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("too many redirects")
			}
			return enforceRedirectSafety(req, via)
		},
	}
	return &Session{
		Creds:   creds,
		HTTP:    hc,
		Jar:     jar,
		BaseURL: strings.TrimRight(baseURL, "/"),
		Logger:  slog.Default(),
	}
}

// enforceRedirectSafety strips credentials/cookies when a redirect leaves the
// original host (including port), and refuses to carry a login POST off-origin.
func enforceRedirectSafety(req *http.Request, via []*http.Request) error {
	if len(via) == 0 {
		return nil
	}
	orig := via[0]
	// Compare Host (name:port) so distinct loopback test servers are not treated as same-origin.
	origHost := strings.ToLower(orig.URL.Host)
	nextHost := strings.ToLower(req.URL.Host)
	origHostname := strings.ToLower(orig.URL.Hostname())
	nextHostname := strings.ToLower(req.URL.Hostname())
	sameOrigin := origHost == nextHost

	if !sameOrigin {
		// Off-origin redirect: never carry cookies or Authorization; drop body/form.
		req.Header.Del("Authorization")
		req.Header.Del("Cookie")
		req.Body = nil
		req.ContentLength = 0
		req.GetBody = nil
		if orig.Method == http.MethodPost {
			return fmt.Errorf("refusing off-host redirect of credential POST")
		}
	}

	// Login POST must stay on the same origin; production additionally requires https + AllowedHost.
	if orig.Method == http.MethodPost && strings.Contains(orig.URL.Path, LoginPath) {
		if !sameOrigin {
			return fmt.Errorf("refusing login redirect to foreign host")
		}
		if origHostname == AllowedHost {
			if req.URL.Scheme != "https" {
				return fmt.Errorf("refusing non-https login redirect")
			}
			if nextHostname != AllowedHost {
				return fmt.Errorf("refusing login redirect away from %s", AllowedHost)
			}
		}
	}
	return nil
}

func (s *Session) loginURL() string {
	return s.BaseURL + LoginPath
}

func (s *Session) dashboardURL() string {
	return s.BaseURL + DashboardPath
}

// Enabled reports whether member credentials are configured.
func (s *Session) Enabled() bool {
	return s != nil && s.Creds.Configured()
}

// ValidateCredentialDestination refuses non-HTTPS or non-vgagolf.org credential destinations.
func ValidateCredentialDestination(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid login URL")
	}
	if u.Scheme != "https" {
		return fmt.Errorf("credentials may only be sent over https")
	}
	host := strings.ToLower(u.Hostname())
	if host != AllowedHost {
		return fmt.Errorf("credentials may only be sent to %s", AllowedHost)
	}
	path := u.EscapedPath()
	if path != LoginPath && path != LoginPath+"/" {
		return fmt.Errorf("credentials may only be posted to %s", LoginPath)
	}
	return nil
}

// validateLoginDest enforces production host rules, or loopback-only for test BaseURL.
func (s *Session) validateLoginDest(dest string) error {
	if strings.Contains(s.BaseURL, AllowedHost) {
		return ValidateCredentialDestination(dest)
	}
	u, err := url.Parse(dest)
	if err != nil {
		return fmt.Errorf("invalid login URL")
	}
	host := strings.ToLower(u.Hostname())
	if host != "127.0.0.1" && host != "localhost" && host != AllowedHost {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return fmt.Errorf("refusing to send credentials to host %s", host)
		}
	}
	path := u.EscapedPath()
	if path != LoginPath && path != LoginPath+"/" {
		return fmt.Errorf("credentials may only be posted to %s", LoginPath)
	}
	return nil
}

// Login performs a CSRF-aware login POST. Credentials are only sent after
// destination validation. After a failure, further attempts are refused for
// LoginCooldown so bad credentials cannot trigger repeated POSTs.
func (s *Session) Login() error {
	if !s.Enabled() {
		return fmt.Errorf("credentials not configured")
	}
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	cooldown := s.LoginCooldown
	if cooldown <= 0 {
		cooldown = DefaultLoginCooldown
	}
	if !s.lastLoginFail.IsZero() && time.Since(s.lastLoginFail) < cooldown {
		return ErrLoginCoolingDown
	}
	if err := s.login(); err != nil {
		s.lastLoginFail = time.Now()
		return err
	}
	s.lastLoginFail = time.Time{}
	return nil
}

func (s *Session) login() error {

	req, err := http.NewRequest(http.MethodGet, s.loginURL(), nil)
	if err != nil {
		return RedactError("fetch login page failed", err)
	}
	req.Header.Set("User-Agent", version.UserAgent())

	resp, err := s.HTTP.Do(req)
	if err != nil {
		s.Logger.Info("login failed", "reason", "transport error")
		return RedactError("fetch login page failed", err)
	}
	defer resp.Body.Close()
	body, err := httputil.ReadBody(resp.Body)
	if err != nil {
		return RedactError("read login page failed", err)
	}
	token, err := parseCSRFToken(strings.NewReader(string(body)))
	if err != nil {
		return RedactError("parse login page failed", err)
	}

	dest := s.loginURL()
	if err := s.validateLoginDest(dest); err != nil {
		return err
	}

	form := url.Values{}
	form.Set("_token", token)
	form.Set("email", s.Creds.Email)
	form.Set("password", s.Creds.Password)
	// Remember Me off by default

	postReq, err := http.NewRequest(http.MethodPost, dest, strings.NewReader(form.Encode()))
	if err != nil {
		return RedactError("login request failed", err)
	}
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postReq.Header.Set("Referer", dest)
	postReq.Header.Set("User-Agent", version.UserAgent())

	postResp, err := s.HTTP.Do(postReq)
	if err != nil {
		s.Logger.Info("login failed", "reason", "transport error")
		return RedactError("login failed", err)
	}
	defer postResp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(postResp.Body, httputil.MaxBodyBytes))

	finalURL := ""
	if postResp.Request != nil && postResp.Request.URL != nil {
		finalURL = postResp.Request.URL.Path
	}
	if strings.Contains(finalURL, LoginPath) && postResp.StatusCode != http.StatusOK {
		s.Logger.Info("login failed")
		return fmt.Errorf("login failed")
	}
	if strings.HasSuffix(strings.TrimRight(finalURL, "/"), "/login") {
		ok, err := s.SessionValid()
		if err != nil || !ok {
			s.Logger.Info("login failed")
			return fmt.Errorf("login failed")
		}
	}

	if s.Jar != nil {
		if err := s.Jar.Save(); err != nil {
			s.Logger.Warn("could not persist cookie jar")
		}
	}
	return nil
}

func parseCSRFToken(r io.Reader) (string, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return "", fmt.Errorf("parse login html failed")
	}
	token, ok := doc.Find(`input[name="_token"]`).First().Attr("value")
	if !ok || token == "" {
		token, ok = doc.Find(`meta[name="csrf-token"]`).First().Attr("content")
	}
	if !ok || token == "" {
		return "", fmt.Errorf("csrf token not found")
	}
	return token, nil
}

// SessionValid returns true if GET dashboard does not redirect to login.
func (s *Session) SessionValid() (bool, error) {
	if !s.Enabled() {
		return false, nil
	}
	req, err := http.NewRequest(http.MethodGet, s.dashboardURL(), nil)
	if err != nil {
		return false, RedactError("session check failed", err)
	}
	req.Header.Set("User-Agent", version.UserAgent())
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return false, RedactError("session check failed", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, httputil.MaxBodyBytes))
	if resp.Request != nil && resp.Request.URL != nil {
		path := resp.Request.URL.Path
		if strings.Contains(path, LoginPath) {
			return false, nil
		}
	}
	return resp.StatusCode == http.StatusOK, nil
}

// Get fetches a member page with auto-login refresh on redirect to /app/login.
// Only GET is used for member pages. path must be a relative portal path
// (e.g. /app/dashboard); absolute foreign URLs are rejected (SSRF guard).
func (s *Session) Get(path string) (*http.Response, error) {
	if !s.Enabled() {
		return nil, fmt.Errorf("member mode not enabled")
	}
	rawURL, err := s.resolveMemberURL(path)
	if err != nil {
		return nil, err
	}

	resp, err := s.doGet(rawURL)
	if err != nil {
		return nil, RedactError("member request failed", err)
	}
	if redirectedToLogin(resp) {
		_ = resp.Body.Close()
		s.Logger.Info("session expired")
		if err := s.Login(); err != nil {
			return nil, err
		}
		return s.doGet(rawURL)
	}
	return resp, nil
}

func (s *Session) resolveMemberURL(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("empty path")
	}
	if strings.Contains(path, "://") {
		u, err := url.Parse(path)
		if err != nil {
			return "", fmt.Errorf("invalid URL")
		}
		base, err := url.Parse(s.BaseURL)
		if err != nil {
			return "", fmt.Errorf("invalid base URL")
		}
		if !strings.EqualFold(u.Hostname(), base.Hostname()) {
			return "", fmt.Errorf("refusing absolute URL to foreign host")
		}
		if strings.Contains(strings.ToLower(u.Hostname()), "golfgenius") {
			return "", fmt.Errorf("golfgenius.com is out of scope")
		}
		path = u.RequestURI()
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	lower := strings.ToLower(path)
	for _, banned := range []string{
		"/app/register", "/app/pay", "/app/withdraw", "/app/edit",
		"/app/logout", "/app/benefits", "/app/manage-subscription",
		"/app/user-profile", "/app/view-user", "golfgenius",
	} {
		if strings.Contains(lower, banned) {
			return "", fmt.Errorf("path not allowed in read-only member mode")
		}
	}
	return s.BaseURL + path, nil
}

func (s *Session) doGet(rawURL string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, RedactError("member request failed", err)
	}
	req.Header.Set("User-Agent", version.UserAgent())
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return nil, RedactError("member request failed", err)
	}
	return resp, nil
}

func redirectedToLogin(resp *http.Response) bool {
	if resp == nil || resp.Request == nil || resp.Request.URL == nil {
		return false
	}
	return strings.Contains(resp.Request.URL.Path, LoginPath)
}

// Status describes member auth without secrets.
type Status struct {
	MemberModeEnabled bool `json:"member_mode_enabled"`
	SessionValid      bool `json:"session_valid"`
}

// AuthStatus probes session validity.
func (s *Session) AuthStatus() Status {
	st := Status{MemberModeEnabled: s.Enabled()}
	if !st.MemberModeEnabled {
		return st
	}
	ok, err := s.SessionValid()
	if err == nil && !ok {
		// No session yet (first call) or it expired: log in once and recheck.
		if s.Login() == nil {
			ok, err = s.SessionValid()
		}
	}
	st.SessionValid = err == nil && ok
	return st
}
