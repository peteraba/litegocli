package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

func openLibSQL(ctx context.Context, rawURL, authToken string) (*Conn, error) {
	dsn, err := buildLibsqlDSN(rawURL, authToken)
	if err != nil {
		return nil, err
	}
	d, err := sql.Open("libsql", dsn)
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(1)
	if err := d.PingContext(ctx); err != nil {
		_ = d.Close()
		return nil, fmt.Errorf("ping libsql: %w", err)
	}
	if err := applyForeignKeys(ctx, d); err != nil {
		_ = d.Close()
		return nil, err
	}
	target := sanitizeTarget(dsn)
	return &Conn{
		DB:      d,
		Path:    target,
		Backend: BackendLibSQL,
	}, nil
}

// buildLibsqlDSN appends authToken to the URL when not already present.
func buildLibsqlDSN(rawURL, authToken string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", fmt.Errorf("empty libsql URL")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse libsql URL: %w", err)
	}
	q := u.Query()
	if q.Get("authToken") == "" && q.Get("auth_token") == "" && authToken != "" {
		q.Set("authToken", authToken)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}
