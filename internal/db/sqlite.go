package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // driver registration
	sqlitedrv "modernc.org/sqlite"
)

func init() {
	sqlitedrv.RegisterConnectionHook(func(conn sqlitedrv.ExecQuerierContext, _ string) error {
		ctx := context.Background()
		for _, pragma := range []string{
			"PRAGMA foreign_keys = ON",
			"PRAGMA busy_timeout = 5000",
		} {
			if _, err := conn.ExecContext(ctx, pragma, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

func openSQLite(ctx context.Context, path string) (*Conn, error) {
	dsn := buildSQLiteDSN(path)
	d, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(1)
	if err := d.PingContext(ctx); err != nil {
		_ = d.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	return &Conn{
		DB:      d,
		Path:    path,
		Backend: BackendSQLite,
	}, nil
}

func buildSQLiteDSN(path string) string {
	if path == ":memory:" {
		return ":memory:"
	}
	return path
}

func applyForeignKeys(ctx context.Context, d *sql.DB) error {
	_, err := d.ExecContext(ctx, "PRAGMA foreign_keys = ON")
	return err
}
