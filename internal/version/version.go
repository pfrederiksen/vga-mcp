package version

// Version is the semantic version of vga-mcp. Overridden at build time via ldflags.
var Version = "0.1.0"

// UserAgent returns the polite User-Agent for upstream HTTP requests.
func UserAgent() string {
	return "vga-mcp/" + Version + " (+https://github.com/pfrederiksen/vga-mcp)"
}
