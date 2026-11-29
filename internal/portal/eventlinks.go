package portal

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
	"github.com/pfrederiksen/vga-mcp/internal/version"
)

// Golf Genius hosts VGA's per-event sites. The member portal's "Register"
// button is a single-sign-on link (https://www.golfgenius.com/sso_gg?token=…)
// that redirects to the event's public site. The resolver below makes ONE
// GET to that link without following redirects and keeps only the public
// event-site path from the Location header. It never follows the redirect,
// never sends cookies, never returns or logs the token, and never touches
// registration, payment or account pages.
const (
	golfGeniusHost   = "www.golfgenius.com"
	golfGeniusSSO    = "/sso_gg"
	eventLinkTTL     = 7 * 24 * time.Hour
	eventLinkSpacing = 400 * time.Millisecond
)

var golfGeniusEventPath = regexp.MustCompile(`^/(websites|pages)/(\d{5,25})/?$`)

// LinkResolver turns SSO links into stable public event-site URLs.
// The target host and scheme are fixed to https://www.golfgenius.com and can
// only be redirected to a loopback test server via UseLoopbackForTest.
type LinkResolver struct {
	HTTP  *http.Client
	Cache *cache.Cache

	host   string
	scheme string

	mu   sync.Mutex
	last time.Time
}

// UseLoopbackForTest points the resolver at a local httptest server
// ("127.0.0.1:port" or "localhost:port"). Any other host is refused.
func (r *LinkResolver) UseLoopbackForTest(hostport string) error {
	h, _, err := net.SplitHostPort(hostport)
	if err != nil {
		return fmt.Errorf("invalid test host")
	}
	if ip := net.ParseIP(h); h != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("test host must be loopback")
	}
	r.host, r.scheme = hostport, "http"
	return nil
}

// NewLinkResolver builds a resolver with no cookie jar and no redirect following.
func NewLinkResolver(c *cache.Cache) *LinkResolver {
	if c == nil {
		c = cache.New()
	}
	return &LinkResolver{
		HTTP: &http.Client{
			Transport: httputil.NewTransport(),
			Timeout:   httputil.DefaultTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		Cache:  c,
		host:   golfGeniusHost,
		scheme: "https",
	}
}

func (r *LinkResolver) validSSO(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid event link")
	}
	if u.Scheme != r.scheme || !strings.EqualFold(u.Host, r.host) || u.Path != golfGeniusSSO || u.User != nil {
		return nil, fmt.Errorf("unexpected event link host")
	}
	return u, nil
}

// Resolve returns https://www.golfgenius.com/websites/<id> (or /pages/<id>)
// for an SSO link. key is a stable cache key (e.g. date + title).
func (r *LinkResolver) Resolve(key, sso string) (string, error) {
	if r == nil {
		return "", fmt.Errorf("link resolver not configured")
	}
	v, err := r.Cache.Do("eventlink:"+key, eventLinkTTL, func() (any, error) {
		return r.resolveOnce(sso)
	})
	if err != nil {
		return "", err
	}
	return v.(string), nil
}

func (r *LinkResolver) pace() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if wait := eventLinkSpacing - time.Since(r.last); wait > 0 {
		time.Sleep(wait)
	}
	r.last = time.Now()
}

func (r *LinkResolver) resolveOnce(sso string) (string, error) {
	u, err := r.validSSO(sso)
	if err != nil {
		return "", err
	}
	r.pace()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("event link request failed")
	}
	req.Header.Set("User-Agent", version.UserAgent())
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	resp, err := r.HTTP.Do(req)
	if err != nil {
		// Never wrap the transport error: it would include the token URL.
		return "", fmt.Errorf("event link lookup failed")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 300 || resp.StatusCode > 399 {
		return "", fmt.Errorf("event link lookup returned status %d", resp.StatusCode)
	}
	loc, err := u.Parse(resp.Header.Get("Location"))
	if err != nil {
		return "", fmt.Errorf("event link redirect invalid")
	}
	if !strings.EqualFold(loc.Host, r.host) || loc.Scheme != r.scheme {
		return "", fmt.Errorf("event link redirected off-site")
	}
	m := golfGeniusEventPath.FindStringSubmatch(loc.Path)
	if m == nil {
		return "", fmt.Errorf("event has no public event site yet")
	}
	// Rebuild from the validated path only: no query, fragment or userinfo.
	return fmt.Sprintf("%s://%s/%s/%s", r.scheme, r.host, m[1], m[2]), nil
}
