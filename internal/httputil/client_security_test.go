package httputil

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBodySizeLimit(t *testing.T) {
	big := strings.Repeat("a", MaxBodyBytes+1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(big))
	}))
	defer srv.Close()

	c := NewWithHTTP(srv.Client())
	resp, err := c.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > MaxBodyBytes {
		t.Fatalf("read %d bytes, want <= %d", len(data), MaxBodyBytes)
	}
}

func TestUserAgentSet(t *testing.T) {
	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	c := NewWithHTTP(srv.Client())
	resp, err := c.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if !strings.Contains(ua, "vga-mcp/") {
		t.Fatalf("ua=%q", ua)
	}
}

func TestTransportTimeoutsConfigured(t *testing.T) {
	tr := NewTransport()
	if tr.TLSHandshakeTimeout < time.Second {
		t.Fatal("TLSHandshakeTimeout missing")
	}
	if tr.ResponseHeaderTimeout < time.Second {
		t.Fatal("ResponseHeaderTimeout missing")
	}
	c := New()
	if c.HTTP.Timeout < time.Second {
		t.Fatal("client Timeout missing")
	}
}
