package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/peter/litegocli/internal/config"
	"github.com/peter/litegocli/internal/db"
	"github.com/peter/litegocli/internal/logging"
	"github.com/peter/litegocli/internal/output"
	"github.com/peter/litegocli/internal/session"
	"github.com/peter/litegocli/internal/specials"
)

// TestRunScriptEndToEnd loads sample.sql, runs a SELECT and a special, and
// verifies the output we would have sent to stdout.
func TestRunScriptEndToEnd(t *testing.T) {
	root := projectRoot(t)
	sampleSQL, err := os.ReadFile(filepath.Join(root, "testdata", "sample.sql"))
	if err != nil {
		t.Fatalf("read sample.sql: %v", err)
	}

	cfg := config.Defaults()
	cfg.Main.EnablePager = false
	cfg.Main.LogLevel = "NONE"
	cfg.Main.TableFormat = "ascii"
	cfg.Path = filepath.Join(t.TempDir(), "config")

	logger, closeLog, err := logging.New(cfg)
	if err != nil {
		t.Fatalf("logging.New: %v", err)
	}
	defer closeLog()

	conn, err := db.Open(context.Background(), db.ConnectConfig{Target: ":memory:"})
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer conn.Close()

	var out, errBuf bytes.Buffer
	state := &session.State{
		DB:     conn,
		Config: cfg,
		Logger: logger,
		Out:    &out,
		Err:    &errBuf,
	}
	state.Renderer = output.New(cfg, &out)
	state.Specials = specials.NewRegistry(state)

	script := string(sampleSQL) +
		"\nSELECT name FROM customers ORDER BY id;" +
		"\n.tables"
	if err := runScript(state, strings.NewReader(script)); err != nil {
		t.Fatalf("runScript: %v", err)
	}

	got := out.String()
	for _, want := range []string{"Ada Lovelace", "Grace Hopper", "Margaret Hamilton", "customers", "orders"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in output:\n%s", want, got)
		}
	}
	if errBuf.Len() > 0 {
		t.Errorf("unexpected stderr output:\n%s", errBuf.String())
	}
}

// projectRoot returns the repository root regardless of where `go test` is
// invoked from. It walks up from the current file until it finds go.mod.
func projectRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate go.mod above test working directory")
		}
		dir = parent
	}
}
