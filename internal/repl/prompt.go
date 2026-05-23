package repl

import (
	"path/filepath"
	"strings"
	"time"
)

// formatPrompt expands litecli-style escape sequences in the user's prompt
// template. Supported escapes: \d (db name), \D (date), \m (minutes),
// \n (newline), \R (24h hh:mm), \r (12h h:mm), \s (seconds), \P (AM/PM).
func formatPrompt(tmpl, dbPath string) string {
	if tmpl == "" {
		tmpl = `\d> `
	}
	now := time.Now()
	dbName := dbName(dbPath)

	replacer := strings.NewReplacer(
		`\d`, dbName,
		`\D`, now.Format("Mon Jan 2 2006"),
		`\R`, now.Format("15:04"),
		`\r`, now.Format("3:04"),
		`\m`, now.Format("04"),
		`\s`, now.Format("05"),
		`\P`, now.Format("PM"),
		`\n`, "\n",
	)
	return replacer.Replace(tmpl)
}

func dbName(path string) string {
	if path == "" || path == ":memory:" {
		return "memory"
	}
	base := filepath.Base(path)
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	return base
}
