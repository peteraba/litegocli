package db

import (
	"context"
	"fmt"
	"strings"

	turso "turso.tech/database/tursogo"
)

// syncHandle is the subset of TursoSyncDb used by litegocli.
type syncHandle interface {
	Push(ctx context.Context) error
	Pull(ctx context.Context) (bool, error)
}

// Push sends local changes to the remote Turso database. Only valid in sync mode.
func (c *Conn) Push(ctx context.Context) error {
	if c.sync == nil {
		return fmt.Errorf("push is only available in --sync mode")
	}
	return c.sync.Push(ctx)
}

// Pull fetches remote changes into the local database. Only valid in sync mode.
func (c *Conn) Pull(ctx context.Context) (bool, error) {
	if c.sync == nil {
		return false, fmt.Errorf("pull is only available in --sync mode")
	}
	return c.sync.Pull(ctx)
}

func openTursoSync(ctx context.Context, cfg ConnectConfig) (*Conn, error) {
	localPath, err := resolveSyncTarget(cfg)
	if err != nil {
		return nil, err
	}
	remoteURL, err := resolveRemoteURL(cfg)
	if err != nil {
		return nil, err
	}
	token := strings.TrimSpace(cfg.AuthToken)

	syncDb, err := turso.NewTursoSyncDb(ctx, turso.TursoSyncDbConfig{
		Path:      localPath,
		RemoteUrl: remoteURL,
		AuthToken: token,
	})
	if err != nil {
		return nil, fmt.Errorf("open turso sync db: %w", err)
	}

	d, err := syncDb.Connect(ctx)
	if err != nil {
		return nil, fmt.Errorf("connect turso sync: %w", err)
	}
	d.SetMaxOpenConns(1)
	if err := d.PingContext(ctx); err != nil {
		_ = d.Close()
		return nil, fmt.Errorf("ping turso sync: %w", err)
	}
	if err := applyForeignKeys(ctx, d); err != nil {
		_ = d.Close()
		return nil, err
	}

	return &Conn{
		DB:      d,
		Path:    localPath,
		Backend: BackendTursoSync,
		sync:    syncDb,
	}, nil
}
