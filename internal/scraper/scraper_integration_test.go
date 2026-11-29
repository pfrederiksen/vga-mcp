//go:build integration

package scraper

import (
	"testing"

	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
)

func TestIntegrationPublicPages(t *testing.T) {
	c := NewClient(httputil.New(), cache.New())
	events, err := c.FetchStateEvents()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatal("expected live events")
	}
	if _, err := c.FetchNationalEvents(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FetchLeaders(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FetchChapters(); err != nil {
		t.Fatal(err)
	}
}
