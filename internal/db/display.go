package db

import (
	"net/url"
	"path/filepath"
	"strings"
)

// DisplayName returns a short, human-friendly connection label safe for prompts and banners.
// Auth tokens and credentials are never included.
func (c *Conn) DisplayName() string {
	switch c.Backend {
	case BackendTursoSync:
		return localBaseName(c.Path) + " (sync)"
	case BackendLibSQL:
		return remoteDisplayName(c.Path)
	default:
		return localBaseName(c.Path)
	}
}

func localBaseName(path string) string {
	if path == "" || path == ":memory:" {
		return "memory"
	}
	base := filepath.Base(path)
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	return base
}

func remoteDisplayName(raw string) string {
	u, err := url.Parse(redactAuthToken(raw))
	if err != nil || u.Host == "" {
		// Fallback: strip scheme and query manually.
		s := raw
		if i := strings.Index(s, "://"); i >= 0 {
			s = s[i+3:]
		}
		if i := strings.IndexAny(s, "?#"); i >= 0 {
			s = s[:i]
		}
		if s == "" {
			return "remote"
		}
		return s
	}
	host := u.Hostname()
	if host != "" {
		return host
	}
	return "remote"
}

// redactAuthToken returns a copy of raw with authToken query values removed.
func redactAuthToken(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := u.Query()
	q.Del("authToken")
	q.Del("auth_token")
	u.RawQuery = q.Encode()
	if u.RawQuery == "" {
		u.RawQuery = ""
	}
	return u.String()
}

// sanitizeTarget stores a display-safe target string (no auth tokens).
func sanitizeTarget(raw string) string {
	if isRemoteURL(raw) {
		return redactAuthToken(raw)
	}
	return raw
}
