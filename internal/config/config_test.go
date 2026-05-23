package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")

	cfg, gotPath, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if gotPath != path {
		t.Errorf("path = %q, want %q", gotPath, path)
	}
	if cfg.Main.TableFormat != "ascii" {
		t.Errorf("default table_format = %q, want ascii", cfg.Main.TableFormat)
	}
	if !cfg.Main.MultiLine {
		t.Errorf("multi_line should default to true")
	}
	if !cfg.Main.EnablePager {
		t.Errorf("enable_pager should default to true")
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("config file was not created on first load: %v", err)
	}
}

func TestRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")

	cfg := Defaults()
	cfg.Path = path
	cfg.Main.TableFormat = "psql"
	cfg.Main.SyntaxStyle = "monokai"
	cfg.Main.KeywordCasing = "upper"
	cfg.Favorites["greet"] = "select 'hello, ' || '$1'"
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	out, _, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if out.Main.TableFormat != "psql" {
		t.Errorf("TableFormat = %q, want psql", out.Main.TableFormat)
	}
	if out.Main.SyntaxStyle != "monokai" {
		t.Errorf("SyntaxStyle = %q, want monokai", out.Main.SyntaxStyle)
	}
	if out.Main.KeywordCasing != "upper" {
		t.Errorf("KeywordCasing = %q, want upper", out.Main.KeywordCasing)
	}
	if out.Favorites["greet"] != "select 'hello, ' || '$1'" {
		t.Errorf("favorite 'greet' = %q, want round-tripped value", out.Favorites["greet"])
	}
}

func TestPromptIsQuotedInDefaults(t *testing.T) {
	if !strings.Contains(defaultTemplate, `prompt = '\d> '`) {
		t.Error("defaultTemplate should ship a quoted prompt template")
	}
}
