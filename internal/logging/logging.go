// Package logging exposes a thin wrapper around charmbracelet/log that adds
// optional audit-log support for every executed statement.
package logging

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	clog "github.com/charmbracelet/log"

	"github.com/peter/litegocli/internal/config"
)

// Logger composes a regular logger with an optional audit sink.
type Logger struct {
	*clog.Logger
	audit   io.WriteCloser
	auditMu sync.Mutex
}

// New constructs a Logger from the user's config and returns it together with a
// `close` function that flushes the log file and the audit log when called.
func New(cfg *config.Config) (*Logger, func(), error) {
	level, enabled := parseLevel(cfg.Main.LogLevel)

	var sink io.Writer = io.Discard
	var closer io.Closer = nopCloser{}
	if enabled {
		path, err := resolveLogPath(cfg.Main.LogFile)
		if err != nil {
			return nil, nil, err
		}
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, nil, err
		}
		sink = f
		closer = f
	}

	base := clog.NewWithOptions(sink, clog.Options{
		Level:           level,
		ReportTimestamp: true,
		TimeFormat:      time.RFC3339,
		Prefix:          "litegocli",
	})

	l := &Logger{Logger: base}

	if cfg.Main.AuditLog != "" {
		ap := expandHome(cfg.Main.AuditLog)
		af, err := os.OpenFile(ap, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, nil, err
		}
		l.audit = af
	}

	closeFn := func() {
		if l.audit != nil {
			_ = l.audit.Close()
		}
		_ = closer.Close()
	}
	return l, closeFn, nil
}

// Audit records `stmt` to the audit log if one is configured. Each line is
// prefixed with an RFC3339 timestamp so the file is easy to grep.
func (l *Logger) Audit(stmt string) {
	if l == nil || l.audit == nil {
		return
	}
	l.auditMu.Lock()
	defer l.auditMu.Unlock()
	_, _ = l.audit.Write([]byte(time.Now().UTC().Format(time.RFC3339) + " " + collapseWS(stmt) + "\n"))
}

func resolveLogPath(raw string) (string, error) {
	if raw == "" || raw == "default" {
		dir, err := config.ConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "log"), nil
	}
	return expandHome(raw), nil
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[2:])
		}
	}
	return p
}

func collapseWS(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

// parseLevel maps the litecli-style strings to charmbracelet levels.
// The second return value is false when logging is disabled entirely (NONE).
type nopCloser struct{}

func (nopCloser) Close() error { return nil }

func parseLevel(s string) (clog.Level, bool) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "DEBUG":
		return clog.DebugLevel, true
	case "INFO":
		return clog.InfoLevel, true
	case "WARNING", "WARN":
		return clog.WarnLevel, true
	case "ERROR":
		return clog.ErrorLevel, true
	case "CRITICAL", "FATAL":
		return clog.FatalLevel, true
	case "NONE", "OFF":
		return clog.FatalLevel, false
	default:
		return clog.InfoLevel, true
	}
}
