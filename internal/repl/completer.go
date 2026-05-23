package repl

import (
	"regexp"
	"sort"
	"strings"

	prompt "github.com/elk-language/go-prompt"
	istrings "github.com/elk-language/go-prompt/strings"

	"github.com/peter/litegocli/internal/db"
	"github.com/peter/litegocli/internal/session"
	"github.com/peter/litegocli/internal/specials"
)

// newCompleter returns the go-prompt Completer used by the REPL.
//
// It performs a tiny, single-pass classification of the SQL token immediately
// before the cursor to decide which kind of suggestions to surface:
//
//   - leading `\` or `.` → specials registry
//   - after FROM / JOIN / UPDATE / INTO → table names
//   - after SELECT / WHERE / SET / AND / OR / ON / BY → column names (alias-aware)
//   - after \f / \fd → favourite names
//   - otherwise → SQL keywords (cased per config)
//
// Suggestions are filtered with FilterFuzzy so the litecli-style "djmi" →
// "django_migrations" UX works out of the box.
func newCompleter(s *session.State, reg *specials.Registry) prompt.Completer {
	return func(in prompt.Document) ([]prompt.Suggest, istrings.RuneNumber, istrings.RuneNumber) {
		word := in.GetWordBeforeCursor()
		end := in.CurrentRuneIndex()
		start := end - istrings.RuneCountInString(word)

		text := in.TextBeforeCursor()
		// Specials first — once we see a leading backslash or dot the
		// behaviour should match neither tables nor columns.
		if strings.HasPrefix(strings.TrimSpace(text), `\`) || strings.HasPrefix(strings.TrimSpace(text), ".") {
			return filter(specialSuggestions(reg, text, word), word), start, end
		}

		ctx := classify(text)
		var suggs []prompt.Suggest

		schema, _ := s.DB.Schema()
		switch ctx.kind {
		case kindTable:
			suggs = append(suggs, tableSuggestions(schema)...)
		case kindColumn:
			suggs = append(suggs, columnSuggestions(schema, ctx.tables)...)
		case kindFavorite:
			for _, n := range reg.FavoriteNames() {
				suggs = append(suggs, prompt.Suggest{Text: n, Description: "favourite"})
			}
		default:
			suggs = append(suggs, keywordSuggestions(s.Config.Main.KeywordCasing)...)
			// Table names are useful almost anywhere; include them as a
			// secondary set so SELECT <tab> works.
			suggs = append(suggs, tableSuggestions(schema)...)
		}

		return filter(suggs, word), start, end
	}
}

// --- classification ---

type completionKind int

const (
	kindKeyword completionKind = iota
	kindTable
	kindColumn
	kindFavorite
)

type completionContext struct {
	kind   completionKind
	tables []string // tables in scope for column completion (with aliases resolved)
}

// classify performs a tiny SQL state-machine pass to decide what should be
// suggested.
func classify(text string) completionContext {
	low := strings.ToLower(text)
	trimmedLow := strings.ToLower(strings.TrimSpace(text))

	switch {
	case strings.HasPrefix(low, `\f `), strings.HasPrefix(low, `\fd `),
		trimmedLow == `\f`, trimmedLow == `\fd`:
		return completionContext{kind: kindFavorite}
	}

	tokens := tokenize(low)
	if len(tokens) == 0 {
		return completionContext{kind: kindKeyword}
	}

	// Find the last "scope" keyword.
	switch tokens[len(tokens)-1] {
	case "from", "join", "into", "update", "table":
		return completionContext{kind: kindTable}
	case "select", "where", "and", "or", "on", "by", "set", "order", "group":
		return completionContext{kind: kindColumn, tables: extractTables(low)}
	}

	// Detect FROM ... JOIN ... patterns even when the cursor isn't right after
	// the keyword — needed for `SELECT u.<tab> FROM users u`.
	if hasFromOrUpdate(tokens) {
		return completionContext{kind: kindColumn, tables: extractTables(low)}
	}
	return completionContext{kind: kindKeyword}
}

func tokenize(text string) []string {
	re := regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	return re.FindAllString(text, -1)
}

func hasFromOrUpdate(tokens []string) bool {
	for _, t := range tokens {
		if t == "from" || t == "update" {
			return true
		}
	}
	return false
}

// extractTables pulls table names that appear after FROM, JOIN, UPDATE or INTO.
// It also resolves single-letter aliases (e.g. "users u") so a later "u.<tab>"
// can map back to the right table.
func extractTables(text string) []string {
	var out []string
	re := regexp.MustCompile(`\b(?:from|join|update|into)\s+([a-zA-Z_][a-zA-Z0-9_]*)(?:\s+(?:as\s+)?([a-zA-Z_][a-zA-Z0-9_]*))?`)
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out
}

// --- suggestion sources ---

func tableSuggestions(s *db.Schema) []prompt.Suggest {
	if s == nil {
		return nil
	}
	out := make([]prompt.Suggest, 0, len(s.Tables))
	for _, t := range s.Tables {
		out = append(out, prompt.Suggest{Text: t.Name, Description: t.Type})
	}
	return out
}

func columnSuggestions(s *db.Schema, inScope []string) []prompt.Suggest {
	if s == nil {
		return nil
	}
	seen := map[string]string{}
	if len(inScope) > 0 {
		for _, t := range inScope {
			for _, c := range s.ColumnsFor(t) {
				if _, ok := seen[c]; !ok {
					seen[c] = t
				}
			}
		}
	} else {
		// Fall back to every known column, useful when no FROM has been
		// typed yet.
		for _, c := range s.AllColumns() {
			seen[c] = ""
		}
	}
	out := make([]prompt.Suggest, 0, len(seen))
	for col, table := range seen {
		desc := "column"
		if table != "" {
			desc = table
		}
		out = append(out, prompt.Suggest{Text: col, Description: desc})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Text < out[j].Text })
	return out
}

func keywordSuggestions(casing string) []prompt.Suggest {
	out := make([]prompt.Suggest, 0, len(SQLKeywords))
	for _, k := range SQLKeywords {
		text := k
		switch strings.ToLower(casing) {
		case "upper":
			text = strings.ToUpper(k)
		case "lower":
			text = strings.ToLower(k)
		}
		out = append(out, prompt.Suggest{Text: text, Description: "keyword"})
	}
	return out
}

func specialSuggestions(reg *specials.Registry, text, word string) []prompt.Suggest {
	trimmed := strings.TrimSpace(text)
	// First word in the line → suggest command names. Otherwise suggest
	// favourite names for \f / \fd, or nothing.
	if !strings.Contains(trimmed, " ") {
		var out []prompt.Suggest
		for _, c := range reg.AllCommands() {
			out = append(out, prompt.Suggest{Text: c.Name, Description: c.Description})
		}
		return out
	}
	if strings.HasPrefix(trimmed, `\f`) || strings.HasPrefix(trimmed, `\fd`) {
		var out []prompt.Suggest
		for _, n := range reg.FavoriteNames() {
			out = append(out, prompt.Suggest{Text: n, Description: "favourite"})
		}
		return out
	}
	_ = word
	return nil
}

func filter(s []prompt.Suggest, word string) []prompt.Suggest {
	if word == "" {
		return s
	}
	return prompt.FilterFuzzy(s, word, true)
}
