package course

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
)

const (
	defaultBaseURL = "https://api.golfcourseapi.com"
	defaultTTL     = 30 * 24 * time.Hour
)

// Info is golf course information from the Golf Course API.
type Info struct {
	ID         int      `json:"id"`
	ClubName   string   `json:"club_name"`
	CourseName string   `json:"course_name"`
	Location   Location `json:"location"`
	Tees       Tees     `json:"tees"`
}

// Location is a course location.
type Location struct {
	Address   string  `json:"address"`
	City      string  `json:"city"`
	State     string  `json:"state"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// TeeInfo is tee-specific rating info.
type TeeInfo struct {
	TeeName       string  `json:"tee_name"`
	CourseRating  float64 `json:"course_rating"`
	SlopeRating   int     `json:"slope_rating"`
	TotalYards    int     `json:"total_yards"`
	NumberOfHoles int     `json:"number_of_holes"`
	ParTotal      int     `json:"par_total"`
}

// Tees groups male/female tee sets.
type Tees struct {
	Female []TeeInfo `json:"female"`
	Male   []TeeInfo `json:"male"`
}

type searchResult struct {
	Courses []Info `json:"courses"`
}

// Client talks to golfcourseapi.com.
type Client struct {
	APIKey string
	Base   string
	HTTP   *httputil.Client
	Cache  *cache.Cache
}

// String redacts the API key so fmt/%v never leaks it.
func (c *Client) String() string {
	if c == nil {
		return "course.Client{nil}"
	}
	return "course.Client{Base:" + c.Base + " APIKey:[REDACTED]}"
}

// GoString redacts the API key for %#v.
func (c *Client) GoString() string { return c.String() }

// New creates a course API client. Returns nil if apiKey is empty.
func New(apiKey string, httpClient *httputil.Client, c *cache.Cache) *Client {
	if strings.TrimSpace(apiKey) == "" {
		return nil
	}
	if httpClient == nil {
		httpClient = httputil.New()
	}
	if c == nil {
		c = cache.New()
	}
	return &Client{
		APIKey: apiKey,
		Base:   defaultBaseURL,
		HTTP:   httpClient,
		Cache:  c,
	}
}

// Search finds courses by name.
func (c *Client) Search(query, city, state string) ([]Info, error) {
	clean := CleanCourseName(query)
	cacheKey := "course:" + strings.ToLower(clean+"|"+city+"|"+state)
	v, err := c.Cache.Do(cacheKey, defaultTTL, func() (any, error) {
		params := url.Values{}
		params.Set("search_query", clean)
		reqURL := fmt.Sprintf("%s/v1/search?%s", c.Base, params.Encode())
		req, err := http.NewRequest(http.MethodGet, reqURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Key "+c.APIKey)
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, fmt.Errorf("course API request failed")
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("course API status %d", resp.StatusCode)
		}
		body, err := httputil.ReadBody(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("course API read failed")
		}
		var result searchResult
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("course API decode failed")
		}
		return result.Courses, nil
	})
	if err != nil {
		return nil, err
	}
	courses := v.([]Info)
	if city == "" && state == "" {
		return courses, nil
	}
	var matched []Info
	for _, course := range courses {
		if city != "" && !strings.EqualFold(course.Location.City, city) {
			continue
		}
		if state != "" && !strings.EqualFold(course.Location.State, state) {
			continue
		}
		matched = append(matched, course)
	}
	if len(matched) > 0 {
		return matched, nil
	}
	return courses, nil
}

// CleanCourseName strips trailing date noise from a course title.
func CleanCourseName(name string) string {
	name = strings.TrimSpace(name)
	parts := strings.Fields(name)
	if len(parts) > 1 {
		last := parts[len(parts)-1]
		if strings.Count(last, ".") == 2 || strings.Count(last, "/") == 2 {
			name = strings.Join(parts[:len(parts)-1], " ")
		}
	}
	return strings.TrimSpace(name)
}
