package db

import (
	"strings"
	"testing"
)

func TestIsRemoteURL(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"libsql://mydb.turso.io", true},
		{"https://mydb-org.turso.io", true},
		{"http://127.0.0.1:8080", true},
		{"wss://example.com", true},
		{"app.db", false},
		{":memory:", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isRemoteURL(tc.in); got != tc.want {
			t.Errorf("isRemoteURL(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestBuildLibsqlDSN(t *testing.T) {
	dsn, err := buildLibsqlDSN("libsql://mydb.turso.io", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dsn, "authToken=secret") {
		t.Errorf("DSN %q missing authToken", dsn)
	}
	if strings.Contains(dsn, "secret") && !strings.Contains(dsn, "authToken=") {
		t.Fatalf("unexpected DSN: %s", dsn)
	}

	// Token already in URL — do not duplicate.
	dsn2, err := buildLibsqlDSN("libsql://mydb.turso.io?authToken=existing", "other")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(dsn2, "other") {
		t.Errorf("should not overwrite existing token: %s", dsn2)
	}
}

func TestRedactAuthToken(t *testing.T) {
	raw := "libsql://mydb.turso.io?authToken=secret&other=1"
	got := redactAuthToken(raw)
	if strings.Contains(got, "secret") {
		t.Errorf("token not redacted: %s", got)
	}
	if !strings.Contains(got, "other=1") {
		t.Errorf("other param lost: %s", got)
	}
}

func TestDisplayNameRedactsToken(t *testing.T) {
	c := &Conn{
		Path:    "libsql://mydb-org.turso.io?authToken=secret",
		Backend: BackendLibSQL,
	}
	name := c.DisplayName()
	if strings.Contains(name, "secret") {
		t.Errorf("DisplayName leaked token: %s", name)
	}
	if name != "mydb-org.turso.io" {
		t.Errorf("DisplayName = %q, want mydb-org.turso.io", name)
	}
}

func TestDisplayNameSync(t *testing.T) {
	c := &Conn{Path: "./app.db", Backend: BackendTursoSync}
	if got := c.DisplayName(); got != "app (sync)" {
		t.Errorf("DisplayName = %q, want app (sync)", got)
	}
}

func TestDisplayNameLocal(t *testing.T) {
	c := &Conn{Path: "/data/myapp.db", Backend: BackendSQLite}
	if got := c.DisplayName(); got != "myapp" {
		t.Errorf("DisplayName = %q, want myapp", got)
	}
}

func TestResolveSyncTarget(t *testing.T) {
	_, err := resolveSyncTarget(ConnectConfig{Target: ""})
	if err == nil {
		t.Error("expected error for empty target")
	}
	_, err = resolveSyncTarget(ConnectConfig{Target: "libsql://x"})
	if err == nil {
		t.Error("expected error for remote URL as sync target")
	}
	path, err := resolveSyncTarget(ConnectConfig{Target: "app.db"})
	if err != nil || path != "app.db" {
		t.Errorf("resolveSyncTarget = %q, %v", path, err)
	}
}
