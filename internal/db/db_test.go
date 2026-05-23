package db

import (
	"context"
	"testing"
)

func TestOpenAndRunInMemory(t *testing.T) {
	conn, err := Open(context.Background(), ConnectConfig{Target: ":memory:"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer conn.Close()

	if _, err := conn.Run("CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT)"); err != nil {
		t.Fatalf("create: %v", err)
	}
	r, err := conn.Run("INSERT INTO t(name) VALUES ('a'),('b')")
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	if r.RowsAffected != 2 {
		t.Errorf("RowsAffected = %d, want 2", r.RowsAffected)
	}

	r, err = conn.Run("SELECT id, name FROM t ORDER BY id")
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if !r.IsQuery {
		t.Error("expected IsQuery to be true")
	}
	if len(r.Rows) != 2 {
		t.Fatalf("len(Rows) = %d, want 2", len(r.Rows))
	}
	if len(r.Columns) != 2 || r.Columns[0] != "id" || r.Columns[1] != "name" {
		t.Errorf("Columns = %v, want [id name]", r.Columns)
	}
}

func TestSchemaInvalidation(t *testing.T) {
	conn, err := Open(context.Background(), ConnectConfig{Target: ":memory:"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer conn.Close()

	if _, err := conn.Run("CREATE TABLE a (x INT)"); err != nil {
		t.Fatal(err)
	}
	s1, err := conn.Schema()
	if err != nil {
		t.Fatal(err)
	}
	if len(s1.Tables) != 1 || s1.Tables[0].Name != "a" {
		t.Fatalf("Schema().Tables = %#v, want [{Name:a}]", s1.Tables)
	}

	if _, err := conn.Run("CREATE TABLE b (y INT)"); err != nil {
		t.Fatal(err)
	}
	s2, err := conn.Schema()
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.Tables) != 2 {
		t.Fatalf("after DDL Schema().Tables = %#v, want 2 entries", s2.Tables)
	}
}

func TestLeadingKeyword(t *testing.T) {
	cases := map[string]string{
		"select 1":                 "select",
		"  -- comment\nSELECT 1":   "SELECT",
		"/* hi */ insert into ...": "insert",
		"":                         "",
		";":                        "",
	}
	for in, want := range cases {
		if got := leadingKeyword(in); got != want {
			t.Errorf("leadingKeyword(%q) = %q, want %q", in, got, want)
		}
	}
}
