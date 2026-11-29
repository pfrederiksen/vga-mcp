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
	Session *auth.Session
	Cache   *cache.Cache
}

// NewClient creates a portal client.
func NewClient(session *auth.Session, c *cache.Cache) *Client {
	if c == nil {
		c = cache.New()
	}
	return &Client{Session: session, Cache: c}
}

func (c *Client) getBody(path string, ttl time.Duration) ([]byte, error) {
	key := "portal:" + path
	v, err := c.Cache.Do(key, ttl, func() (any, error) {
		resp, err := c.Session.Get(path)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("portal status %d", resp.StatusCode)
		}
		return httputil.ReadBody(resp.Body)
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
	body, err := c.getBody(path, dashboardTTL)
	if err != nil {
		return nil, err
	}
	return ParseTournamentResults(bytes.NewReader(body), id, round)
}

// Leaderboard fetches a leaderboard kind.
func (c *Client) Leaderboard(kind, year string, f LeaderboardFilter) ([]LeaderboardRow, int, error) {
	path := LeaderboardPath(kind, year)
	body, err := c.getBody(path, dashboardTTL)
	if err != nil {
		return nil, 0, err
	}
	return ParseLeaderboard(bytes.NewReader(body), f)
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
	q.Set("columns[0][data]", "0")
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
