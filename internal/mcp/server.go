package mcp

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/pfrederiksen/vga-mcp/internal/auth"
	"github.com/pfrederiksen/vga-mcp/internal/cache"
	"github.com/pfrederiksen/vga-mcp/internal/course"
	"github.com/pfrederiksen/vga-mcp/internal/httputil"
	"github.com/pfrederiksen/vga-mcp/internal/portal"
	"github.com/pfrederiksen/vga-mcp/internal/scraper"
	"github.com/pfrederiksen/vga-mcp/internal/version"
)

// Config configures the MCP server.
type Config struct {
	DataDir            string
	SecretsPath        string
	CookieJarPath      string
	GolfCourseAPIKey   string
	EnableLookupMember bool
	HTTPAddr           string // empty = stdio
	HTTPBearerToken    string
	HTTPPath           string
}

// Server wraps the MCP server and dependencies.
type Server struct {
	MCP      *server.MCPServer
	Cfg      Config
	Cache    *cache.Cache
	Scraper  *scraper.Client
	Session  *auth.Session
	Portal   *portal.Client
	Course   *course.Client
	Snapshot *scraper.SnapshotStore
}

// New builds an MCP server with public tools always registered and member tools
// only when credentials are configured.
func New(cfg Config) (*Server, error) {
	if cfg.HTTPPath == "" {
		cfg.HTTPPath = "/mcp"
	}
	c := cache.New()
	httpClient := httputil.New()
	sc := scraper.NewClient(httpClient, c)

	snap, err := scraper.NewSnapshotStore(cfg.DataDir)
	if err != nil {
		return nil, err
	}

	creds, err := auth.LoadCredentials(cfg.SecretsPath)
	if err != nil {
		return nil, err
	}

	var session *auth.Session
	var portalClient *portal.Client
	if creds.Configured() {
		if cfg.HTTPAddr != "" && !isLoopbackAddr(cfg.HTTPAddr) && cfg.HTTPBearerToken == "" {
			return nil, fmt.Errorf("non-loopback HTTP bind with member mode requires a bearer token")
		}
		jar, err := auth.NewPersistentJar(cfg.CookieJarPath)
		if err != nil {
			return nil, err
		}
		session = auth.NewSession(creds, jar, "")
		portalClient = portal.NewClient(session, c)
	}

	s := &Server{
		Cfg:      cfg,
		Cache:    c,
		Scraper:  sc,
		Session:  session,
		Portal:   portalClient,
		Course:   course.New(cfg.GolfCourseAPIKey, httpClient, c),
		Snapshot: snap,
	}

	ms := server.NewMCPServer(
		"vga-mcp",
		version.Version,
		server.WithToolCapabilities(true),
	)
	s.MCP = ms
	s.registerPublicTools()
	if session != nil && session.Enabled() {
		s.registerMemberTools()
	}
	return s, nil
}

// ServeStdio runs the stdio transport.
func (s *Server) ServeStdio() error {
	return server.ServeStdio(s.MCP)
}

// ServeHTTP runs Streamable HTTP on the configured address.
func (s *Server) ServeHTTP() error {
	addr := s.Cfg.HTTPAddr
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	if !isLoopbackAddr(addr) && s.Cfg.HTTPBearerToken == "" {
		return fmt.Errorf("non-loopback HTTP bind requires a bearer token (--http-token / VGA_MCP_HTTP_TOKEN)")
	}
	if !isLoopbackAddr(addr) && s.Session != nil && s.Session.Enabled() && s.Cfg.HTTPBearerToken == "" {
		return fmt.Errorf("member mode on non-loopback HTTP bind requires a bearer token")
	}

	httpServer := server.NewStreamableHTTPServer(s.MCP, server.WithEndpointPath(s.Cfg.HTTPPath))

	mux := http.NewServeMux()
	var handler http.Handler = httpServer
	if s.Cfg.HTTPBearerToken != "" {
		token := s.Cfg.HTTPBearerToken
		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !bearerAuthorized(r.Header.Get("Authorization"), token) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			httpServer.ServeHTTP(w, r)
		})
	} else if !isLoopbackAddr(addr) {
		// Defense in depth: non-loopback without token should never reach here,
		// but refuse anyway.
		return fmt.Errorf("non-loopback HTTP bind requires a bearer token")
	}
	mux.Handle(s.Cfg.HTTPPath, handler)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MiB
	}
	return srv.ListenAndServe()
}

// bearerAuthorized performs a constant-time compare of Authorization: Bearer <token>.
func bearerAuthorized(authz, expected string) bool {
	const prefix = "Bearer "
	if !strings.HasPrefix(authz, prefix) {
		// Still compare against a dummy to reduce timing variance on prefix miss.
		_ = subtle.ConstantTimeCompare([]byte(expected), []byte(expected))
		return false
	}
	got := authz[len(prefix):]
	if len(got) != len(expected) {
		_ = subtle.ConstantTimeCompare([]byte(expected), []byte(expected))
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(expected)) == 1
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		// bare host or :port
		if strings.HasPrefix(addr, ":") {
			host = "0.0.0.0"
		} else {
			host = addr
		}
	}
	host = strings.TrimSpace(host)
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		return false
	}
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func toolResultJSON(v any) (*mcp.CallToolResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcp.NewToolResultError("internal encoding error"), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}

func toolErr(err error) (*mcp.CallToolResult, error) {
	if err == nil {
		return mcp.NewToolResultError("unknown error"), nil
	}
	// Prefer SafeError public messages; never leak wrapped transport details.
	msg := err.Error()
	if se, ok := err.(*auth.SafeError); ok {
		msg = se.Error()
	}
	return mcp.NewToolResultError(msg), nil
}

func argString(req mcp.CallToolRequest, key string) string {
	args := req.GetArguments()
	if args == nil {
		return ""
	}
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%v", t)
	default:
		return fmt.Sprintf("%v", t)
	}
}
