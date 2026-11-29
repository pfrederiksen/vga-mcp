package scraper

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
)

// Client fetches and parses public VGA WordPress pages.
type Client struct {
	HTTP      *httputil.Client
	Cache     *cache.Cache
	BaseState string // override StateEventsURL for tests
	BaseNat   string
	BaseLead  string
	BaseChap  string
	BaseRes   string
}

// NewClient creates a public scraper client.
func NewClient(httpClient *httputil.Client, c *cache.Cache) *Client {
	if httpClient == nil {
		httpClient = httputil.New()
	}
	if c == nil {
		c = cache.New()
	}
	return &Client{
		HTTP:      httpClient,
		Cache:     c,
		BaseState: StateEventsURL,
		BaseNat:   NationalEventsURL,
		BaseLead:  LeadersURL,
		BaseChap:  ChaptersURL,
		BaseRes:   NationalsResultsURL,
	}
}

func (c *Client) fetch(url string, ttl time.Duration) ([]byte, error) {
	v, err := c.Cache.Do("GET:"+url, ttl, func() (any, error) {
		resp, err := c.HTTP.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
		}
		return httputil.ReadBody(resp.Body)
	})
	if err != nil {
		return nil, err
	}
	return v.([]byte), nil
}

// FetchStateEvents fetches and parses state events. Zero events is an error.
func (c *Client) FetchStateEvents() ([]*Event, error) {
	body, err := c.fetch(c.BaseState, EventsTTL)
	if err != nil {
		return nil, err
	}
	events, err := ParseStateEvents(bytes.NewReader(body), c.BaseState)
	if err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, ErrNoEvents
	}
	return MarkDuplicates(events), nil
}

// FetchNationalEvents fetches national championship listings.
func (c *Client) FetchNationalEvents() ([]NationalEvent, error) {
	body, err := c.fetch(c.BaseNat, EventsTTL)
	if err != nil {
		return nil, err
	}
	events, err := ParseNationalEvents(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, ErrNoEvents
	}
	return events, nil
}

// FetchLeaders fetches public leaders.
func (c *Client) FetchLeaders() ([]Leader, error) {
	body, err := c.fetch(c.BaseLead, StaticTTL)
	if err != nil {
		return nil, err
	}
	return ParseLeaders(bytes.NewReader(body))
}

// FetchChapters fetches published chapters.
func (c *Client) FetchChapters() ([]Chapter, error) {
	body, err := c.fetch(c.BaseChap, StaticTTL)
	if err != nil {
		return nil, err
	}
	return ParseChapters(bytes.NewReader(body))
}

// FetchNationalsResults fetches nationals results for a year (0 = default latest).
func (c *Client) FetchNationalsResults(year int) (*NationalsResults, error) {
	url := c.BaseRes
	if year > 0 {
		url = NationalsResultsURLForYear(year)
		// Allow tests to override host by rewriting when BaseRes is a test server.
		if strings.HasPrefix(c.BaseRes, "http://127.0.0.1") || strings.HasPrefix(c.BaseRes, "http://localhost") {
			// Keep path year but use test base host
			u := strings.TrimRight(c.BaseRes, "/")
			if idx := strings.LastIndex(u, "/"); idx >= 0 {
				url = u[:idx+1] + fmt.Sprintf("%d-nationals-final/", year)
			}
		}
	}
	body, err := c.fetch(url, StaticTTL)
	if err != nil {
		return nil, err
	}
	return ParseNationalsResults(bytes.NewReader(body), url)
}
