package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	mcpserver "github.com/pfrederiksen/vga-mcp/internal/mcp"
	"github.com/pfrederiksen/vga-mcp/internal/paths"
	"github.com/pfrederiksen/vga-mcp/internal/version"
)

func main() {
	var (
		showVersion        bool
		httpAddr           string
		httpToken          string
		httpPath           string
		dataDir            string
		secretsPath        string
		cookieJarPath      string
		enableLookupMember bool
	)

	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.StringVar(&httpAddr, "http", "", "serve Streamable HTTP on this address (default stdio); e.g. 127.0.0.1:8080")
	flag.StringVar(&httpToken, "http-token", "", "bearer token required for non-loopback HTTP binds")
	flag.StringVar(&httpPath, "http-path", "/mcp", "HTTP MCP endpoint path")
	flag.StringVar(&dataDir, "data-dir", "", "data directory for snapshots/cookies (default ~/.local/share/vga-mcp)")
	flag.StringVar(&secretsPath, "secrets", "", "path to secrets file (default ~/.config/vga-mcp/secrets)")
	flag.StringVar(&cookieJarPath, "cookie-jar", "", "path to cookie jar file")
	flag.BoolVar(&enableLookupMember, "enable-lookup-member", false, "enable opt-in lookup_member tool")
	flag.Parse()

	if showVersion {
		fmt.Println(version.Version)
		os.Exit(0)
	}

	if dataDir == "" {
		dataDir = os.Getenv("VGA_MCP_DATA_DIR")
	}
	if dataDir == "" {
		d, err := paths.DefaultDataDir()
		if err != nil {
			fatal(err)
		}
		dataDir = d
	} else {
		expanded, err := paths.Expand(dataDir)
		if err != nil {
			fatal(err)
		}
		dataDir = expanded
	}

	if secretsPath == "" {
		secretsPath = os.Getenv("VGA_MCP_SECRETS")
	}
	if secretsPath == "" {
		p, err := paths.DefaultSecretsPath()
		if err != nil {
			fatal(err)
		}
		secretsPath = p
	} else {
		expanded, err := paths.Expand(secretsPath)
		if err != nil {
			fatal(err)
		}
		secretsPath = expanded
	}

	if cookieJarPath == "" {
		cookieJarPath = os.Getenv("VGA_MCP_COOKIE_JAR")
	}
	if cookieJarPath == "" {
		cookieJarPath = filepath.Join(dataDir, paths.CookieJarFileName)
	} else {
		expanded, err := paths.Expand(cookieJarPath)
		if err != nil {
			fatal(err)
		}
		cookieJarPath = expanded
	}

	if httpToken == "" {
		httpToken = os.Getenv("VGA_MCP_HTTP_TOKEN")
	}
	if v := os.Getenv("VGA_MCP_ENABLE_LOOKUP_MEMBER"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			enableLookupMember = enableLookupMember || b
		}
	}

	if err := paths.EnsureDir(dataDir, 0o700); err != nil {
		fatal(err)
	}

	cfg := mcpserver.Config{
		DataDir:            dataDir,
		SecretsPath:        secretsPath,
		CookieJarPath:      cookieJarPath,
		GolfCourseAPIKey:   os.Getenv("GOLF_COURSE_API_KEY"),
		EnableLookupMember: enableLookupMember,
		HTTPAddr:           httpAddr,
		HTTPBearerToken:    httpToken,
		HTTPPath:           httpPath,
	}

	srv, err := mcpserver.New(cfg)
	if err != nil {
		fatal(err)
	}

	if httpAddr != "" {
		if err := srv.ServeHTTP(); err != nil {
			fatal(err)
		}
		return
	}
	if err := srv.ServeStdio(); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "vga-mcp: %v\n", err)
	os.Exit(1)
}
