package portal

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/pfrederiksen/vga-mcp/internal/auth"
	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
)

const dashboardTTL = 20 * time.Minute

// Client fetches and parses read-only member portal pages.
type Client struct {
	Session  *auth.Session
	Cache    *cache.Cache
	Resolver *LinkResolver
}

// NewClient creates a portal client.
func NewClient(session *auth.Session, c *cache.Cache) *Client {
	if c == nil {
		c = cache.New()
	}
	return &Client{Session: session, Cache: c, Resolver: NewLinkResolver(c)}
}

func (c *Client) fetch(path string) ([]byte, error) {
	resp, err := c.Session.Get(path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("portal status %d", resp.StatusCode)
	}
	return httputil.ReadBody(resp.Body)
}

func (c *Client) getBody(path string, ttl time.Duration) ([]byte, error) {
	key := "portal:" + path
	v, err := c.Cache.Do(key, ttl, func() (any, error) {
		return c.fetch(path)
	})
	if err != nil {
		return nil, err
	}
	return v.([]byte), nil
}

// DashboardHTML returns cached dashboard HTML.
func (c *Client) DashboardHTML() ([]byte, error) {
	return c.getBody("/app/dashboard", dashboardTTL)
}

// ProfileSummary parses the dashboard profile.
func (c *Client) ProfileSummary() (*ProfileSummary, error) {
	body, err := c.DashboardHTML()
	if err != nil {
		return nil, err
	}
	return ParseProfileSummary(bytes.NewReader(body))
}

// Stats parses dashboard stats.
func (c *Client) Stats() (*Stats, error) {
	body, err := c.DashboardHTML()
	if err != nil {
		return nil, err
	}
	return ParseStats(bytes.NewReader(body))
}

// Rankings parses dashboard rankings.
func (c *Client) Rankings(year string) ([]Ranking, error) {
	body, err := c.DashboardHTML()
	if err != nil {
		return nil, err
	}
	return ParseRankings(bytes.NewReader(body), year)
}

// HandicapHistory parses chart series from the dashboard.
func (c *Client) HandicapHistory() ([]HandicapPoint, error) {
	body, err := c.DashboardHTML()
	if err != nil {
		return nil, err
	}
	return ParseHandicapHistory(bytes.NewReader(body))
}

// RecentScores parses last-five gross scores.
func (c *Client) RecentScores() ([]ScorePoint, error) {
	body, err := c.DashboardHTML()
	if err != nil {
		return nil, err
	}
	return ParseRecentScores(bytes.NewReader(body))
}

// TournamentHistory parses and pages tournament history.
func (c *Client) TournamentHistory(f HistoryFilter) ([]TournamentHistoryRow, int, error) {
	body, err := c.DashboardHTML()
	if err != nil {
		return nil, 0, err
	}
	return ParseTournamentHistory(bytes.NewReader(body), f)
}

// UpcomingEvents parses upcoming events.
func (c *Client) UpcomingEvents() ([]UpcomingEvent, error) {
	body, err := c.DashboardHTML()
	if err != nil {
		return nil, err
	}
	return ParseUpcomingEvents(bytes.NewReader(body))
}

// TournamentResults fetches a past tournament page.
func (c *Client) TournamentResults(id, round string) (*TournamentResult, error) {
	path := "/app/past-tournaments/" + url.PathEscape(id)
	body, err := c.getBody(path, time.Hour)
	if err != nil {
		return nil, err
	}
	return ParseTournamentResults(bytes.NewReader(body), id, round)
}

// Leaderboard fetches a leaderboard kind.
func (c *Client) Leaderboard(kind, year string, f LeaderboardFilter) ([]LeaderboardRow, int, error) {
	path := LeaderboardPath(kind, year)
	v, err := c.Cache.Do("leaderboard:"+path, dashboardTTL, func() (any, error) {
		body, err := c.fetch(path)
		if err != nil {
			return nil, err
		}
		return ParseLeaderboardAll(bytes.NewReader(body))
	})
	if err != nil {
		return nil, 0, err
	}
	rows, total := FilterLeaderboard(v.([]LeaderboardRow), f)
	return rows, total, nil
}

// LookupMember performs an opt-in short name search via memberlist-ajax.
func (c *Client) LookupMember(name string, page, pageSize int) (*MemberListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > MaxLookupPageSize {
		pageSize = MaxLookupPageSize
	}
	start := (page - 1) * pageSize
	q := url.Values{}
	q.Set("draw", "1")
	q.Set("start", strconv.Itoa(start))
	q.Set("length", strconv.Itoa(pageSize))
	q.Set("search[value]", name)
	q.Set("columns[0][data]", "id")
	q.Set("columns[0][searchable]", "true")
	q.Set("order[0][column]", "0")
	q.Set("order[0][dir]", "asc")
	path := "/app/memberlist-ajax?" + q.Encode()
	body, err := c.getBody(path, 5*time.Minute)
	if err != nil {
		return nil, err
	}
	return ParseMemberListAjax(bytes.NewReader(body))
}

const (
	findEventsTTL  = 10 * time.Minute
	viewResultsTTL = 6 * time.Hour
)

// listing fetches and parses a listing page, caching the parsed events (not
// the multi-megabyte HTML).
func (c *Client) listing(path string, ttl time.Duration) ([]ListingEvent, error) {
	v, err := c.Cache.Do("listing:"+path, ttl, func() (any, error) {
		body, err := c.fetch(path)
		if err != nil {
			return nil, err
		}
		return ParseEventListing(bytes.NewReader(body))
	})
	if err != nil {
		return nil, err
	}
	return v.([]ListingEvent), nil
}

// FindEvents returns upcoming events from /app/find-events.
func (c *Client) FindEvents() ([]ListingEvent, error) {
	return c.listing("/app/find-events", findEventsTTL)
}

// ViewResults returns past events from /app/view-results.
func (c *Client) ViewResults() ([]ListingEvent, error) {
	return c.listing("/app/view-results", viewResultsTTL)
}

// ResolveEventLinks fills EventURL (public Golf Genius event site) for up
// to max events. Failures are reported per event in LinkNote.
func (c *Client) ResolveEventLinks(events []ListingEvent, max int) []ListingEvent {
	out := make([]ListingEvent, len(events))
	copy(out, events)
	resolved := 0
	for i := range out {
		e := &out[i]
		if e.ssoURL == "" {
			continue
		}
		if resolved >= max {
			e.LinkNote = "not resolved (limit reached); narrow the search to get this link"
			continue
		}
		resolved++
		link, err := c.Resolver.Resolve(e.Date+"|"+e.Title, e.ssoURL)
		if err != nil {
			e.LinkNote = err.Error()
			continue
		}
		e.EventURL = link
	}
	return out
}
