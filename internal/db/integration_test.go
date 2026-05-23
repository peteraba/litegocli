package db

import (
	"context"
	"os"
	"testing"
)

// TestTursoRemoteIntegration exercises a live Turso Cloud database when credentials are set.
func TestTursoRemoteIntegration(t *testing.T) {
	url := os.Getenv("TURSO_DATABASE_URL")
	token := os.Getenv("TURSO_AUTH_TOKEN")
	if url == "" || token == "" {
		t.Skip("TURSO_DATABASE_URL and TURSO_AUTH_TOKEN not set")
	}

	conn, err := Open(context.Background(), ConnectConfig{
		URL:       url,
		AuthToken: token,
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer conn.Close()

	if conn.Backend != BackendLibSQL {
		t.Fatalf("Backend = %q, want %q", conn.Backend, BackendLibSQL)
	}

	_, err = conn.Run("SELECT 1")
	if err != nil {
		t.Fatalf("SELECT 1: %v", err)
	}
}
