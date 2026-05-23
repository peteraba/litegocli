package db

import "os"

// ConnectConfig holds everything needed to open a database connection.
type ConnectConfig struct {
	// Target is the positional argument: local file path, :memory:, or a remote URL.
	Target string

	// URL is the remote database URL (--url).
	URL string

	// AuthToken authenticates remote or sync connections.
	AuthToken string

	// RemoteURL is the Turso Cloud URL for sync mode (--remote-url).
	RemoteURL string

	// Sync enables local-first sync via tursogo.
	Sync bool
}

// WithEnvDefaults fills auth token and, when appropriate, URL fields from the environment.
// TURSO_DATABASE_URL is only applied when Target is empty (remote REPL with no positional arg)
// or in sync mode (as RemoteURL). It is never used to override an explicit local file path.
func (c *ConnectConfig) WithEnvDefaults() {
	if c.AuthToken == "" {
		c.AuthToken = os.Getenv("TURSO_AUTH_TOKEN")
	}
	if c.Sync {
		if c.RemoteURL == "" {
			c.RemoteURL = os.Getenv("TURSO_DATABASE_URL")
		}
		return
	}
	if c.URL == "" && c.Target == "" {
		c.URL = os.Getenv("TURSO_DATABASE_URL")
	}
}
