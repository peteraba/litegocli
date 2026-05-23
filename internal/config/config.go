// Package config implements the litecli-flavoured INI loader for litegocli.
//
// The file format is intentionally compatible with the upstream litecli config
// where it makes sense (same sections, mostly the same keys) so that users can
// migrate without having to rewrite their configuration. Keys that don't have
// a meaningful litegocli equivalent are accepted but ignored.
package config

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/ini.v1"
)

// Config is the typed view of the user's INI file.
type Config struct {
	Main      MainSection
	Favorites map[string]string
	Path      string
}

// MainSection holds [main] keys.
type MainSection struct {
	MultiLine           bool
	DestructiveWarning  bool
	LogFile             string
	LogLevel            string
	AuditLog            string
	Pager               string
	TableFormat         string
	SyntaxStyle         string
	KeyBindings         string
	WiderCompletionMenu bool
	Prompt              string
	PromptContinuation  string
	LessChatty          bool
	AutoVerticalOutput  bool
	KeywordCasing       string
	EnablePager         bool
}

// Defaults returns the default Config used when there is no file on disk yet.
func Defaults() *Config {
	return &Config{
		Main: MainSection{
			MultiLine:          true,
			DestructiveWarning: true,
			LogFile:            "default",
			LogLevel:           "INFO",
			TableFormat:        "ascii",
			SyntaxStyle:        "default",
			KeyBindings:        "emacs",
			Prompt:             `\d> `,
			PromptContinuation: "-> ",
			KeywordCasing:      "auto",
			EnablePager:        true,
		},
		Favorites: map[string]string{},
	}
}

// Load reads the config at `path` (or the default path when `path` is empty),
// creating it with annotated defaults on the very first run.
func Load(path string) (*Config, string, error) {
	if path == "" {
		dp, err := DefaultConfigPath()
		if err != nil {
			return nil, "", err
		}
		path = dp
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := writeDefault(path); err != nil {
			return nil, "", fmt.Errorf("creating %s: %w", path, err)
		}
	}

	cfg := Defaults()
	cfg.Path = path

	f, err := ini.LoadSources(ini.LoadOptions{
		Loose:                      true,
		AllowBooleanKeys:           true,
		IgnoreInlineComment:        true,
		SkipUnrecognizableLines:    true,
		AllowPythonMultilineValues: true,
	}, path)
	if err != nil {
		return nil, "", err
	}

	if s := f.Section("main"); s != nil {
		m := &cfg.Main
		m.MultiLine = boolKey(s, "multi_line", m.MultiLine)
		m.DestructiveWarning = boolKey(s, "destructive_warning", m.DestructiveWarning)
		m.LogFile = stringKey(s, "log_file", m.LogFile)
		m.LogLevel = stringKey(s, "log_level", m.LogLevel)
		m.AuditLog = stringKey(s, "audit_log", m.AuditLog)
		m.Pager = stringKey(s, "pager", m.Pager)
		m.TableFormat = stringKey(s, "table_format", m.TableFormat)
		m.SyntaxStyle = stringKey(s, "syntax_style", m.SyntaxStyle)
		m.KeyBindings = stringKey(s, "key_bindings", m.KeyBindings)
		m.WiderCompletionMenu = boolKey(s, "wider_completion_menu", m.WiderCompletionMenu)
		m.Prompt = trimQuotes(stringKey(s, "prompt", m.Prompt))
		m.PromptContinuation = trimQuotes(stringKey(s, "prompt_continuation", m.PromptContinuation))
		m.LessChatty = boolKey(s, "less_chatty", m.LessChatty)
		m.AutoVerticalOutput = boolKey(s, "auto_vertical_output", m.AutoVerticalOutput)
		m.KeywordCasing = stringKey(s, "keyword_casing", m.KeywordCasing)
		m.EnablePager = boolKey(s, "enable_pager", m.EnablePager)
	}

	if s := f.Section("favorite_queries"); s != nil {
		for _, k := range s.Keys() {
			cfg.Favorites[k.Name()] = k.String()
		}
	}

	return cfg, path, nil
}

// Save writes the config back to disk. Only the keys we own are written; we do
// not try to round-trip comments.
func (c *Config) Save() error {
	f := ini.Empty()
	m, _ := f.NewSection("main")
	m.NewKey("multi_line", boolStr(c.Main.MultiLine))
	m.NewKey("destructive_warning", boolStr(c.Main.DestructiveWarning))
	m.NewKey("log_file", c.Main.LogFile)
	m.NewKey("log_level", c.Main.LogLevel)
	if c.Main.AuditLog != "" {
		m.NewKey("audit_log", c.Main.AuditLog)
	}
	if c.Main.Pager != "" {
		m.NewKey("pager", c.Main.Pager)
	}
	m.NewKey("table_format", c.Main.TableFormat)
	m.NewKey("syntax_style", c.Main.SyntaxStyle)
	m.NewKey("key_bindings", c.Main.KeyBindings)
	m.NewKey("wider_completion_menu", boolStr(c.Main.WiderCompletionMenu))
	m.NewKey("prompt", quote(c.Main.Prompt))
	m.NewKey("prompt_continuation", quote(c.Main.PromptContinuation))
	m.NewKey("less_chatty", boolStr(c.Main.LessChatty))
	m.NewKey("auto_vertical_output", boolStr(c.Main.AutoVerticalOutput))
	m.NewKey("keyword_casing", c.Main.KeywordCasing)
	m.NewKey("enable_pager", boolStr(c.Main.EnablePager))

	fav, _ := f.NewSection("favorite_queries")
	names := make([]string, 0, len(c.Favorites))
	for n := range c.Favorites {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fav.NewKey(n, c.Favorites[n])
	}
	return f.SaveTo(c.Path)
}

func writeDefault(path string) error {
	return os.WriteFile(path, []byte(defaultTemplate), 0o644)
}

func boolKey(s *ini.Section, name string, fallback bool) bool {
	if !s.HasKey(name) {
		return fallback
	}
	v, err := s.Key(name).Bool()
	if err != nil {
		return fallback
	}
	return v
}

func stringKey(s *ini.Section, name, fallback string) string {
	if !s.HasKey(name) {
		return fallback
	}
	return s.Key(name).String()
}

func trimQuotes(s string) string {
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

func quote(s string) string {
	if strings.ContainsAny(s, " \t") {
		return "'" + s + "'"
	}
	return s
}

func boolStr(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

const defaultTemplate = `# litegocli configuration — INI format, mostly compatible with litecli.
[main]

# Multi-line mode: when true, SQL statements span multiple lines until ';'.
multi_line = True

# Warn before running destructive statements (DROP, TRUNCATE, ...).
destructive_warning = True

# Log file path. 'default' uses <config-dir>/log.
log_file = default

# Log level. CRITICAL, ERROR, WARNING, INFO, DEBUG, NONE.
log_level = INFO

# Uncomment to append every statement to an audit log:
# audit_log = ~/.litegocli-audit.log

# Default pager. The $PAGER env var is used when unset.
# pager = less -SRXF

# Table output format. One of:
#   ascii, psql, grid, fancy_grid, markdown, github, vertical, csv, tsv, json
table_format = ascii

# Syntax highlighting style (Chroma / Pygments compatible names).
syntax_style = default

# Key bindings: emacs or vi (toggle with F4 at the prompt).
key_bindings = emacs

# Show suggestions in a wider menu.
wider_completion_menu = False

# Prompt templates. Escapes: \d database, \D full date, \m minutes,
# \n newline, \R 24h time, \r 12h time, \s seconds.
prompt = '\d> '
prompt_continuation = '-> '

# Skip the startup/exit banners.
less_chatty = False

# Switch to vertical output when the table is wider than the terminal.
auto_vertical_output = False

# Keyword auto-casing in completions: upper, lower or auto.
keyword_casing = auto

# Whether to enable the pager for query output.
enable_pager = True

# Saved queries. Use \fs to add and \f to invoke them.
# Positional parameters ($1, $2, ...) are substituted at invocation time.
[favorite_queries]
`
