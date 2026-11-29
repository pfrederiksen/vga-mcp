package httputil

import (
	"context"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pfrederiksen/vga-mcp/internal/version"
)

const (
	DefaultMinInterval           = 1500 * time.Millisecond
	DefaultTimeout               = 30 * time.Second
	DefaultTLSHandshakeTimeout   = 10 * time.Second
	DefaultResponseHeaderTimeout = 15 * time.Second
	DefaultDialTimeout           = 10 * time.Second
	MaxBodyBytes                 = 10 << 20 // 10 MiB
	MaxRedirects                 = 10
	maxRetries                   = 4
)

// Client is a polite HTTP client with minimum spacing and retry/backoff.
type Client struct {
	HTTP        *http.Client
	UserAgent   string
	MinInterval time.Duration

	mu      sync.Mutex
	lastReq time.Time
}

// NewTransport returns an http.Transport with explicit timeouts.
func NewTransport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   DefaultDialTimeout,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   DefaultTLSHandshakeTimeout,
		ResponseHeaderTimeout: DefaultResponseHeaderTimeout,
		ExpectContinueTimeout: 1 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          10,
		ForceAttemptHTTP2:     true,
	}
}

// New creates a Client with the default User-Agent, timeouts, and spacing.
func New() *Client {
	return &Client{
		HTTP: &http.Client{
			Transport: NewTransport(),
			Timeout:   DefaultTimeout,
			CheckRedirect: func(_ *http.Request, via []*http.Request) error {
				if len(via) >= MaxRedirects {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
		UserAgent:   version.UserAgent(),
		MinInterval: DefaultMinInterval,
	}
}

// NewWithHTTP creates a Client wrapping an existing http.Client (for tests).
func NewWithHTTP(hc *http.Client) *Client {
	c := New()
	c.HTTP = hc
	c.MinInterval = 0
	return c
}

// Do performs req after enforcing spacing, with retries on 429/5xx.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		c.wait()
		// Clone request for retries when body is present.
		r := req
		if attempt > 0 && req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			r = req.Clone(req.Context())
			r.Body = body
		}
		resp, err := c.HTTP.Do(r)
		if err != nil {
			lastErr = err
			if attempt == maxRetries {
				return nil, err
			}
			if err := sleepCtx(req.Context(), backoff(attempt, 0)); err != nil {
				return nil, err
			}
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			ra := parseRetryAfter(resp.Header.Get("Retry-After"))
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, MaxBodyBytes))
			_ = resp.Body.Close()
			if attempt == maxRetries {
				return nil, fmt.Errorf("upstream status %d after retries", resp.StatusCode)
			}
			if err := sleepCtx(req.Context(), backoff(attempt, ra)); err != nil {
				return nil, err
			}
			continue
		}
		// Wrap body with a size limit for callers that read it.
		resp.Body = &limitedReadCloser{r: io.LimitReader(resp.Body, MaxBodyBytes), c: resp.Body}
		return resp, nil
	}
	return nil, lastErr
}

// Get is a convenience GET.
func (c *Client) Get(url string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}

// GetContext is a convenience GET with context.
func (c *Client) GetContext(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}

// ReadBody reads up to MaxBodyBytes from r.
func ReadBody(r io.Reader) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, MaxBodyBytes))
}

type limitedReadCloser struct {
	r io.Reader
	c io.Closer
}

func (l *limitedReadCloser) Read(p []byte) (int, error) { return l.r.Read(p) }
func (l *limitedReadCloser) Close() error               { return l.c.Close() }

func (c *Client) wait() {
	if c.MinInterval <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	elapsed := time.Since(c.lastReq)
	if elapsed < c.MinInterval {
		time.Sleep(c.MinInterval - elapsed)
	}
	c.lastReq = time.Now()
}

func backoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return retryAfter
	}
	base := 500 * time.Millisecond
	d := time.Duration(float64(base) * math.Pow(2, float64(attempt)))
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		d := time.Until(t)
		if d > 0 {
			return d
		}
	}
	return 0
}
