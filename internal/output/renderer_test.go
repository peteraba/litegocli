package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/peter/litegocli/internal/config"
	"github.com/peter/litegocli/internal/db"
)

func sample() *db.Result {
	return &db.Result{
		IsQuery: true,
		Columns: []string{"id", "name"},
		Rows: [][]any{
			{int64(1), "Alice"},
			{int64(2), "Bob"},
		},
	}
}

func TestRenderASCII(t *testing.T) {
	var buf bytes.Buffer
	cfg := config.Defaults()
	cfg.Main.EnablePager = false
	r := New(cfg, &buf)
	if err := r.Render(sample()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "Alice") || !strings.Contains(got, "Bob") {
		t.Errorf("output missing data rows:\n%s", got)
	}
	if !strings.Contains(got, "2 rows in set") {
		t.Errorf("missing row count footer:\n%s", got)
	}
}

func TestRenderCSV(t *testing.T) {
	var buf bytes.Buffer
	cfg := config.Defaults()
	cfg.Main.EnablePager = false
	cfg.Main.TableFormat = "csv"
	r := New(cfg, &buf)
	if err := r.Render(sample()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := "id,name\n1,Alice\n2,Bob\n"
	if !strings.HasPrefix(buf.String(), want) {
		t.Errorf("csv output:\n%s\nshould start with:\n%s", buf.String(), want)
	}
}

func TestRenderJSON(t *testing.T) {
	var buf bytes.Buffer
	cfg := config.Defaults()
	cfg.Main.EnablePager = false
	cfg.Main.TableFormat = "json"
	r := New(cfg, &buf)
	if err := r.Render(sample()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, `"name": "Alice"`) {
		t.Errorf("JSON output missing Alice:\n%s", got)
	}
}

func TestRenderVertical(t *testing.T) {
	var buf bytes.Buffer
	cfg := config.Defaults()
	cfg.Main.EnablePager = false
	r := New(cfg, &buf)
	r.SetFormat("vertical")
	if err := r.Render(sample()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "*************************** 1. row ***************************") {
		t.Errorf("missing vertical row marker:\n%s", got)
	}
	if !strings.Contains(got, "name: Alice") {
		t.Errorf("missing vertical column:\n%s", got)
	}
}

func TestExecResultRendering(t *testing.T) {
	var buf bytes.Buffer
	cfg := config.Defaults()
	cfg.Main.EnablePager = false
	r := New(cfg, &buf)
	res := &db.Result{IsQuery: false, RowsAffected: 3}
	if err := r.Render(res); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(buf.String(), "Query OK, 3 rows affected") {
		t.Errorf("missing exec footer: %q", buf.String())
	}
}
