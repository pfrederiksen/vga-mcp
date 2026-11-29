package auth

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// SafeError is a user/tool-facing error that never embeds credentials or cookies.
type SafeError struct {
	Msg string
	// cause is retained for debugging via errors.Is/As but never stringified into Msg.
	cause error
}

func (e *SafeError) Error() string {
	if e == nil {
		return "unknown error"
	}
	return e.Msg
}

func (e *SafeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// NewSafeError returns a SafeError with a fixed public message.
func NewSafeError(msg string, cause error) error {
	return &SafeError{Msg: msg, cause: cause}
}

// RedactError returns an error safe for logs and MCP tool output.
// Known sensitive substrings (passwords, emails, tokens, cookie values) are stripped.
func RedactError(publicMsg string, err error) error {
	if err == nil {
		return nil
	}
	if se, ok := err.(*SafeError); ok {
		return se
	}
	return NewSafeError(publicMsg, err)
}

// SanitizeURLError returns a redacted description of a URL/http error without query/form secrets.
func SanitizeURLError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	// Strip common credential-bearing patterns from url.Error / net errors.
	var ue *url.Error
	if errors.As(err, &ue) {
		safeURL := sanitizeURLString(ue.URL)
		return fmt.Sprintf("%s %s: %s", ue.Op, safeURL, "request failed")
	}
	return scrubSensitive(msg)
}

func sanitizeURLString(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "[invalid-url]"
	}
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

func scrubSensitive(msg string) string {
	lower := strings.ToLower(msg)
	for _, needle := range []string{"password", "passwd", "vga_password", "authorization", "cookie", "xsrf", "_token", "bearer"} {
		if strings.Contains(lower, needle) {
			return "request failed (details redacted)"
		}
	}
	// Heuristic: hide email-looking substrings
	if strings.Contains(msg, "@") && strings.Contains(msg, ".") {
		return "request failed (details redacted)"
	}
	return msg
}
