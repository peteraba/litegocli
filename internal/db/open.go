package db

import (
	"context"
	"fmt"
	"strings"
)

// Open connects using cfg and returns a ready Conn.
func Open(ctx context.Context, cfg ConnectConfig) (*Conn, error) {
	cfg.WithEnvDefaults()

	if cfg.Sync {
		return openTursoSync(ctx, cfg)
	}

	if u := strings.TrimSpace(cfg.URL); u != "" {
		return openLibSQL(ctx, u, cfg.AuthToken)
	}
	if target := strings.TrimSpace(cfg.Target); target != "" && isRemoteURL(target) {
		return openLibSQL(ctx, target, cfg.AuthToken)
	}

	target := strings.TrimSpace(cfg.Target)
	if target == "" {
		target = ":memory:"
	}
	return openSQLite(ctx, target)
}

func isRemoteURL(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	return strings.HasPrefix(s, "libsql:") ||
		strings.HasPrefix(s, "https:") ||
		strings.HasPrefix(s, "http:") ||
		strings.HasPrefix(s, "wss:") ||
		strings.HasPrefix(s, "ws:")
}

func resolveSyncTarget(cfg ConnectConfig) (string, error) {
	path := strings.TrimSpace(cfg.Target)
	if path == "" {
		return "", fmt.Errorf("sync mode requires a local database path as the positional argument")
	}
	if isRemoteURL(path) {
		return "", fmt.Errorf("sync mode expects a local file path, not a remote URL")
	}
	return path, nil
}

func resolveRemoteURL(cfg ConnectConfig) (string, error) {
	u := strings.TrimSpace(cfg.RemoteURL)
	if u == "" {
		u = strings.TrimSpace(cfg.URL)
	}
	if u == "" {
		return "", fmt.Errorf("sync mode requires --remote-url or TURSO_DATABASE_URL")
	}
	return u, nil
}
