package auth

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

const redacted = "[REDACTED]"

// Credentials holds VGA member login credentials.
type Credentials struct {
	Email    string
	Password string
}

// Configured returns true when both email and password are non-empty.
func (c *Credentials) Configured() bool {
	return c != nil && strings.TrimSpace(c.Email) != "" && c.Password != ""
}

// String returns a redacted representation so fmt %v / %s never leak secrets.
func (c Credentials) String() string {
	if !c.Configured() {
		return "Credentials{unconfigured}"
	}
	return fmt.Sprintf("Credentials{Email:%s Password:%s}", RedactEmail(c.Email), redacted)
}

// GoString returns a redacted Go-syntax representation for %#v.
func (c Credentials) GoString() string {
	return c.String()
}

// LogValue implements slog.LogValuer so structured logs never emit secrets.
func (c Credentials) LogValue() slog.Value {
	if !c.Configured() {
		return slog.StringValue("unconfigured")
	}
	return slog.GroupValue(
		slog.String("email", RedactEmail(c.Email)),
		slog.String("password", redacted),
	)
}

// LoadCredentials loads from env VGA_EMAIL/VGA_PASSWORD, else from secretsPath.
// Optional AES-256-GCM via VGA_SECRETS_KEY when reading the secrets file.
// Secrets files that are group/world-readable are refused.
func LoadCredentials(secretsPath string) (*Credentials, error) {
	email := strings.TrimSpace(os.Getenv("VGA_EMAIL"))
	password := os.Getenv("VGA_PASSWORD")
	if email != "" && password != "" {
		return &Credentials{Email: email, Password: password}, nil
	}

	if secretsPath == "" {
		return &Credentials{}, nil
	}
	if err := CheckSecretsFilePerms(secretsPath); err != nil {
		if os.IsNotExist(err) {
			return &Credentials{}, nil
		}
		return nil, err
	}
	data, err := os.ReadFile(secretsPath) // #nosec G304 - caller-controlled secrets path
	if err != nil {
		if os.IsNotExist(err) {
			return &Credentials{}, nil
		}
		return nil, fmt.Errorf("reading secrets: %w", err)
	}

	key := os.Getenv("VGA_SECRETS_KEY")
	plaintext := string(data)
	if key != "" {
		dec, err := Decrypt(string(data), key)
		if err != nil {
			return nil, fmt.Errorf("decrypting secrets failed")
		}
		plaintext = dec
	}

	creds, err := parseSecrets(plaintext)
	if err != nil {
		return nil, err
	}
	// Env can partially override file
	if email != "" {
		creds.Email = email
	}
	if password != "" {
		creds.Password = password
	}
	return creds, nil
}

// CheckSecretsFilePerms refuses secrets files that are group or world readable.
// Returns os.ErrNotExist when the path does not exist.
func CheckSecretsFilePerms(path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	if fi.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("secrets file permissions too open (must be 0600 or stricter): %o", fi.Mode().Perm())
	}
	return nil
}

func parseSecrets(content string) (*Credentials, error) {
	creds := &Credentials{}
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.ToUpper(key))
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		switch key {
		case "VGA_EMAIL", "EMAIL":
			creds.Email = val
		case "VGA_PASSWORD", "PASSWORD":
			creds.Password = val
		}
	}
	return creds, sc.Err()
}

// RedactEmail returns a partially redacted email for safe logs.
func RedactEmail(email string) string {
	email = strings.TrimSpace(email)
	at := strings.Index(email, "@")
	if at <= 1 {
		return "***"
	}
	return string(email[0]) + "***" + email[at:]
}
