// Package db wraps a `database/sql` connection to a SQLite or Turso database with the
// helpers litegocli needs: a normalized `Run` that returns either rows or an
// affected-row count, and a small schema cache feeding the completer.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// ErrEmpty is returned by Run when given a blank statement.
var ErrEmpty = errors.New("empty statement")

// Conn is a thin wrapper around `*sql.DB` plus a schema cache.
type Conn struct {
	*sql.DB
	// Path is the connection target (local path or sanitized URL). Prefer DisplayName() in UI.
	Path    string
	Backend Backend

	schemaMu sync.RWMutex
	schema   *Schema

	sync syncHandle
}

// Result represents the outcome of a single statement.
type Result struct {
	Statement    string
	Columns      []string
	Rows         [][]any
	RowsAffected int64
	LastInsertID int64
	Duration     time.Duration
	IsQuery      bool
}

// Run executes a single statement and returns a populated Result. SELECTs and
// any statement that produces a result set are detected automatically.
func (c *Conn) Run(stmt string) (*Result, error) {
	stmt = strings.TrimSpace(stmt)
	if stmt == "" {
		return nil, ErrEmpty
	}
	r := &Result{Statement: stmt}
	start := time.Now()
	defer func() { r.Duration = time.Since(start) }()

	if isQueryStatement(stmt) {
		rows, err := c.DB.QueryContext(context.Background(), stmt)
		if err != nil {
			return r, err
		}
		defer rows.Close()
		cols, err := rows.Columns()
		if err != nil {
			return r, err
		}
		r.Columns = cols
		r.IsQuery = true
		for rows.Next() {
			values := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range values {
				ptrs[i] = &values[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return r, err
			}
			r.Rows = append(r.Rows, values)
		}
		if err := rows.Err(); err != nil {
			return r, err
		}
		return r, nil
	}

	res, err := c.DB.ExecContext(context.Background(), stmt)
	if err != nil {
		return r, err
	}
	if n, e := res.RowsAffected(); e == nil {
		r.RowsAffected = n
	}
	if id, e := res.LastInsertId(); e == nil {
		r.LastInsertID = id
	}
	if isDDL(stmt) {
		c.InvalidateSchema()
	}
	return r, nil
}

// QueryRowsAsStrings runs `stmt` and returns the result rows already stringified.
// Used by specials like .tables/.schema where we need string-only output.
func (c *Conn) QueryRowsAsStrings(stmt string, args ...any) ([]string, [][]string, error) {
	rows, err := c.DB.QueryContext(context.Background(), stmt, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	var out [][]string
	for rows.Next() {
		raw := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		line := make([]string, len(cols))
		for i, v := range raw {
			line[i] = formatValue(v)
		}
		out = append(out, line)
	}
	return cols, out, rows.Err()
}

func formatValue(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case []byte:
		return string(x)
	case time.Time:
		return x.Format(time.RFC3339Nano)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// isQueryStatement returns true when `stmt` is expected to produce rows.
func isQueryStatement(stmt string) bool {
	s := strings.ToUpper(leadingKeyword(stmt))
	switch s {
	case "SELECT", "WITH", "PRAGMA", "EXPLAIN", "VALUES", "SHOW":
		return true
	}
	return false
}

func isDDL(stmt string) bool {
	s := strings.ToUpper(leadingKeyword(stmt))
	switch s {
	case "CREATE", "DROP", "ALTER", "ATTACH", "DETACH", "REINDEX", "VACUUM":
		return true
	}
	return false
}

func leadingKeyword(s string) string {
	s = strings.TrimSpace(s)
	// Skip over leading comments.
	for {
		switch {
		case strings.HasPrefix(s, "--"):
			if idx := strings.IndexByte(s, '\n'); idx >= 0 {
				s = strings.TrimSpace(s[idx+1:])
				continue
			}
			return ""
		case strings.HasPrefix(s, "/*"):
			if idx := strings.Index(s, "*/"); idx >= 0 {
				s = strings.TrimSpace(s[idx+2:])
				continue
			}
			return ""
		}
		break
	}
	for i, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == ';' {
			return s[:i]
		}
	}
	return s
}
